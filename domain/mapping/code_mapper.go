package mapping

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"

	"go-analyzer/ast"
	"go-analyzer/repo"
	"go-analyzer/shared"
)

// SemanticAnalyzer interface for semantic analysis operations
type SemanticAnalyzer interface {
	AnalyzeRequirement(requirement string) (*shared.RequirementAnalysis, error)
}

type CodeMapper struct {
	repoFactory       *repo.RepositoryFactory
	semanticAnalyzer  SemanticAnalyzer
	config            *shared.Config
}

func NewCodeMapper(repoFactory *repo.RepositoryFactory, semanticAnalyzer SemanticAnalyzer, config *shared.Config) *CodeMapper {
	return &CodeMapper{
		repoFactory:      repoFactory,
		semanticAnalyzer: semanticAnalyzer,
		config:           config,
	}
}

// MapRequirementToCode finds relevant code sections for a given requirement
func (cm *CodeMapper) MapRequirementToCode(requirement string) (*shared.CodeMapping, error) {
	// Step 1: Analyze the requirement
	reqAnalysis, err := cm.semanticAnalyzer.AnalyzeRequirement(requirement)
	if err != nil {
		return nil, fmt.Errorf("failed to analyze requirement: %w", err)
	}

	// Step 2: Get all functions from database
	functions, err := cm.getAllFunctions()
	if err != nil {
		return nil, fmt.Errorf("failed to retrieve functions: %w", err)
	}

	// Step 3: Score relevance of each function
	relevantFunctions := cm.scoreRelevance(reqAnalysis, functions)

	// Step 4: Build context boundary
	contextBoundary := cm.buildContextBoundary(relevantFunctions, functions)

	// Step 5: Calculate overall confidence
	confidenceScore := cm.calculateOverallConfidence(relevantFunctions)

	mapping := &shared.CodeMapping{
		RequirementID:     reqAnalysis.ID,
		RelevantFunctions: relevantFunctions,
		ContextBoundary:   contextBoundary,
		ConfidenceScore:   confidenceScore,
	}

	return mapping, nil
}

func (cm *CodeMapper) getAllFunctions() ([]*ast.Function, error) {
	// Get repository instance
	graphRepo := cm.repoFactory.GetGraphRepository()
	if err := graphRepo.Connect(); err != nil {
		return nil, fmt.Errorf("failed to ensure database connection: %w", err)
	}
	defer graphRepo.Close()
	
	// Use QueryFunctionsBySemantics with empty parameters to get all functions
	functions, err := graphRepo.QueryFunctionsBySemantics(context.Background(), "", "", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to query functions from Neo4j: %w", err)
	}
	
	return functions, nil
}

// scoreRelevance calculates relevance scores for functions based on requirement analysis
func (cm *CodeMapper) scoreRelevance(reqAnalysis *shared.RequirementAnalysis, functions []*ast.Function) []shared.RelevantFunction {
	var relevantFunctions []shared.RelevantFunction

	for _, fn := range functions {
		if fn.SemanticAnalysis == nil {
			continue // Skip functions without semantic analysis
		}

		score := cm.calculateRelevanceScore(reqAnalysis, fn)
		reasoningPath := cm.buildReasoningPath(reqAnalysis, fn)
		changeType := cm.determineChangeType(reqAnalysis, fn)

		if score > 0.1 { // Only include functions with some relevance
			relevantFunctions = append(relevantFunctions, shared.RelevantFunction{
				Function:       fn,
				RelevanceScore: score,
				ReasoningPath:  reasoningPath,
				ChangeType:     changeType,
			})
		}
	}

	// Sort by relevance score (highest first)
	sort.Slice(relevantFunctions, func(i, j int) bool {
		return relevantFunctions[i].RelevanceScore > relevantFunctions[j].RelevanceScore
	})

	// Keep only top N most relevant functions
	maxFunctions := 20
	if len(relevantFunctions) > maxFunctions {
		relevantFunctions = relevantFunctions[:maxFunctions]
	}

	return relevantFunctions
}

// calculateRelevanceScore computes a relevance score between requirement and function
func (cm *CodeMapper) calculateRelevanceScore(reqAnalysis *shared.RequirementAnalysis, fn *ast.Function) float64 {
	semantic := fn.SemanticAnalysis
	score := 0.0

	// 1. Domain context matching (40% weight)
	if reqAnalysis.DomainContext != "" && semantic.ConceptualPurpose != "" {
		contextScore := cm.calculateTextSimilarity(reqAnalysis.DomainContext, semantic.ConceptualPurpose)
		score += contextScore * 0.4
	}

	// 2. Intent classification matching (25% weight)
	intentScore := cm.calculateIntentScore(reqAnalysis, semantic)
	score += intentScore * 0.25

	// 3. Entity matching (25% weight)  
	entityScore := cm.calculateEntityScore(reqAnalysis, semantic)
	score += entityScore * 0.25

	// 4. Keyword matching (10% weight)
	keywordScore := cm.calculateKeywordScore(reqAnalysis, semantic)
	score += keywordScore * 0.1

	return math.Min(score, 1.0)
}

func (cm *CodeMapper) calculateTextSimilarity(text1, text2 string) float64 {
	// Simple word overlap similarity
	words1 := strings.Fields(strings.ToLower(text1))
	words2 := strings.Fields(strings.ToLower(text2))
	
	if len(words1) == 0 || len(words2) == 0 {
		return 0.0
	}

	// Create word sets
	set1 := make(map[string]bool)
	set2 := make(map[string]bool)
	
	for _, word := range words1 {
		set1[word] = true
	}
	for _, word := range words2 {
		set2[word] = true
	}

	// Calculate Jaccard similarity
	intersection := 0
	for word := range set1 {
		if set2[word] {
			intersection++
		}
	}

	union := len(set1) + len(set2) - intersection
	if union == 0 {
		return 0.0
	}

	return float64(intersection) / float64(union)
}

func (cm *CodeMapper) calculateIntentScore(reqAnalysis *shared.RequirementAnalysis, semantic *ast.SemanticAnalysis) float64 {
	// Map requirement types to intent classifications
	intentMappings := map[string][]string{
		"feature":     {"CRUD_CREATE", "BUSINESS_LOGIC", "INTEGRATION"},
		"bugfix":      {"VALIDATION", "BUSINESS_LOGIC", "UTILITY"},
		"enhancement": {"CRUD_UPDATE", "TRANSFORMATION", "BUSINESS_LOGIC"},
		"security":    {"AUTHENTICATION", "AUTHORIZATION", "VALIDATION"},
	}

	expectedIntents, exists := intentMappings[reqAnalysis.RequirementType]
	if !exists {
		return 0.0
	}

	for _, intent := range expectedIntents {
		if semantic.IntentClassification == intent {
			return 1.0
		}
	}

	return 0.0
}

func (cm *CodeMapper) calculateEntityScore(reqAnalysis *shared.RequirementAnalysis, semantic *ast.SemanticAnalysis) float64 {
	if len(reqAnalysis.Entities) == 0 {
		return 0.0
	}

	totalScore := 0.0
	totalWeight := 0.0

	for _, entity := range reqAnalysis.Entities {
		entityText := strings.ToLower(entity.Text)
		weight := entity.Confidence
		totalWeight += weight

		// Check against domain keywords
		for _, keyword := range semantic.DomainKeywords {
			if strings.Contains(strings.ToLower(keyword), entityText) ||
				strings.Contains(entityText, strings.ToLower(keyword)) {
				totalScore += weight
				break
			}
		}

		// Check against conceptual purpose
		if strings.Contains(strings.ToLower(semantic.ConceptualPurpose), entityText) {
			totalScore += weight * 0.5
		}
	}

	if totalWeight == 0 {
		return 0.0
	}

	return math.Min(totalScore/totalWeight, 1.0)
}

func (cm *CodeMapper) calculateKeywordScore(reqAnalysis *shared.RequirementAnalysis, semantic *ast.SemanticAnalysis) float64 {
	reqWords := strings.Fields(strings.ToLower(reqAnalysis.RawText))
	if len(reqWords) == 0 || len(semantic.DomainKeywords) == 0 {
		return 0.0
	}

	matches := 0
	for _, word := range reqWords {
		for _, keyword := range semantic.DomainKeywords {
			if strings.Contains(strings.ToLower(keyword), word) ||
				strings.Contains(word, strings.ToLower(keyword)) {
				matches++
				break
			}
		}
	}

	return float64(matches) / float64(len(reqWords))
}

func (cm *CodeMapper) buildReasoningPath(reqAnalysis *shared.RequirementAnalysis, fn *ast.Function) []string {
	var reasoning []string
	semantic := fn.SemanticAnalysis

	// Add domain context reasoning
	if reqAnalysis.DomainContext != "" {
		reasoning = append(reasoning, fmt.Sprintf("Domain match: %s relates to %s", 
			reqAnalysis.DomainContext, semantic.ConceptualPurpose))
	}

	// Add entity reasoning
	for _, entity := range reqAnalysis.Entities {
		for _, keyword := range semantic.DomainKeywords {
			if strings.Contains(strings.ToLower(keyword), strings.ToLower(entity.Text)) {
				reasoning = append(reasoning, fmt.Sprintf("Entity '%s' matches keyword '%s'", 
					entity.Text, keyword))
			}
		}
	}

	// Add intent reasoning
	if semantic.IntentClassification != "UTILITY" {
		reasoning = append(reasoning, fmt.Sprintf("Function classified as %s", 
			semantic.IntentClassification))
	}

	return reasoning
}

func (cm *CodeMapper) determineChangeType(reqAnalysis *shared.RequirementAnalysis, fn *ast.Function) string {
	semantic := fn.SemanticAnalysis

	switch reqAnalysis.RequirementType {
	case "feature":
		if semantic.IntentClassification == "CRUD_CREATE" || 
		   semantic.IntentClassification == "CRUD_UPDATE" {
			return "extend"
		}
		return "new_dependency"
	case "bugfix":
		return "modify"
	case "enhancement":
		return "extend"
	case "refactor":
		return "restructure"
	default:
		return "modify"
	}
}

func (cm *CodeMapper) buildContextBoundary(relevantFunctions []shared.RelevantFunction, allFunctions []*ast.Function) shared.ContextBoundary {
	var coreFunctions []string
	var dependentFunctions []string
	var sharedComponents []string
	var externalAPIs []string

	// Identify core functions (high relevance scores)
	for _, rf := range relevantFunctions {
		if rf.RelevanceScore > 0.7 {
			coreFunctions = append(coreFunctions, rf.Function.ID)
		} else if rf.RelevanceScore > 0.3 {
			dependentFunctions = append(dependentFunctions, rf.Function.ID)
		}
	}

	// Identify shared components (utility functions that multiple core functions might use)
	for _, fn := range allFunctions {
		if fn.SemanticAnalysis != nil && 
		   fn.SemanticAnalysis.IntentClassification == "UTILITY" && 
		   fn.IsExported {
			sharedComponents = append(sharedComponents, fn.ID)
		}
	}

	// Identify external APIs from integration points
	apiMap := make(map[string]bool)
	for _, rf := range relevantFunctions {
		if rf.Function.SemanticAnalysis != nil {
			for _, integration := range rf.Function.SemanticAnalysis.IntegrationPoints {
				if !apiMap[integration] {
					externalAPIs = append(externalAPIs, integration)
					apiMap[integration] = true
				}
			}
		}
	}

	return shared.ContextBoundary{
		CoreFunctions:      coreFunctions,
		DependentFunctions: dependentFunctions,
		SharedComponents:   sharedComponents,
		ExternalAPIs:       externalAPIs,
	}
}

func (cm *CodeMapper) calculateOverallConfidence(relevantFunctions []shared.RelevantFunction) float64 {
	if len(relevantFunctions) == 0 {
		return 0.0
	}

	// Weight confidence by the top functions' scores
	totalWeightedScore := 0.0
	totalWeight := 0.0

	// Use top 5 functions for confidence calculation
	limit := 5
	if len(relevantFunctions) < limit {
		limit = len(relevantFunctions)
	}

	for i := 0; i < limit; i++ {
		rf := relevantFunctions[i]
		weight := 1.0 / float64(i+1) // Decreasing weight
		totalWeightedScore += rf.RelevanceScore * weight
		totalWeight += weight
	}

	if totalWeight == 0 {
		return 0.0
	}

	baseConfidence := totalWeightedScore / totalWeight

	// Adjust confidence based on number of relevant functions found
	countFactor := math.Min(float64(len(relevantFunctions))/10.0, 1.0)
	
	return math.Min(baseConfidence * (0.5 + 0.5*countFactor), 1.0)
}