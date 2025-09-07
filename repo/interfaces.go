package repo

import (
	"context"
	"go-analyzer/ast"
)

// FunctionRepository defines the interface for function data operations
type FunctionRepository interface {
	Store(ctx context.Context, functions []*ast.Function) error
	GetByPackage(ctx context.Context, packageName string) ([]*ast.Function, error)
	QueryBySemantics(ctx context.Context, domainContext, intentClassification string, keywords []string) ([]*ast.Function, error)
	GetAll(ctx context.Context) ([]*ast.Function, error)
}

// RelationshipRepository defines the interface for relationship data operations
type RelationshipRepository interface {
	Store(ctx context.Context, relationships []*ast.Relationship) error
	GetBySource(ctx context.Context, sourceID string) ([]*ast.Relationship, error)
	GetByTarget(ctx context.Context, targetID string) ([]*ast.Relationship, error)
	GetAll(ctx context.Context) ([]*ast.Relationship, error)
}

// GraphRepository combines both function and relationship operations
type GraphRepository interface {
	// Connection management
	Connect() error
	Close() error
	ClearAll() error
	CreateConstraints(ctx context.Context) error
	
	// Function operations
	StoreFunctions(ctx context.Context, functions []*ast.Function) error
	GetFunctionsByPackage(ctx context.Context, packageName string) ([]*ast.Function, error)
	QueryFunctionsBySemantics(ctx context.Context, domainContext, intentClassification string, keywords []string) ([]*ast.Function, error)
	
	// Relationship operations
	StoreRelationships(ctx context.Context, relationships []*ast.Relationship) error
}

// UnitOfWork defines transaction-like operations
type UnitOfWork interface {
	Begin() error
	Commit() error
	Rollback() error
}