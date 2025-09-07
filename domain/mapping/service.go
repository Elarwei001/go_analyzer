package mapping

import (
	"context"
	"go-analyzer/ast"
)

// Service defines the interface for code mapping operations
type Service interface {
	MapRequirementToCode(ctx context.Context, req *RequirementAnalysis) ([]*ast.Function, error)
	FilterAndRankFunctions(ctx context.Context, functions []*ast.Function, req *RequirementAnalysis) ([]RelevantFunction, error)
}

// RequirementAnalysis represents a processed requirement
type RequirementAnalysis struct {
	ID                string    `json:"id"`
	RawText           string    `json:"raw_text"`
	Intent            string    `json:"intent"`
	Entities          []Entity  `json:"entities"`
	DomainContext     string    `json:"domain_context"`
	RequirementType   string    `json:"requirement_type"`
	SemanticEmbedding []float32 `json:"semantic_embedding,omitempty"`
}

type Entity struct {
	Text       string  `json:"text"`
	Type       string  `json:"type"`
	Confidence float64 `json:"confidence"`
}

type RelevantFunction struct {
	Function       *ast.Function `json:"function"`
	RelevanceScore float64       `json:"relevance_score"`
	ReasoningPath  []string      `json:"reasoning_path"`
	ChangeType     string        `json:"change_type"`
}