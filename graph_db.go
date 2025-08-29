package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type GraphDatabase struct {
	driver neo4j.DriverWithContext
	uri    string
	user   string
	pass   string
}

func NewGraphDatabase(uri, user, pass string) *GraphDatabase {
	return &GraphDatabase{
		uri:  uri,
		user: user,
		pass: pass,
	}
}

func (g *GraphDatabase) Connect() error {
	var err error
	g.driver, err = neo4j.NewDriverWithContext(g.uri, neo4j.BasicAuth(g.user, g.pass, ""))
	if err != nil {
		return fmt.Errorf("failed to create driver: %w", err)
	}

	ctx := context.Background()
	err = g.driver.VerifyConnectivity(ctx)
	if err != nil {
		return fmt.Errorf("failed to verify connectivity: %w", err)
	}

	if err := g.createConstraints(ctx); err != nil {
		return fmt.Errorf("failed to create constraints: %w", err)
	}

	return nil
}

func (g *GraphDatabase) Close() error {
	if g.driver != nil {
		ctx := context.Background()
		return g.driver.Close(ctx)
	}
	return nil
}

func (g *GraphDatabase) createConstraints(ctx context.Context) error {
	session := g.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	constraints := []string{
		"CREATE CONSTRAINT function_id IF NOT EXISTS FOR (f:Function) REQUIRE f.id IS UNIQUE",
		"CREATE INDEX function_name IF NOT EXISTS FOR (f:Function) ON (f.name)",
		"CREATE INDEX function_package IF NOT EXISTS FOR (f:Function) ON (f.package)",
		"CREATE INDEX function_file IF NOT EXISTS FOR (f:Function) ON (f.file)",
	}

	for _, constraint := range constraints {
		_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
			_, err := tx.Run(ctx, constraint, nil)
			return nil, err
		})
		if err != nil {
			fmt.Printf("Warning: Failed to create constraint/index: %v\n", err)
		}
	}

	return nil
}

func (g *GraphDatabase) StoreFunctions(functions []*Function) error {
	ctx := context.Background()
	session := g.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	if err := g.clearExistingData(ctx, session); err != nil {
		return fmt.Errorf("failed to clear existing data: %w", err)
	}

	batchSize := 100
	for i := 0; i < len(functions); i += batchSize {
		end := i + batchSize
		if end > len(functions) {
			end = len(functions)
		}

		batch := functions[i:end]
		if err := g.storeFunctionBatch(ctx, session, batch); err != nil {
			return fmt.Errorf("failed to store function batch: %w", err)
		}
	}

	return nil
}

func (g *GraphDatabase) clearExistingData(ctx context.Context, session neo4j.SessionWithContext) error {
	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, err := tx.Run(ctx, "MATCH (n) DETACH DELETE n", nil)
		return nil, err
	})
	return err
}

func (g *GraphDatabase) storeFunctionBatch(ctx context.Context, session neo4j.SessionWithContext, functions []*Function) error {
	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		cypher := `
		UNWIND $functions AS fn
		CREATE (f:Function {
			id: fn.id,
			name: fn.name,
			package: fn.package,
			file: fn.file,
			start_line: fn.start_line,
			end_line: fn.end_line,
			signature: fn.signature,
			is_method: fn.is_method,
			receiver: fn.receiver,
			parameters: fn.parameters,
			returns: fn.returns,
			doc_comment: fn.doc_comment,
			complexity: fn.complexity,
			is_exported: fn.is_exported
		})`

		functionsData := make([]map[string]interface{}, len(functions))
		for i, fn := range functions {
			parametersJSON, _ := json.Marshal(fn.Parameters)
			returnsJSON, _ := json.Marshal(fn.Returns)

			functionsData[i] = map[string]interface{}{
				"id":           fn.ID,
				"name":         fn.Name,
				"package":      fn.Package,
				"file":         fn.File,
				"start_line":   fn.StartLine,
				"end_line":     fn.EndLine,
				"signature":    fn.Signature,
				"is_method":    fn.IsMethod,
				"receiver":     fn.Receiver,
				"parameters":   string(parametersJSON),
				"returns":      string(returnsJSON),
				"doc_comment":  fn.DocComment,
				"complexity":   fn.Complexity,
				"is_exported":  fn.IsExported,
			}
		}

		params := map[string]interface{}{
			"functions": functionsData,
		}

		_, err := tx.Run(ctx, cypher, params)
		return nil, err
	})

	return err
}

func (g *GraphDatabase) StoreRelationships(relationships []*Relationship) error {
	ctx := context.Background()
	session := g.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	batchSize := 100
	for i := 0; i < len(relationships); i += batchSize {
		end := i + batchSize
		if end > len(relationships) {
			end = len(relationships)
		}

		batch := relationships[i:end]
		if err := g.storeRelationshipBatch(ctx, session, batch); err != nil {
			return fmt.Errorf("failed to store relationship batch: %w", err)
		}
	}

	return nil
}

func (g *GraphDatabase) storeRelationshipBatch(ctx context.Context, session neo4j.SessionWithContext, relationships []*Relationship) error {
	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		cypher := `
		UNWIND $relationships AS rel
		MATCH (source:Function {id: rel.source})
		MATCH (target:Function {id: rel.target})
		CREATE (source)-[r:` + string(RelationshipCalls) + ` {
			id: rel.id,
			type: rel.type,
			call_site: rel.call_site
		}]->(target)`

		relationshipsData := make([]map[string]interface{}, 0, len(relationships))
		for _, rel := range relationships {
			callSiteJSON := ""
			if rel.CallSite != nil {
				callSiteData, _ := json.Marshal(rel.CallSite)
				callSiteJSON = string(callSiteData)
			}

			relationshipsData = append(relationshipsData, map[string]interface{}{
				"id":        rel.ID,
				"type":      string(rel.Type),
				"source":    rel.Source,
				"target":    rel.Target,
				"call_site": callSiteJSON,
			})
		}

		params := map[string]interface{}{
			"relationships": relationshipsData,
		}

		_, err := tx.Run(ctx, cypher, params)
		return nil, err
	})

	return err
}

func (g *GraphDatabase) GetFunctionsByPackage(packageName string) ([]*Function, error) {
	ctx := context.Background()
	session := g.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		cypher := "MATCH (f:Function) WHERE f.package = $package RETURN f"
		params := map[string]interface{}{"package": packageName}
		result, err := tx.Run(ctx, cypher, params)
		if err != nil {
			return nil, err
		}
		
		var functions []*Function
		for result.Next(ctx) {
			record := result.Record()
			nodeValue, found := record.Get("f")
			if !found {
				continue
			}
			
			node := nodeValue.(neo4j.Node)
			function := g.nodeToFunction(node)
			functions = append(functions, function)
		}
		
		return functions, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]*Function), nil
}

func (g *GraphDatabase) nodeToFunction(node neo4j.Node) *Function {
	props := node.Props
	
	fn := &Function{
		ID:         getString(props, "id"),
		Name:       getString(props, "name"),
		Package:    getString(props, "package"),
		File:       getString(props, "file"),
		StartLine:  int(getInt64(props, "start_line")),
		EndLine:    int(getInt64(props, "end_line")),
		Signature:  getString(props, "signature"),
		IsMethod:   getBool(props, "is_method"),
		Receiver:   getString(props, "receiver"),
		DocComment: getString(props, "doc_comment"),
		Complexity: int(getInt64(props, "complexity")),
		IsExported: getBool(props, "is_exported"),
	}

	parametersJSON := getString(props, "parameters")
	if parametersJSON != "" {
		json.Unmarshal([]byte(parametersJSON), &fn.Parameters)
	}

	returnsJSON := getString(props, "returns")
	if returnsJSON != "" {
		json.Unmarshal([]byte(returnsJSON), &fn.Returns)
	}

	return fn
}

func getString(props map[string]interface{}, key string) string {
	if val, exists := props[key]; exists && val != nil {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func getInt64(props map[string]interface{}, key string) int64 {
	if val, exists := props[key]; exists && val != nil {
		if i64, ok := val.(int64); ok {
			return i64
		}
	}
	return 0
}

func getBool(props map[string]interface{}, key string) bool {
	if val, exists := props[key]; exists && val != nil {
		if b, ok := val.(bool); ok {
			return b
		}
	}
	return false
}