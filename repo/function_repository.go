package repo

import (
	"context"
	"go-analyzer/ast"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

// FunctionRepositoryImpl implements function-specific repository operations
type FunctionRepositoryImpl struct {
	*Neo4jRepository
}

// NewFunctionRepository creates a function repository
func NewFunctionRepository(neo4jRepo *Neo4jRepository) *FunctionRepositoryImpl {
	return &FunctionRepositoryImpl{Neo4jRepository: neo4jRepo}
}

// Store stores functions in the repository
func (r *FunctionRepositoryImpl) Store(ctx context.Context, functions []*ast.Function) error {
	if err := r.EnsureConnection(); err != nil {
		return err
	}

	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	if err := r.clearExistingFunctions(ctx, session); err != nil {
		return err
	}

	return r.storeFunctionBatch(ctx, session, functions)
}

// GetByPackage retrieves functions by package name
func (r *FunctionRepositoryImpl) GetByPackage(ctx context.Context, packageName string) ([]*ast.Function, error) {
	return r.Neo4jRepository.GetFunctionsByPackage(ctx, packageName)
}

// QueryBySemantics retrieves functions by semantic criteria
func (r *FunctionRepositoryImpl) QueryBySemantics(ctx context.Context, domainContext, intentClassification string, keywords []string) ([]*ast.Function, error) {
	return r.Neo4jRepository.QueryFunctionsBySemantics(ctx, domainContext, intentClassification, keywords)
}

// GetAll retrieves all functions
func (r *FunctionRepositoryImpl) GetAll(ctx context.Context) ([]*ast.Function, error) {
	if err := r.EnsureConnection(); err != nil {
		return nil, err
	}

	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	result, err := session.Run(ctx, "MATCH (f:Function) RETURN f", nil)
	if err != nil {
		return nil, err
	}

	var functions []*ast.Function
	for result.Next(ctx) {
		record := result.Record()
		if node, found := record.Get("f"); found {
			if functionNode, ok := node.(neo4j.Node); ok {
				functions = append(functions, r.nodeToFunction(functionNode))
			}
		}
	}

	return functions, result.Err()
}

// clearExistingFunctions removes all existing functions
func (r *FunctionRepositoryImpl) clearExistingFunctions(ctx context.Context, session neo4j.SessionWithContext) error {
	_, err := session.Run(ctx, "MATCH (n:Function) DELETE n", nil)
	return err
}