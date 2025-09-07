package shared

import (
	"time"

	"go-analyzer/ast"
)

// Requirement analysis models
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

type CodeMapping struct {
	RequirementID     string             `json:"requirement_id"`
	RelevantFunctions []RelevantFunction `json:"relevant_functions"`
	ContextBoundary   ContextBoundary    `json:"context_boundary"`
	ConfidenceScore   float64            `json:"confidence_score"`
	CreatedAt         time.Time          `json:"created_at"`
}

type RelevantFunction struct {
	Function       *ast.Function `json:"function"`
	RelevanceScore float64       `json:"relevance_score"`
	ReasoningPath  []string      `json:"reasoning_path"`
	ChangeType     string        `json:"change_type"`
}

type ContextBoundary struct {
	CoreFunctions      []string `json:"core_functions"`
	DependentFunctions []string `json:"dependent_functions"`
	SharedComponents   []string `json:"shared_components"`
	ExternalAPIs       []string `json:"external_apis"`
}

type TechSolution struct {
	RequirementID      string               `json:"requirement_id"`
	Title              string               `json:"title"`
	Summary            string               `json:"summary"`
	TechnicalApproach  string               `json:"technical_approach"`
	ImplementationPlan []ImplementationStep `json:"implementation_plan"`
	RiskAssessment     []Risk               `json:"risk_assessment"`
	Context            SolutionContext      `json:"context"`
	GeneratedAt        time.Time            `json:"generated_at"`
}

type ImplementationStep struct {
	Order       int      `json:"order"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Files       []string `json:"files"`
	Functions   []string `json:"functions"`
	Effort      string   `json:"effort"`
}

type Risk struct {
	Type        string `json:"type"`
	Description string `json:"description"`
	Impact      string `json:"impact"`
	Mitigation  string `json:"mitigation"`
}

type SolutionContext struct {
	RelevantFunctions  []*ast.Function `json:"relevant_functions"`
	DependencyGraph    [][]string      `json:"dependency_graph"`
	AffectedComponents []string        `json:"affected_components"`
}

// FeatureBranch represents a git branch created for implementing a feature
type FeatureBranch struct {
	Name        string    `json:"name"`
	Requirement string    `json:"requirement"`
	CreatedAt   time.Time `json:"created_at"`
	BaseBranch  string    `json:"base_branch"`
}

// BranchScaffoldResult represents the result of branch creation and scaffolding
type BranchScaffoldResult struct {
	Branch           *FeatureBranch `json:"branch"`
	ScaffoldingFiles []string       `json:"scaffolding_files"`
	Success          bool           `json:"success"`
	Message          string         `json:"message"`
}