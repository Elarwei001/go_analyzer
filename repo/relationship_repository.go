package repo

import (
	"context"
	"go-analyzer/ast"
	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

// RelationshipRepositoryImpl implements relationship-specific repository operations
type RelationshipRepositoryImpl struct {
	*Neo4jRepository
}

// NewRelationshipRepository creates a relationship repository
func NewRelationshipRepository(neo4jRepo *Neo4jRepository) *RelationshipRepositoryImpl {
	return &RelationshipRepositoryImpl{Neo4jRepository: neo4jRepo}
}

// Store stores relationships in the repository
func (r *RelationshipRepositoryImpl) Store(ctx context.Context, relationships []*ast.Relationship) error {
	if err := r.EnsureConnection(); err != nil {
		return err
	}

	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	return r.storeRelationshipBatch(ctx, session, relationships)
}

// GetBySource retrieves relationships by source function ID
func (r *RelationshipRepositoryImpl) GetBySource(ctx context.Context, sourceID string) ([]*ast.Relationship, error) {
	if err := r.EnsureConnection(); err != nil {
		return nil, err
	}

	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	result, err := session.Run(ctx, 
		"MATCH (source:Function {id: $sourceID})-[r]->(target:Function) RETURN r, source, target", 
		map[string]interface{}{"sourceID": sourceID})
	if err != nil {
		return nil, err
	}

	var relationships []*ast.Relationship
	for result.Next(ctx) {
		record := result.Record()
		if rel, found := record.Get("r"); found {
			if relNode, ok := rel.(neo4j.Relationship); ok {
				relationship := r.relationshipToStruct(relNode)
				relationships = append(relationships, relationship)
			}
		}
	}

	return relationships, result.Err()
}

// GetByTarget retrieves relationships by target function ID
func (r *RelationshipRepositoryImpl) GetByTarget(ctx context.Context, targetID string) ([]*ast.Relationship, error) {
	if err := r.EnsureConnection(); err != nil {
		return nil, err
	}

	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	result, err := session.Run(ctx, 
		"MATCH (source:Function)-[r]->(target:Function {id: $targetID}) RETURN r, source, target", 
		map[string]interface{}{"targetID": targetID})
	if err != nil {
		return nil, err
	}

	var relationships []*ast.Relationship
	for result.Next(ctx) {
		record := result.Record()
		if rel, found := record.Get("r"); found {
			if relNode, ok := rel.(neo4j.Relationship); ok {
				relationship := r.relationshipToStruct(relNode)
				relationships = append(relationships, relationship)
			}
		}
	}

	return relationships, result.Err()
}

// GetAll retrieves all relationships
func (r *RelationshipRepositoryImpl) GetAll(ctx context.Context) ([]*ast.Relationship, error) {
	if err := r.EnsureConnection(); err != nil {
		return nil, err
	}

	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	result, err := session.Run(ctx, "MATCH (source:Function)-[r]->(target:Function) RETURN r, source, target", nil)
	if err != nil {
		return nil, err
	}

	var relationships []*ast.Relationship
	for result.Next(ctx) {
		record := result.Record()
		if rel, found := record.Get("r"); found {
			if relNode, ok := rel.(neo4j.Relationship); ok {
				relationship := r.relationshipToStruct(relNode)
				relationships = append(relationships, relationship)
			}
		}
	}

	return relationships, result.Err()
}

// relationshipToStruct converts a Neo4j relationship to our domain struct
func (r *RelationshipRepositoryImpl) relationshipToStruct(rel neo4j.Relationship) *ast.Relationship {
	props := rel.Props
	
	relationship := &ast.Relationship{
		ID:     getString(props, "id"),
		Type:   ast.RelationshipType(getString(props, "type")),
		Source: rel.StartElementId,
		Target: rel.EndElementId,
	}

	// Parse call site if present
	if callSiteStr := getString(props, "call_site"); callSiteStr != "" {
		// This would need proper JSON unmarshaling in a real implementation
		relationship.CallSite = &ast.CallSite{
			File: callSiteStr,
		}
	}

	return relationship
}

