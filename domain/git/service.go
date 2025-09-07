package git

import (
	"context"
	"go-analyzer/shared"
)

// Service defines the interface for git operations
type Service interface {
	CloneRepository(ctx context.Context, repoURL, targetPath string) error
	CreateBranch(ctx context.Context, branchName, requirement string) (*shared.FeatureBranch, error)
	ScaffoldBranch(ctx context.Context, branch *shared.FeatureBranch, solution *shared.TechSolution) (*shared.BranchScaffoldResult, error)
}

// Repository represents a git repository
type Repository interface {
	Clone(url, path string) error
	GetRepoPath() string
	SetProgressCallback(callback func(string))
}