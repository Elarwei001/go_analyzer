package demo

import (
	"fmt"

	"go-analyzer/repo"
	"go-analyzer/shared"
)

// DemoGenerator creates automatic demonstrations for analyzed repositories
type DemoGenerator struct {
	repoFactory *repo.RepositoryFactory
	config      *shared.Config
}

// DemoQuery represents a demonstration query with explanation
type DemoQuery struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Query       string `json:"query"`
	Category    string `json:"category"`
	Explanation string `json:"explanation"`
}

// DemoResult holds the results of a demo execution
type DemoResult struct {
	Query     *DemoQuery    `json:"query"`
	Results   []interface{} `json:"results"`
	Count     int           `json:"count"`
	ExecuteMS int64         `json:"execute_ms"`
}

func NewDemoGenerator(repoFactory *repo.RepositoryFactory, config *shared.Config) *DemoGenerator {
	return &DemoGenerator{
		repoFactory: repoFactory,
		config:      config,
	}
}

// GetDemoQueries returns a curated list of demonstration queries
func (dg *DemoGenerator) GetDemoQueries() ([]*DemoQuery, error) {
	return []*DemoQuery{
		{
			Title:       "Function Overview",
			Description: "Get an overview of all functions in the codebase",
			Query:       "MATCH (f:Function) RETURN f.name, f.package, f.complexity ORDER BY f.complexity DESC LIMIT 10",
			Category:    "overview",
			Explanation: "This query provides insight into the codebase structure by listing the most complex functions, helping identify areas that might need refactoring.",
		},
		{
			Title:       "Package Dependencies",
			Description: "Analyze package-level relationships",
			Query:       "MATCH (f1:Function)-[:CALLS]->(f2:Function) WHERE f1.package <> f2.package RETURN DISTINCT f1.package, f2.package, COUNT(*) as calls ORDER BY calls DESC",
			Category:    "dependencies",
			Explanation: "Understanding inter-package dependencies is crucial for software architecture. This reveals which packages are tightly coupled.",
		},
		{
			Title:       "High-Complexity Functions",
			Description: "Find functions with high cyclomatic complexity",
			Query:       "MATCH (f:Function) WHERE f.complexity > 10 RETURN f.name, f.package, f.complexity, f.file ORDER BY f.complexity DESC",
			Category:    "complexity",
			Explanation: "High complexity functions are harder to understand, test, and maintain. This query helps identify refactoring candidates.",
		},
		{
			Title:       "Function Call Patterns",
			Description: "Analyze which functions are called most frequently",
			Query:       "MATCH (f:Function)<-[:CALLS]-(caller) RETURN f.name, f.package, COUNT(caller) as call_count ORDER BY call_count DESC LIMIT 15",
			Category:    "patterns",
			Explanation: "Functions with many callers are critical to the system. Changes to these functions have wide-reaching impact.",
		},
		{
			Title:       "Exported Function Analysis",
			Description: "Focus on the public API of each package",
			Query:       "MATCH (f:Function) WHERE f.is_exported = true RETURN f.package, COUNT(f) as exported_count ORDER BY exported_count DESC",
			Category:    "api",
			Explanation: "Exported functions form the public API. Understanding the API surface helps evaluate package design and encapsulation.",
		},
		{
			Title:       "Semantic Keyword Analysis",
			Description: "Functions grouped by semantic keywords",
			Query:       "MATCH (f:Function) WHERE f.semantic_analysis IS NOT NULL RETURN f.semantic_analysis.domain_keywords as keywords, COUNT(f) as function_count ORDER BY function_count DESC LIMIT 10",
			Category:    "semantics",
			Explanation: "Semantic analysis reveals the business domain concepts present in code, helping understand what the software actually does.",
		},
		{
			Title:       "Cross-Package Function Calls",
			Description: "Identify functions that bridge different packages",
			Query:       "MATCH (f1:Function)-[:CALLS]->(f2:Function) WHERE f1.package <> f2.package RETURN f1.name, f1.package, f2.name, f2.package LIMIT 20",
			Category:    "integration",
			Explanation: "Cross-package calls represent integration points in the system. These are important for understanding system boundaries.",
		},
		{
			Title:       "Semantic Intent Classification",
			Description: "Group functions by their classified intent",
			Query:       "MATCH (f:Function) WHERE f.semantic_analysis IS NOT NULL RETURN f.semantic_analysis.intent_classification as intent, COUNT(f) as count ORDER BY count DESC",
			Category:    "semantics",
			Explanation: "Intent classification helps understand the purpose distribution in your codebase - how much is business logic vs infrastructure code.",
		},
		{
			Title:       "Potential Error Handling Functions",
			Description: "Functions likely involved in error handling",
			Query:       "MATCH (f:Function) WHERE f.name CONTAINS 'error' OR f.name CONTAINS 'Error' OR f.name CONTAINS 'fail' OR f.name CONTAINS 'validate' RETURN f.name, f.package, f.complexity",
			Category:    "reliability",
			Explanation: "Error handling is critical for robust software. This identifies functions responsible for validation, error checking, and fault tolerance.",
		},
	}, nil
}

// ExecuteDemo runs a demo query and returns the results with timing
// TODO: Refactor to use repository pattern
func (dg *DemoGenerator) ExecuteDemo(demo *DemoQuery) (*DemoResult, error) {
	return nil, fmt.Errorf("demo execution not implemented with new repository pattern")
}