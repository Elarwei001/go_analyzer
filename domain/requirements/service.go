package requirements

import (
	"context"
	"time"
)

// Service defines the interface for requirements processing operations
type Service interface {
	ProcessRequirementFile(ctx context.Context, filepath string) (*RequirementAnalysis, error)
	ProcessRequirementText(ctx context.Context, text string) (*RequirementAnalysis, error)
	GenerateFullSolution(ctx context.Context, text string) (*FullSolution, error)
}

type RequirementAnalysis struct {
	ID                string            `json:"id"`
	RawText           string            `json:"raw_text"`
	Intent            string            `json:"intent"`
	Entities          []Entity          `json:"entities"`
	DomainContext     string            `json:"domain_context"`
	RequirementType   string            `json:"requirement_type"`
	SemanticEmbedding []float32         `json:"semantic_embedding,omitempty"`
	AnalyzedAt        time.Time         `json:"analyzed_at"`
}

type Entity struct {
	Text       string  `json:"text"`
	Type       string  `json:"type"`
	Confidence float64 `json:"confidence"`
}

type FullSolution struct {
	Requirement *RequirementAnalysis `json:"requirement"`
	Mapping     *CodeMapping         `json:"mapping"`
	Solution    *TechSolution        `json:"solution"`
	Branch      *BranchResult        `json:"branch,omitempty"`
}

type CodeMapping struct {
	RequirementID   string    `json:"requirement_id"`
	ConfidenceScore float64   `json:"confidence_score"`
	CreatedAt       time.Time `json:"created_at"`
}

type TechSolution struct {
	RequirementID     string    `json:"requirement_id"`
	Title             string    `json:"title"`
	Summary           string    `json:"summary"`
	TechnicalApproach string    `json:"technical_approach"`
	GeneratedAt       time.Time `json:"generated_at"`
}

type BranchResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}