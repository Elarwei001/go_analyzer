package main

import (
	"fmt"
	"path/filepath"
	"strings"

	"golang.org/x/tools/go/callgraph"
	"golang.org/x/tools/go/callgraph/cha"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/ssa"
	"golang.org/x/tools/go/ssa/ssautil"
)

type ASTParser struct {
	functions map[string]*Function
	relations []*Relationship
}

func NewASTParser() *ASTParser {
	return &ASTParser{
		functions: make(map[string]*Function),
		relations: make([]*Relationship, 0),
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

	// Extract functions
	p.extractFunctions(ssaProg)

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
		ID:         generateFunctionID(pkgPath, fn.Name(), fileName),
		Name:       fn.Name(),
		Package:    pkgPath,
		File:       fileName,
		StartLine:  startLine,
		IsExported: isExported(fn.Name()),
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

	return generateFunctionID(pkgPath, fn.Name(), fileName)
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