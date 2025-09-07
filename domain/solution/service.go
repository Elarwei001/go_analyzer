package solution

import (
	"context"
	"go-analyzer/shared"
)

// Service defines the interface for solution generation operations
type Service interface {
	GenerateSolution(ctx context.Context, mapping *shared.CodeMapping) (*shared.TechSolution, error)
	BuildSolutionContext(ctx context.Context, mapping *shared.CodeMapping) (*shared.SolutionContext, error)
}