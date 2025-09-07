package analysis

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"go-analyzer/ast"
	"go-analyzer/shared"
)

type SemanticAnalyzer struct {
	config     *shared.Config
	httpClient *http.Client
}

func NewSemanticAnalyzer(config *shared.Config) *SemanticAnalyzer {
	timeout := time.Duration(config.AI.Model.Timeout) * time.Second
	if timeout == 0 {
		timeout = 30 * time.Second
	}
	
	return &SemanticAnalyzer{
		config: config,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

// AnalyzeFunction performs semantic analysis of a function
func (sa *SemanticAnalyzer) AnalyzeFunction(function *ast.Function) (*ast.SemanticAnalysis, error) {
	if !sa.config.AI.Analysis.Enabled {
		return nil, nil
	}

	prompt := sa.buildSemanticAnalysisPrompt(function)
	
	var attempts int
	maxAttempts := sa.config.AI.Analysis.RetryAttempts
	if maxAttempts == 0 {
		maxAttempts = 3
	}

	for attempts < maxAttempts {
		analysis, err := sa.callModel(prompt)
		if err == nil {
			return analysis, nil
		}
		
		attempts++
		if attempts < maxAttempts {
			time.Sleep(time.Duration(attempts) * time.Second)
		}
	}
	
	return nil, fmt.Errorf("failed to analyze function after %d attempts", maxAttempts)
}

func (sa *SemanticAnalyzer) buildSemanticAnalysisPrompt(function *ast.Function) string {
	prompt := fmt.Sprintf(`Analyze this Go function for semantic understanding to help map requirements to code:

Function: %s
Package: %s
File: %s
Signature: %s
Exported: %t
Complexity: %d
Documentation: %s

Source Code:
%s

Provide semantic analysis in this exact JSON format:
{
  "conceptual_purpose": "Clear description of what business/technical concept this function implements",
  "domain_keywords": ["keyword1", "keyword2", "keyword3"],
  "intent_classification": "CRUD_CREATE|CRUD_READ|CRUD_UPDATE|CRUD_DELETE|VALIDATION|TRANSFORMATION|INTEGRATION|BUSINESS_LOGIC|UTILITY|AUTHENTICATION|AUTHORIZATION",
  "data_flow": {
    "input_types": ["User", "Request", "Database"],
    "output_types": ["Response", "Error", "Model"],
    "transformations": ["validation", "mapping", "calculation"],
    "side_effects": ["database_write", "api_call", "file_write", "cache_update"]
  },
  "business_rules": ["rule1", "rule2"],
  "integration_points": ["PostgreSQL users table", "Redis cache", "Email service API"],
  "confidence": 0.85
}

Focus on:
1. What business problem or technical need does this solve?
2. What domain concepts does it work with?
3. How does data flow through it?
4. What external systems does it interact with?
5. What business rules or constraints does it enforce?

Be specific and use domain-relevant terminology.`,
		function.Name,
		function.Package,
		function.File,
		function.Signature,
		function.IsExported,
		function.Complexity,
		function.DocComment,
		function.SourceCode,
	)

	return prompt
}

// AnalyzeRequirement analyzes a natural language requirement using AI or fallback analysis
func (sa *SemanticAnalyzer) AnalyzeRequirement(requirement string) (*shared.RequirementAnalysis, error) {
	if !sa.config.AI.Analysis.Enabled {
		// Use fallback analysis when AI is disabled
		return sa.analyzeRequirementFallback(requirement)
	}

	prompt, err := sa.loadRequirementAnalysisPrompt(requirement)
	if err != nil {
		// Fall back to simple analysis if prompt loading fails
		return sa.analyzeRequirementFallback(requirement)
	}
	
	response, err := sa.callModelForText(prompt)
	if err != nil {
		// Fall back to simple analysis if AI call fails
		return sa.analyzeRequirementFallback(requirement)
	}

	parsed, err := sa.parseRequirementResponse(requirement, response)
	if err != nil {
		// Fall back to simple analysis if parsing fails
		return sa.analyzeRequirementFallback(requirement)
	}
	
	return parsed, nil
}

func (sa *SemanticAnalyzer) loadRequirementAnalysisPrompt(requirement string) (string, error) {
	// Try to load the prompt template from file
	promptPath := filepath.Join("prompts", "requirement_analysis.md")
	content, err := ioutil.ReadFile(promptPath)
	if err != nil {
		// Fallback to hardcoded prompt if file doesn't exist
		return sa.buildRequirementAnalysisPromptFallback(requirement), nil
	}

	// Extract the prompt template from the markdown file
	contentStr := string(content)
	start := strings.Index(contentStr, "```\nAnalyze this software requirement")
	if start == -1 {
		return sa.buildRequirementAnalysisPromptFallback(requirement), nil
	}
	start += 4 // Skip the "```\n"
	
	end := strings.Index(contentStr[start:], "\n```")
	if end == -1 {
		return sa.buildRequirementAnalysisPromptFallback(requirement), nil
	}
	
	template := contentStr[start : start+end]
	
	// Replace the placeholder with the actual requirement
	prompt := strings.ReplaceAll(template, "{requirement_text}", requirement)
	
	return prompt, nil
}

func (sa *SemanticAnalyzer) buildRequirementAnalysisPromptFallback(requirement string) string {
	return fmt.Sprintf(`Analyze this software requirement to understand what code changes might be needed:

Requirement: "%s"

Extract structured information in this exact JSON format:
{
  "intent": "What the user wants to achieve in technical terms",
  "entities": [
    {"text": "user", "type": "business_object", "confidence": 0.9},
    {"text": "login", "type": "action", "confidence": 0.8}
  ],
  "domain_context": "authentication|payments|inventory|user_management|reporting|integration|etc",
  "requirement_type": "feature|bugfix|enhancement|refactor|performance|security",
  "technical_implications": [
    "needs new database table",
    "requires API endpoint changes", 
    "affects user interface"
  ]
}

Entity types: business_object, action, constraint, attribute, system, integration
Focus on extracting actionable technical insights.`, requirement)
}

type OllamaRequest struct {
	Model    string    `json:"model"`
	Messages []Message `json:"messages"`
	Stream   bool      `json:"stream"`
	Options  Options   `json:"options"`
}

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Options struct {
	Temperature float64 `json:"temperature"`
	MaxTokens   int     `json:"max_tokens,omitempty"`
}

type OllamaResponse struct {
	Message struct {
		Content string `json:"content"`
	} `json:"message"`
}

func (sa *SemanticAnalyzer) callModel(prompt string) (*ast.SemanticAnalysis, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 
		time.Duration(sa.config.AI.Model.Timeout)*time.Second)
	defer cancel()

	response, err := sa.callOllama(ctx, prompt)
	if err != nil {
		return nil, err
	}

	return sa.parseSemanticResponse(response)
}

func (sa *SemanticAnalyzer) callModelForText(prompt string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 
		time.Duration(sa.config.AI.Model.Timeout)*time.Second)
	defer cancel()

	return sa.callOllama(ctx, prompt)
}

func (sa *SemanticAnalyzer) callOllama(ctx context.Context, prompt string) (string, error) {
	request := OllamaRequest{
		Model:  sa.config.AI.Model.ModelName,
		Stream: false,
		Messages: []Message{
			{
				Role:    "user",
				Content: prompt,
			},
		},
		Options: Options{
			Temperature: 0.1, // Low temperature for consistent analysis
			MaxTokens:   sa.config.AI.Model.MaxTokens,
		},
	}

	jsonData, err := json.Marshal(request)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	endpoint := sa.config.AI.Model.Endpoint + "/api/chat"
	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := sa.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call model: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("model API returned status %d", resp.StatusCode)
	}

	var ollamaResp OllamaResponse
	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	return ollamaResp.Message.Content, nil
}

func (sa *SemanticAnalyzer) parseSemanticResponse(content string) (*ast.SemanticAnalysis, error) {
	// Extract JSON from the response
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}") + 1
	
	if start == -1 || end == 0 {
		return nil, fmt.Errorf("no JSON found in response")
	}
	
	jsonStr := content[start:end]
	
	var analysis ast.SemanticAnalysis
	if err := json.Unmarshal([]byte(jsonStr), &analysis); err != nil {
		return nil, fmt.Errorf("failed to parse semantic JSON: %w", err)
	}
	
	analysis.AnalyzedAt = time.Now()
	
	// Set defaults
	if analysis.Confidence == 0 {
		analysis.Confidence = 0.5
	}
	if analysis.IntentClassification == "" {
		analysis.IntentClassification = "UTILITY"
	}
	
	return &analysis, nil
}

func (sa *SemanticAnalyzer) parseRequirementResponse(originalText, content string) (*shared.RequirementAnalysis, error) {
	// Extract JSON from the response
	start := strings.Index(content, "{")
	end := strings.LastIndex(content, "}") + 1
	
	if start == -1 || end == 0 {
		return nil, fmt.Errorf("no JSON found in response")
	}
	
	jsonStr := content[start:end]
	
	var reqData struct {
		Intent                string         `json:"intent"`
		Entities              []shared.Entity `json:"entities"`
		DomainContext         string         `json:"domain_context"`
		RequirementType       string         `json:"requirement_type"`
		TechnicalImplications []string       `json:"technical_implications"`
	}
	
	if err := json.Unmarshal([]byte(jsonStr), &reqData); err != nil {
		return nil, fmt.Errorf("failed to parse requirement JSON: %w", err)
	}
	
	analysis := &shared.RequirementAnalysis{
		ID:              generateRequirementID(originalText),
		RawText:         originalText,
		Intent:          reqData.Intent,
		Entities:        reqData.Entities,
		DomainContext:   reqData.DomainContext,
		RequirementType: reqData.RequirementType,
		AnalyzedAt:      time.Now(),
	}
	
	return analysis, nil
}

func generateRequirementID(text string) string {
	// Simple hash-like ID generation
	hash := 0
	for _, char := range text {
		hash = hash*31 + int(char)
	}
	if hash < 0 {
		hash = -hash
	}
	return fmt.Sprintf("req_%d_%d", hash, time.Now().Unix())
}

// AnalyzeFunctionBatch processes multiple functions for semantic analysis
func (sa *SemanticAnalyzer) AnalyzeFunctionBatch(functions []*ast.Function) error {
	if !sa.config.AI.Analysis.Enabled {
		return nil
	}

	batchSize := sa.config.AI.Analysis.BatchSize
	if batchSize == 0 {
		batchSize = 10
	}

	for i := 0; i < len(functions); i += batchSize {
		end := i + batchSize
		if end > len(functions) {
			end = len(functions)
		}

		batch := functions[i:end]
		for _, fn := range batch {
			if fn.SourceCode == "" {
				fmt.Printf("Warning: No source code for function %s, skipping semantic analysis\n", fn.ID)
				continue
			}

			analysis, err := sa.AnalyzeFunction(fn)
			if err != nil {
				fmt.Printf("Warning: Failed to analyze function %s: %v\n", fn.ID, err)
				continue
			}

			fn.SemanticAnalysis = analysis
			fmt.Printf("✅ Semantic analysis completed for %s\n", fn.ID)
		}

		// Small delay between batches
		if end < len(functions) {
			time.Sleep(100 * time.Millisecond)
		}
	}

	return nil
}

// analyzeRequirementFallback provides simple keyword-based requirement analysis when AI is not available
func (sa *SemanticAnalyzer) analyzeRequirementFallback(requirement string) (*shared.RequirementAnalysis, error) {
	lower := strings.ToLower(requirement)
	
	// Simple domain context detection
	var domainContext string
	if strings.Contains(lower, "auth") || strings.Contains(lower, "login") || strings.Contains(lower, "password") || strings.Contains(lower, "jwt") || strings.Contains(lower, "token") {
		domainContext = "authentication"
	} else if strings.Contains(lower, "user") || strings.Contains(lower, "profile") || strings.Contains(lower, "account") {
		domainContext = "user_management"
	} else if strings.Contains(lower, "api") || strings.Contains(lower, "endpoint") || strings.Contains(lower, "rest") || strings.Contains(lower, "http") {
		domainContext = "api"
	} else if strings.Contains(lower, "database") || strings.Contains(lower, "store") || strings.Contains(lower, "persist") || strings.Contains(lower, "save") {
		domainContext = "database"
	} else if strings.Contains(lower, "security") || strings.Contains(lower, "secure") || strings.Contains(lower, "encrypt") {
		domainContext = "security"
	} else {
		domainContext = "general"
	}
	
	// Simple requirement type detection
	var requirementType string
	if strings.Contains(lower, "add") || strings.Contains(lower, "create") || strings.Contains(lower, "implement") || strings.Contains(lower, "build") {
		requirementType = "feature"
	} else if strings.Contains(lower, "fix") || strings.Contains(lower, "bug") || strings.Contains(lower, "error") || strings.Contains(lower, "issue") {
		requirementType = "bugfix"
	} else if strings.Contains(lower, "improve") || strings.Contains(lower, "enhance") || strings.Contains(lower, "update") || strings.Contains(lower, "upgrade") {
		requirementType = "enhancement"
	} else if strings.Contains(lower, "performance") || strings.Contains(lower, "optimize") || strings.Contains(lower, "faster") || strings.Contains(lower, "speed") {
		requirementType = "performance"
	} else if strings.Contains(lower, "refactor") || strings.Contains(lower, "restructure") || strings.Contains(lower, "reorganize") {
		requirementType = "refactor"
	} else {
		requirementType = "feature"
	}
	
	// Simple entity extraction
	var entities []shared.Entity
	
	// Extract business objects
	businessObjects := []string{"user", "account", "profile", "token", "password", "session", "api", "endpoint", "database", "table", "data"}
	for _, obj := range businessObjects {
		if strings.Contains(lower, obj) {
			entities = append(entities, shared.Entity{
				Text:       obj,
				Type:       "business_object",
				Confidence: 0.8,
			})
		}
	}
	
	// Extract actions
	actions := []string{"create", "add", "implement", "build", "update", "delete", "login", "logout", "authenticate", "validate", "save", "load"}
	for _, action := range actions {
		if strings.Contains(lower, action) {
			entities = append(entities, shared.Entity{
				Text:       action,
				Type:       "action", 
				Confidence: 0.8,
			})
		}
	}
	
	// Create simple intent
	intent := fmt.Sprintf("Implement %s functionality", domainContext)
	if requirementType == "bugfix" {
		intent = fmt.Sprintf("Fix %s issues", domainContext)
	} else if requirementType == "enhancement" {
		intent = fmt.Sprintf("Enhance %s capabilities", domainContext)
	}
	
	analysis := &shared.RequirementAnalysis{
		ID:              generateRequirementID(requirement),
		RawText:         requirement,
		Intent:          intent,
		Entities:        entities,
		DomainContext:   domainContext,
		RequirementType: requirementType,
		AnalyzedAt:      time.Now(),
	}
	
	return analysis, nil
}