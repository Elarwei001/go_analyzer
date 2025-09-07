package analysis

import (
	"context"
	"fmt"
	"path/filepath"
	"time"

	"go-analyzer/ast"
	"go-analyzer/domain/git"
	"go-analyzer/repo"
	"go-analyzer/shared"
)

// Config is now defined in shared package

// AnalysisProgress is defined in service.go

type Analyzer struct {
	config           *shared.Config
	gitRepo          *git.GitRepository
	astParser        *ast.ASTParser
	repoFactory      *repo.RepositoryFactory
	semanticAnalyzer *SemanticAnalyzer
	progress         *AnalysisProgress
	logBuffer        []string
}

func NewAnalyzer(config *shared.Config, repoFactory *repo.RepositoryFactory) *Analyzer {
	if config == nil {
		config = shared.DefaultConfig()
	}
	
	analyzer := &Analyzer{
		config:           config,
		gitRepo:          git.NewGitRepository(config.Analyzer.SourceDir),
		astParser:        ast.NewASTParser(),
		repoFactory:      repoFactory,
		semanticAnalyzer: NewSemanticAnalyzer(config),
		progress:         &AnalysisProgress{Stage: "ready", TotalSteps: 5},
		logBuffer:        make([]string, 0, 20),
	}
	
	// Set up git progress callback
	analyzer.gitRepo.SetProgressCallback(analyzer.addLog)
	
	return analyzer
}

func (a *Analyzer) AnalyzeRepository(repoURL string) error {
	ctx := context.Background()
	// Check for nil analyzer components
	if a == nil || a.gitRepo == nil || a.astParser == nil || a.repoFactory == nil {
		return fmt.Errorf("analyzer not properly initialized")
	}
	
	// Step 1: Cloning
	a.progress.Stage = "cloning"
	a.progress.CurrentStep = 1
	a.progress.Message = "Cloning repository..."
	a.addLog(fmt.Sprintf("Cloning repository: %s", repoURL))
	fmt.Printf("Cloning repository: %s\n", repoURL)
	
	repoPath, err := a.gitRepo.Clone(repoURL)
	if err != nil {
		return fmt.Errorf("failed to clone repository: %w", err)
	}

	a.addLog(fmt.Sprintf("Repository cloned to: %s", repoPath))
	fmt.Printf("Repository cloned to: %s\n", repoPath)

	// Step 2: Connecting to database
	a.progress.Stage = "connecting"
	a.progress.CurrentStep = 2
	a.progress.Message = "Connecting to Neo4j database..."
	a.addLog("Connecting to Neo4j database...")
	fmt.Println("Connecting to Neo4j database...")
	
	// Get repository from factory
	graphRepo := a.repoFactory.GetGraphRepository()
	if err := graphRepo.Connect(); err != nil {
		return fmt.Errorf("failed to connect to Neo4j: %w", err)
	}
	defer graphRepo.Close() // Ensure connection is closed when function exits

	// Step 3: Parsing
	a.progress.Stage = "parsing"
	a.progress.CurrentStep = 3
	a.progress.Message = "Parsing Go files and extracting functions..."
	a.addLog("Parsing Go files and extracting functions...")
	fmt.Println("Parsing Go files and extracting functions...")
	functions, relationships, err := a.astParser.ParseProject(repoPath)
	if err != nil {
		return fmt.Errorf("failed to parse project: %w", err)
	}

	// Update progress with real numbers
	a.progress.FunctionsFound = len(functions)
	a.progress.RelationsFound = len(relationships)
	a.addLog(fmt.Sprintf("Found %d functions and %d relationships", len(functions), len(relationships)))
	fmt.Printf("Found %d functions and %d relationships\n", len(functions), len(relationships))

	// Step 4: Semantic Analysis
	a.progress.Stage = "semantic_analysis"
	a.progress.CurrentStep = 4
	a.progress.Message = "Performing semantic analysis of functions..."
	a.addLog("Performing semantic analysis of functions...")
	fmt.Println("Performing semantic analysis of functions...")
	
	if a.config.AI.Analysis.Enabled {
		err := a.semanticAnalyzer.AnalyzeFunctionBatch(functions)
		if err != nil {
			a.addLog(fmt.Sprintf("⚠️ Semantic analysis failed: %v", err))
			fmt.Printf("Warning: Semantic analysis failed: %v\n", err)
		} else {
			a.addLog("✅ Semantic analysis completed")
		}
	} else {
		a.addLog("⚠️ Semantic analysis disabled in configuration")
	}

	// Step 5: Storing data
	a.progress.Stage = "storing"
	a.progress.CurrentStep = 5
	a.progress.Message = "Storing data in graph database..."
	a.addLog("Storing data in graph database...")
	fmt.Println("Storing data in graph database...")
	
	// Reuse the existing graphRepo connection
	
	if err := graphRepo.StoreFunctions(ctx, functions); err != nil {
		a.addLog(fmt.Sprintf("❌ Failed to store functions: %v", err))
		return fmt.Errorf("failed to store functions: %w", err)
	}
	a.addLog("✅ Functions stored successfully")

	if err := graphRepo.StoreRelationships(ctx, relationships); err != nil {
		a.addLog(fmt.Sprintf("❌ Failed to store relationships: %v", err))
		return fmt.Errorf("failed to store relationships: %w", err)
	}
	a.addLog("✅ Relationships stored successfully")

	// Mark as complete
	a.progress.Stage = "complete"
	a.progress.IsComplete = true
	a.progress.Message = "Analysis completed successfully!"
	a.addLog("✅ Analysis completed successfully!")

	return nil
}

func (a *Analyzer) addLog(message string) {
	if a == nil {
		return
	}
	
	timestamp := time.Now().Format("15:04:05")
	logEntry := fmt.Sprintf("[%s] %s", timestamp, message)
	
	// Add to buffer, keeping only last 20 messages
	a.logBuffer = append(a.logBuffer, logEntry)
	if len(a.logBuffer) > 20 {
		a.logBuffer = a.logBuffer[1:]
	}
}

func (a *Analyzer) GetProgress() *AnalysisProgress {
	if a == nil || a.progress == nil {
		return &AnalysisProgress{Stage: "ready", TotalSteps: 4}
	}
	
	// Include recent logs
	progress := *a.progress // Copy the struct
	progress.RecentLogs = make([]string, len(a.logBuffer))
	copy(progress.RecentLogs, a.logBuffer)
	
	return &progress
}

func getRepoName(repoURL string) string {
	return filepath.Base(repoURL)
}