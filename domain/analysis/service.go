package analysis

import (
	"context"
	"go-analyzer/ast"
)

// Service defines the interface for code analysis operations
type Service interface {
	AnalyzeRepository(ctx context.Context, repoURL string) error
	GetAnalysisProgress() *AnalysisProgress
	AnalyzeFunctionsBatch(ctx context.Context, functions []*ast.Function) error
}

// SemanticService defines the interface for semantic analysis
type SemanticService interface {
	AnalyzeFunction(ctx context.Context, function *ast.Function) (*ast.SemanticAnalysis, error)
	AnalyzeFunctionBatch(ctx context.Context, functions []*ast.Function) error
}

// AnalysisProgress represents the current state of analysis
type AnalysisProgress struct {
	Stage           string   `json:"stage"`
	CurrentStep     int      `json:"current_step"`
	TotalSteps      int      `json:"total_steps"`
	FunctionsFound  int      `json:"functions_found"`
	RelationsFound  int      `json:"relations_found"`
	IsComplete      bool     `json:"is_complete"`
	Message         string   `json:"message"`
	RecentLogs      []string `json:"recent_logs,omitempty"`
}