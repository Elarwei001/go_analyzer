package requirements

import (
	"context"
	"fmt"
	"io/ioutil"
	"path/filepath"
	"time"

	"go-analyzer/domain/analysis"
	"go-analyzer/domain/git"
	"go-analyzer/domain/mapping"
	"go-analyzer/domain/solution"
	"go-analyzer/repo"
	"go-analyzer/shared"
)


// RequirementProcessor orchestrates the entire requirement-to-solution workflow
type RequirementProcessor struct {
	config           *shared.Config
	analyzer         *analysis.Analyzer
	codeMapper       *mapping.CodeMapper
	solutionGen      *solution.SolutionGenerator
	semanticAnalyzer *analysis.SemanticAnalyzer
	repoFactory      *repo.RepositoryFactory
	branchManager    *git.BranchManager
}

func NewRequirementProcessor(config *shared.Config) *RequirementProcessor {
	// Initialize all components
	repoFactory := repo.NewRepositoryFactory(config.Database.Neo4j.URI, config.Database.Neo4j.Username, config.Database.Neo4j.Password)
	analyzer := analysis.NewAnalyzer(config, repoFactory)
	semanticAnalyzer := analysis.NewSemanticAnalyzer(config)
	codeMapper := mapping.NewCodeMapper(repoFactory, semanticAnalyzer, config)
	solutionGen := solution.NewSolutionGenerator(codeMapper, semanticAnalyzer, repoFactory, config)
	branchManager := git.NewBranchManager(config, ".")

	return &RequirementProcessor{
		config:           config,
		analyzer:         analyzer,
		codeMapper:       codeMapper,
		solutionGen:      solutionGen,
		semanticAnalyzer: semanticAnalyzer,
		repoFactory:      repoFactory,
		branchManager:    branchManager,
	}
}

// AnalyzeRepository performs comprehensive analysis of a repository
func (rp *RequirementProcessor) AnalyzeRepository(repoURL string) error {
	fmt.Printf("🔍 Starting comprehensive analysis of repository: %s\n", repoURL)
	
	// Step 1: Standard code analysis with semantic understanding
	err := rp.analyzer.AnalyzeRepository(repoURL)
	if err != nil {
		return fmt.Errorf("repository analysis failed: %w", err)
	}

	fmt.Printf("✅ Repository analysis completed successfully\n")
	return nil
}

// ProcessRequirement handles a natural language requirement and generates a tech solution
func (rp *RequirementProcessor) ProcessRequirement(requirement string) (*shared.TechSolution, error) {
	fmt.Printf("📝 Processing requirement: %s\n", requirement)

	// Step 1: Get repository instance
	graphRepo := rp.repoFactory.GetGraphRepository()
	if err := graphRepo.Connect(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}
	defer graphRepo.Close()

	// Step 2: Analyze the requirement
	reqAnalysis, err := rp.semanticAnalyzer.AnalyzeRequirement(requirement)
	if err != nil {
		return nil, fmt.Errorf("requirement analysis failed: %w", err)
	}

	fmt.Printf("✅ Requirement analyzed: %s (Domain: %s, Type: %s)\n", 
		reqAnalysis.Intent, reqAnalysis.DomainContext, reqAnalysis.RequirementType)

	// Step 3: Store requirement in database (TODO: implement in repository)
	// if err := graphRepo.StoreRequirement(reqAnalysis); err != nil {
	// 	fmt.Printf("⚠️ Failed to store requirement: %v\n", err)
	// }

	// Step 4: Map requirement to relevant code
	codeMapping, err := rp.codeMapper.MapRequirementToCode(requirement)
	if err != nil {
		return nil, fmt.Errorf("code mapping failed: %w", err)
	}

	fmt.Printf("✅ Code mapping completed with confidence %.2f\n", codeMapping.ConfidenceScore)
	fmt.Printf("   Found %d relevant functions\n", len(codeMapping.RelevantFunctions))

	// Step 5: Store code mapping (TODO: implement in repository)
	codeMapping.CreatedAt = time.Now()
	// if err := graphRepo.StoreCodeMapping(codeMapping); err != nil {
	// 	fmt.Printf("⚠️ Failed to store code mapping: %v\n", err)
	// }

	// Step 6: Generate technical solution
	solution, err := rp.solutionGen.GenerateTechSolution(requirement)
	if err != nil {
		return nil, fmt.Errorf("solution generation failed: %w", err)
	}

	fmt.Printf("✅ Technical solution generated: %s\n", solution.Title)

	// Step 7: Store solution (TODO: implement in repository)
	// if err := graphRepo.StoreTechSolution(solution); err != nil {
	// 	fmt.Printf("⚠️ Failed to store solution: %v\n", err)
	// }

	return solution, nil
}

// ProcessRequirementToFile processes a requirement and saves the solution as a markdown file
func (rp *RequirementProcessor) ProcessRequirementToFile(requirement, outputDir string) (string, error) {
	// Process the requirement
	solution, err := rp.ProcessRequirement(requirement)
	if err != nil {
		return "", err
	}

	// Generate markdown
	markdown := rp.solutionGen.GenerateTechSolutionMarkdown(solution)

	// Create output directory if it doesn't exist
	if outputDir == "" {
		outputDir = "../cc_output"
	}

	// Generate filename
	timestamp := time.Now().Format("2006-01-02-15-04-05")
	filename := fmt.Sprintf("tech_solution_%s.md", timestamp)
	filePath := filepath.Join(outputDir, filename)

	// Write to file
	err = ioutil.WriteFile(filePath, []byte(markdown), 0644)
	if err != nil {
		return "", fmt.Errorf("failed to write solution file: %w", err)
	}

	fmt.Printf("📄 Technical solution saved to: %s\n", filePath)
	return filePath, nil
}

// GenerateProjectReport generates a comprehensive report of the analyzed codebase
func (rp *RequirementProcessor) GenerateProjectReport(outputDir string) (string, error) {
	graphRepo := rp.repoFactory.GetGraphRepository()
	if err := graphRepo.Connect(); err != nil {
		return "", fmt.Errorf("failed to connect to database: %w", err)
	}
	defer graphRepo.Close()

	// This would query the database for comprehensive statistics
	// For now, we'll create a basic report structure

	report := `# Go Codebase Analysis Report

Generated: %s

## Overview
This report provides a comprehensive analysis of the Go codebase, including semantic understanding of functions and their relationships.

## Architecture Analysis
- **Total Functions Analyzed**: [Query from Neo4j]
- **Semantic Analysis Coverage**: [Calculate percentage]
- **Domain Classifications**: [Group by intent classification]

## Key Insights
- **Most Complex Functions**: [Order by complexity]
- **Integration Points**: [List external APIs/systems]
- **Business Logic Components**: [Filter by BUSINESS_LOGIC intent]

## Recommendation Engine Ready
The codebase has been analyzed and is ready for requirement-to-code mapping. You can now:

1. Submit natural language requirements
2. Get relevant code sections mapped automatically  
3. Generate technical implementation plans
4. Receive contextual code suggestions

## Usage Examples

### Analyze a Requirement
` + "```bash" + `
./analyzer -requirement "Add user authentication with JWT tokens"
` + "```" + `

### Generate Tech Solution  
` + "```bash" + `
./analyzer -requirement "Implement password reset via email" -output solutions/
` + "```" + `

---
*Generated by Go Code Analyzer with Semantic Understanding*`

	if outputDir == "" {
		outputDir = "../cc_output"
	}

	timestamp := time.Now().Format("2006-01-02-15-04-05")
	filename := fmt.Sprintf("project_analysis_report_%s.md", timestamp)
	filePath := filepath.Join(outputDir, filename)

	finalReport := fmt.Sprintf(report, time.Now().Format("2006-01-02 15:04:05"))

	err := ioutil.WriteFile(filePath, []byte(finalReport), 0644)
	if err != nil {
		return "", fmt.Errorf("failed to write report file: %w", err)
	}

	fmt.Printf("📊 Project analysis report saved to: %s\n", filePath)
	return filePath, nil
}

// ListSemanticFunctions queries and displays functions by semantic criteria
func (rp *RequirementProcessor) ListSemanticFunctions(domainContext, intentClassification string) error {
	graphRepo := rp.repoFactory.GetGraphRepository()
	if err := graphRepo.Connect(); err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer graphRepo.Close()

	functions, err := graphRepo.QueryFunctionsBySemantics(context.Background(), domainContext, intentClassification, nil)
	if err != nil {
		return fmt.Errorf("failed to query functions: %w", err)
	}

	fmt.Printf("🔍 Found %d functions matching criteria\n", len(functions))
	fmt.Printf("   Domain Context: %s\n", domainContext)
	fmt.Printf("   Intent Classification: %s\n", intentClassification)
	fmt.Println()

	for i, fn := range functions {
		if i >= 10 { // Limit output
			fmt.Printf("... and %d more functions\n", len(functions)-10)
			break
		}

		fmt.Printf("%d. %s (%s)\n", i+1, fn.Name, fn.Package)
		if fn.SemanticAnalysis != nil {
			fmt.Printf("   Purpose: %s\n", fn.SemanticAnalysis.ConceptualPurpose)
			fmt.Printf("   Keywords: %v\n", fn.SemanticAnalysis.DomainKeywords)
		}
		fmt.Println()
	}

	return nil
}

// GetProgress returns the current analysis progress
func (rp *RequirementProcessor) GetProgress() *analysis.AnalysisProgress {
	return rp.analyzer.GetProgress()
}

// CreateFeatureBranchWithScaffolding creates a feature branch and scaffolds implementation files
func (rp *RequirementProcessor) CreateFeatureBranchWithScaffolding(requirement string) (*shared.BranchScaffoldResult, error) {
	fmt.Printf("🌿 Creating feature branch for requirement: %s\n", requirement)
	
	// Step 1: Create feature branch
	branch, err := rp.branchManager.CreateFeatureBranch(requirement)
	if err != nil {
		return &shared.BranchScaffoldResult{
			Success: false,
			Message: fmt.Sprintf("Failed to create branch: %v", err),
		}, nil // Don't return error, return result with success=false
	}
	
	fmt.Printf("✅ Created branch: %s\n", branch.Name)
	
	// Step 2: Analyze requirement and map to code  
	codeMapping, err := rp.codeMapper.MapRequirementToCode(requirement)
	if err != nil {
		// Continue with basic scaffolding even if code mapping fails
		fmt.Printf("⚠️ Code mapping failed, creating basic scaffolding: %v\n", err)
		codeMapping = &shared.CodeMapping{
			RequirementID:     fmt.Sprintf("req_%d", time.Now().Unix()),
			RelevantFunctions: []shared.RelevantFunction{},
			ContextBoundary: shared.ContextBoundary{
				CoreFunctions:      []string{},
				DependentFunctions: []string{},
				SharedComponents:   []string{},
				ExternalAPIs:       []string{},
			},
			ConfidenceScore: 0,
			CreatedAt:       time.Now(),
		}
	}
	
	fmt.Printf("✅ Code mapping completed with confidence %.2f\n", codeMapping.ConfidenceScore)
	
	// Step 3: Create scaffolding files
	if err := rp.branchManager.ScaffoldImplementation(branch, codeMapping); err != nil {
		return &shared.BranchScaffoldResult{
			Branch:  branch,
			Success: false,
			Message: fmt.Sprintf("Failed to create scaffolding: %v", err),
		}, nil
	}
	
	fmt.Printf("✅ Scaffolding files created\n")
	
	// Step 4: Commit scaffolding
	if err := rp.branchManager.CommitScaffolding(branch); err != nil {
		return &shared.BranchScaffoldResult{
			Branch:  branch,
			Success: false,
			Message: fmt.Sprintf("Failed to commit scaffolding: %v", err),
		}, nil
	}
	
	fmt.Printf("✅ Scaffolding committed to branch\n")
	
	// List created files
	scaffoldingFiles := []string{
		fmt.Sprintf("implementation/%s/implementation-plan.md", branch.Name),
		fmt.Sprintf("implementation/%s/affected-files.md", branch.Name),
		fmt.Sprintf("implementation/%s/TODO.md", branch.Name),
	}
	
	return &shared.BranchScaffoldResult{
		Branch:           branch,
		ScaffoldingFiles: scaffoldingFiles,
		Success:          true,
		Message:          fmt.Sprintf("Feature branch '%s' created with implementation scaffolding", branch.Name),
	}, nil
}