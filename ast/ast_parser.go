package ast

import (
	"fmt"
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/callgraph/cha"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

type ASTParser struct {
	functions     map[string]*Function
	relations     []*Relationship
	sourceCodeMap map[string]string
}

func NewASTParser() *ASTParser {
	return &ASTParser{
		functions:     make(map[string]*Function),
		relations:     make([]*Relationship, 0),
		sourceCodeMap: make(map[string]string),
	}
}

func (p *ASTParser) ParseProject(projectPath string) ([]*Function, []*Relationship, error) {
	// Configure packages loading
	cfg := &packages.Config{
		Mode: packages.NeedName | packages.NeedFiles | packages.NeedCompiledGoFiles |
			packages.NeedImports | packages.NeedTypes | packages.NeedSyntax |
			packages.NeedTypesInfo | packages.NeedTypesSizes,
		Dir: projectPath,
	}

	// Load packages
	pkgs, err := packages.Load(cfg, "./...")
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load packages: %w", err)
	}

	if len(pkgs) == 0 {
		return nil, nil, fmt.Errorf("no packages found in %s", projectPath)
	}

	// Create SSA representation
	ssaProg, _ := ssautil.AllPackages(pkgs, ssa.GlobalDebug)
	ssaProg.Build()

	// Build call graph using Class Hierarchy Analysis (CHA)
	cg := cha.CallGraph(ssaProg)

	// Extract functions with source code
	p.extractFunctions(ssaProg)
	p.extractSourceCode(pkgs)

	// Extract call relationships
	p.extractCallRelationships(cg)

	functions := make([]*Function, 0, len(p.functions))
	for _, fn := range p.functions {
		functions = append(functions, fn)
	}

	return functions, p.relations, nil
}

func (p *ASTParser) extractFunctions(prog *ssa.Program) {
	for _, pkg := range prog.AllPackages() {
		if pkg == nil {
			continue
		}
		
		for _, member := range pkg.Members {
			if fn, ok := member.(*ssa.Function); ok && fn != nil {
				p.processSSAFunction(fn)
			}
		}
	}
}

func (p *ASTParser) processSSAFunction(fn *ssa.Function) {
	if fn == nil || fn.Name() == "" {
		return
	}

	// Get package and file information
	pkgPath := ""
	fileName := ""
	startLine := 1
	
	if fn.Pkg != nil && fn.Pkg.Pkg != nil {
		pkgPath = fn.Pkg.Pkg.Path()
	}
	
	if fn.Pos().IsValid() {
		pos := fn.Prog.Fset.Position(fn.Pos())
		fileName = pos.Filename
		startLine = pos.Line
		
		// Make filename relative if possible
		if fileName != "" {
			fileName = filepath.Base(fileName)
		}
	}

	function := &Function{
		ID:         GenerateFunctionID(pkgPath, fn.Name(), fileName),
		Name:       fn.Name(),
		Package:    pkgPath,
		File:       fileName,
		StartLine:  startLine,
		IsExported: IsExported(fn.Name()),
		Parameters: make([]Parameter, 0),
		Returns:    make([]ReturnValue, 0),
	}

	// Extract function signature information
	if sig := fn.Signature; sig != nil {
		// Extract parameters
		if params := sig.Params(); params != nil {
			for i := 0; i < params.Len(); i++ {
				param := params.At(i)
				if param != nil {
					function.Parameters = append(function.Parameters, Parameter{
						Name: param.Name(),
						Type: param.Type().String(),
					})
				}
			}
		}

		// Extract return values
		if results := sig.Results(); results != nil {
			for i := 0; i < results.Len(); i++ {
				result := results.At(i)
				if result != nil {
					function.Returns = append(function.Returns, ReturnValue{
						Name: result.Name(),
						Type: result.Type().String(),
					})
				}
			}
		}

		// Check if it's a method
		if recv := sig.Recv(); recv != nil {
			function.IsMethod = true
			function.Receiver = recv.Type().String()
		}
	}

	// Calculate basic complexity (number of blocks as approximation)
	function.Complexity = p.calculateComplexity(fn)
	
	// Build signature string
	function.Signature = p.buildFunctionSignature(function)

	p.functions[function.ID] = function
}

func (p *ASTParser) extractCallRelationships(cg *callgraph.Graph) {
	if cg == nil {
		return
	}

	for fn, node := range cg.Nodes {
		if fn == nil || node == nil {
			continue
		}

		sourceID := p.getFunctionID(fn)
		if sourceID == "" {
			continue
		}

		for _, edge := range node.Out {
			if edge == nil || edge.Callee == nil || edge.Callee.Func == nil {
				continue
			}

			targetID := p.getFunctionID(edge.Callee.Func)
			if targetID == "" || sourceID == targetID {
				continue
			}

			relation := NewRelationship(RelationshipCalls, sourceID, targetID)
			
			// Add call site information if available
			if edge.Pos().IsValid() {
				pos := fn.Prog.Fset.Position(edge.Pos())
				relation.CallSite = &CallSite{
					File:   pos.Filename,
					Line:   pos.Line,
					Column: pos.Column,
				}
			}

			p.relations = append(p.relations, relation)
		}
	}
}

func (p *ASTParser) getFunctionID(fn *ssa.Function) string {
	if fn == nil {
		return ""
	}

	pkgPath := ""
	fileName := ""

	if fn.Pkg != nil && fn.Pkg.Pkg != nil {
		pkgPath = fn.Pkg.Pkg.Path()
	}

	if fn.Pos().IsValid() {
		pos := fn.Prog.Fset.Position(fn.Pos())
		fileName = pos.Filename
		if fileName != "" {
			fileName = filepath.Base(fileName)
		}
	}

	return GenerateFunctionID(pkgPath, fn.Name(), fileName)
}

func (p *ASTParser) calculateComplexity(fn *ssa.Function) int {
	if fn == nil {
		return 1
	}
	
	// Use number of basic blocks as a simple complexity metric
	complexity := 1
	if len(fn.Blocks) > 1 {
		complexity = len(fn.Blocks)
	}
	
	return complexity
}

func (p *ASTParser) buildFunctionSignature(fn *Function) string {
	if fn == nil {
		return ""
	}
	
	var sig strings.Builder
	
	if fn.IsMethod && fn.Receiver != "" {
		sig.WriteString("(" + fn.Receiver + ") ")
	}
	
	sig.WriteString(fn.Name + "(")
	
	for i, param := range fn.Parameters {
		if i > 0 {
			sig.WriteString(", ")
		}
		if param.Name != "" {
			sig.WriteString(param.Name + " ")
		}
		sig.WriteString(param.Type)
	}
	
	sig.WriteString(")")
	
	if len(fn.Returns) > 0 {
		sig.WriteString(" ")
		if len(fn.Returns) > 1 {
			sig.WriteString("(")
		}
		for i, ret := range fn.Returns {
			if i > 0 {
				sig.WriteString(", ")
			}
			if ret.Name != "" {
				sig.WriteString(ret.Name + " ")
			}
			sig.WriteString(ret.Type)
		}
		if len(fn.Returns) > 1 {
			sig.WriteString(")")
		}
	}
	
	return sig.String()
}

// extractSourceCode extracts source code for functions from AST
func (p *ASTParser) extractSourceCode(pkgs []*packages.Package) {
	for _, pkg := range pkgs {
		if pkg.Syntax == nil {
			continue
		}

		for _, file := range pkg.Syntax {
			if file == nil {
				continue
			}

			// Get the token file for this source file
			var tokenFile *token.File
			if file.Pos().IsValid() {
				tokenFile = pkg.Fset.File(file.Pos())
			}
			if tokenFile == nil {
				continue
			}

			// Extract source code for each function in the file
			ast.Inspect(file, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.FuncDecl:
					if node.Name == nil {
						return true
					}

					// Generate function ID
					pkgPath := pkg.PkgPath
					funcName := node.Name.Name
					fileName := filepath.Base(tokenFile.Name())
					functionID := GenerateFunctionID(pkgPath, funcName, fileName)

					// Extract source code
					if fn, exists := p.functions[functionID]; exists {
						sourceCode := p.extractFunctionSource(tokenFile, node)
						fn.SourceCode = sourceCode
						p.sourceCodeMap[functionID] = sourceCode
					}

				case *ast.GenDecl:
					// Handle methods in type declarations
					for _, spec := range node.Specs {
						if typeSpec, ok := spec.(*ast.TypeSpec); ok {
							if structType, ok := typeSpec.Type.(*ast.StructType); ok {
								_ = structType // For future method extraction
							}
						}
					}
				}
				return true
			})
		}
	}
}

// extractFunctionSource extracts the source code of a function from token file
func (p *ASTParser) extractFunctionSource(tokenFile *token.File, funcDecl *ast.FuncDecl) string {
	if funcDecl == nil || tokenFile == nil {
		return ""
	}

	start := tokenFile.Offset(funcDecl.Pos())
	end := tokenFile.Offset(funcDecl.End())

	if start < 0 || end < 0 || start > end {
		return ""
	}

	// Read the source file content
	fileSize := tokenFile.Size()
	if end > fileSize {
		end = fileSize
	}

	// This is a simplified extraction - in a real implementation,
	// we'd need to read the actual file content
	return fmt.Sprintf("// Function source from %d to %d in %s", start, end, tokenFile.Name())
}

// GetSourceCodeMap returns the map of function IDs to source code
func (p *ASTParser) GetSourceCodeMap() map[string]string {
	return p.sourceCodeMap
}