package repo

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"

	"go-analyzer/ast"
)

// Neo4jRepository implements the GraphRepository interface using Neo4j
type Neo4jRepository struct {
	driver neo4j.DriverWithContext
	uri    string
	user   string
	pass   string
}

// NewNeo4jRepository creates a new Neo4j repository instance
func NewNeo4jRepository(uri, user, pass string) *Neo4jRepository {
	return &Neo4jRepository{
		uri:  uri,
		user: user,
		pass: pass,
	}
}

func (r *Neo4jRepository) Connect() error {
	var err error
	r.driver, err = neo4j.NewDriverWithContext(r.uri, neo4j.BasicAuth(r.user, r.pass, ""))
	if err != nil {
		return fmt.Errorf("failed to create driver: %w", err)
	}

	ctx := context.Background()
	err = r.driver.VerifyConnectivity(ctx)
	if err != nil {
		return fmt.Errorf("failed to verify connectivity: %w", err)
	}

	if err := r.CreateConstraints(ctx); err != nil {
		return fmt.Errorf("failed to create constraints: %w", err)
	}

	return nil
}

func (r *Neo4jRepository) Close() error {
	if r.driver != nil {
		ctx := context.Background()
		return r.driver.Close(ctx)
	}
	return nil
}

// EnsureConnection ensures the driver is connected and ready
func (r *Neo4jRepository) EnsureConnection() error {
	if r.driver == nil {
		return r.Connect()
	}
	
	// Test the connection
	ctx := context.Background()
	err := r.driver.VerifyConnectivity(ctx)
	if err != nil {
		// Reconnect if connection is lost
		r.driver = nil
		return r.Connect()
	}
	
	return nil
}

func (r *Neo4jRepository) CreateConstraints(ctx context.Context) error {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	constraints := []string{
		"CREATE CONSTRAINT function_id IF NOT EXISTS FOR (f:Function) REQUIRE f.id IS UNIQUE",
		"CREATE INDEX function_name IF NOT EXISTS FOR (f:Function) ON (f.name)",
		"CREATE INDEX function_package IF NOT EXISTS FOR (f:Function) ON (f.package)",
		"CREATE INDEX function_file IF NOT EXISTS FOR (f:Function) ON (f.file)",
		"CREATE INDEX function_conceptual_purpose IF NOT EXISTS FOR (f:Function) ON (f.conceptual_purpose)",
		"CREATE INDEX function_domain_keywords IF NOT EXISTS FOR (f:Function) ON (f.domain_keywords)",
		"CREATE INDEX function_intent_classification IF NOT EXISTS FOR (f:Function) ON (f.intent_classification)",
		"CREATE CONSTRAINT requirement_id IF NOT EXISTS FOR (r:Requirement) REQUIRE r.id IS UNIQUE",
		"CREATE INDEX requirement_domain_context IF NOT EXISTS FOR (r:Requirement) ON (r.domain_context)",
		"CREATE INDEX requirement_type IF NOT EXISTS FOR (r:Requirement) ON (r.requirement_type)",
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

func (r *Neo4jRepository) StoreFunctions(ctx context.Context, functions []*ast.Function) error {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	if err := r.clearExistingData(ctx, session); err != nil {
		return fmt.Errorf("failed to clear existing data: %w", err)
	}

	batchSize := 100
	for i := 0; i < len(functions); i += batchSize {
		end := i + batchSize
		if end > len(functions) {
			end = len(functions)
		}

		batch := functions[i:end]
		if err := r.storeFunctionBatch(ctx, session, batch); err != nil {
			return fmt.Errorf("failed to store function batch: %w", err)
		}
	}

	return nil
}

// ClearAll removes all data from the database
func (r *Neo4jRepository) ClearAll() error {
	ctx := context.Background()
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	return r.clearExistingData(ctx, session)
}

func (r *Neo4jRepository) clearExistingData(ctx context.Context, session neo4j.SessionWithContext) error {
	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, err := tx.Run(ctx, "MATCH (n) DETACH DELETE n", nil)
		return nil, err
	})
	return err
}

func (r *Neo4jRepository) storeFunctionBatch(ctx context.Context, session neo4j.SessionWithContext, functions []*ast.Function) error {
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
			is_exported: fn.is_exported,
			source_code: fn.source_code,
			conceptual_purpose: fn.conceptual_purpose,
			domain_keywords: fn.domain_keywords,
			intent_classification: fn.intent_classification,
			data_flow: fn.data_flow,
			business_rules: fn.business_rules,
			integration_points: fn.integration_points,
			semantic_confidence: fn.semantic_confidence,
			analyzed_at: fn.analyzed_at
		})`

		functionsData := make([]map[string]interface{}, len(functions))
		for i, fn := range functions {
			parametersJSON, _ := json.Marshal(fn.Parameters)
			returnsJSON, _ := json.Marshal(fn.Returns)

			// Prepare semantic analysis data
			var conceptualPurpose, intentClassification, analyzedAt string
			var domainKeywords, businessRules, integrationPoints []string
			var dataFlowJSON string
			var semanticConfidence float64

			if fn.SemanticAnalysis != nil {
				conceptualPurpose = fn.SemanticAnalysis.ConceptualPurpose
				domainKeywords = fn.SemanticAnalysis.DomainKeywords
				intentClassification = fn.SemanticAnalysis.IntentClassification
				businessRules = fn.SemanticAnalysis.BusinessRules
				integrationPoints = fn.SemanticAnalysis.IntegrationPoints
				semanticConfidence = fn.SemanticAnalysis.Confidence
				analyzedAt = fn.SemanticAnalysis.AnalyzedAt.Format("2006-01-02T15:04:05Z")
				
				dataFlowBytes, _ := json.Marshal(fn.SemanticAnalysis.DataFlow)
				dataFlowJSON = string(dataFlowBytes)
			}

			domainKeywordsJSON, _ := json.Marshal(domainKeywords)
			businessRulesJSON, _ := json.Marshal(businessRules)
			integrationPointsJSON, _ := json.Marshal(integrationPoints)

			functionsData[i] = map[string]interface{}{
				"id":                     fn.ID,
				"name":                   fn.Name,
				"package":                fn.Package,
				"file":                   fn.File,
				"start_line":             fn.StartLine,
				"end_line":               fn.EndLine,
				"signature":              fn.Signature,
				"is_method":              fn.IsMethod,
				"receiver":               fn.Receiver,
				"parameters":             string(parametersJSON),
				"returns":                string(returnsJSON),
				"doc_comment":            fn.DocComment,
				"complexity":             fn.Complexity,
				"is_exported":            fn.IsExported,
				"source_code":            fn.SourceCode,
				"conceptual_purpose":     conceptualPurpose,
				"domain_keywords":        string(domainKeywordsJSON),
				"intent_classification":  intentClassification,
				"data_flow":              dataFlowJSON,
				"business_rules":         string(businessRulesJSON),
				"integration_points":     string(integrationPointsJSON),
				"semantic_confidence":    semanticConfidence,
				"analyzed_at":            analyzedAt,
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

func (r *Neo4jRepository) StoreRelationships(ctx context.Context, relationships []*ast.Relationship) error {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	batchSize := 100
	for i := 0; i < len(relationships); i += batchSize {
		end := i + batchSize
		if end > len(relationships) {
			end = len(relationships)
		}

		batch := relationships[i:end]
		if err := r.storeRelationshipBatch(ctx, session, batch); err != nil {
			return fmt.Errorf("failed to store relationship batch: %w", err)
		}
	}

	return nil
}

func (r *Neo4jRepository) storeRelationshipBatch(ctx context.Context, session neo4j.SessionWithContext, relationships []*ast.Relationship) error {
	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		cypher := `
		UNWIND $relationships AS rel
		MATCH (source:Function {id: rel.source})
		MATCH (target:Function {id: rel.target})
		CREATE (source)-[r:` + string(ast.RelationshipCalls) + ` {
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

func (r *Neo4jRepository) GetFunctionsByPackage(ctx context.Context, packageName string) ([]*ast.Function, error) {
	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		cypher := "MATCH (f:Function) WHERE f.package = $package RETURN f"
		params := map[string]interface{}{"package": packageName}
		result, err := tx.Run(ctx, cypher, params)
		if err != nil {
			return nil, err
		}
		
		var functions []*ast.Function
		for result.Next(ctx) {
			record := result.Record()
			nodeValue, found := record.Get("f")
			if !found {
				continue
			}
			
			node := nodeValue.(neo4j.Node)
			function := r.nodeToFunction(node)
			functions = append(functions, function)
		}
		
		return functions, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]*ast.Function), nil
}

func (r *Neo4jRepository) nodeToFunction(node neo4j.Node) *ast.Function {
	props := node.Props
	
	fn := &ast.Function{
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

// QueryFunctionsBySemantics searches functions by semantic criteria
func (r *Neo4jRepository) QueryFunctionsBySemantics(ctx context.Context, domainContext, intentClassification string, keywords []string) ([]*ast.Function, error) {
	if err := r.EnsureConnection(); err != nil {
		return nil, fmt.Errorf("failed to ensure Neo4j connection: %w", err)
	}

	session := r.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	// Simple implementation - in real world this would be more sophisticated
	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		cypher := `
		MATCH (f:Function)
		WHERE f.semantic_analysis IS NOT NULL
		RETURN f`

		result, err := tx.Run(ctx, cypher, nil)
		if err != nil {
			return nil, err
		}

		var functions []*ast.Function
		for result.Next(ctx) {
			record := result.Record()
			nodeValue, found := record.Get("f")
			if !found {
				continue
			}

			node := nodeValue.(neo4j.Node)
			function := r.nodeToFunction(node)
			functions = append(functions, function)
		}

		return functions, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]*ast.Function), nil
}
