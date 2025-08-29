package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"time"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type WebServer struct {
	analyzer *Analyzer
	port     string
}

type AnalysisRequest struct {
	RepoURL string `json:"repo_url"`
}

type AnalysisResponse struct {
	Success   bool     `json:"success"`
	Message   string   `json:"message"`
	JobID     string   `json:"job_id,omitempty"`
	Functions int      `json:"functions,omitempty"`
	Relations int      `json:"relations,omitempty"`
	Errors    []string `json:"errors,omitempty"`
}

type GraphData struct {
	Nodes []Node `json:"nodes"`
	Links []Link `json:"links"`
}

type Node struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Package    string `json:"package"`
	File       string `json:"file"`
	IsExported bool   `json:"is_exported"`
	IsMethod   bool   `json:"is_method"`
	Complexity int    `json:"complexity"`
	Group      int    `json:"group"`
}

type Link struct {
	Source string `json:"source"`
	Target string `json:"target"`
	Type   string `json:"type"`
	Value  int    `json:"value"`
}

type QueryRequest struct {
	Query string `json:"query"`
}

type QueryResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

func NewWebServer(analyzer *Analyzer, port string) *WebServer {
	return &WebServer{
		analyzer: analyzer,
		port:     port,
	}
}

func (ws *WebServer) Start() error {
	http.HandleFunc("/", ws.serveIndex)
	http.HandleFunc("/api/analyze", ws.handleAnalyze)
	http.HandleFunc("/api/progress", ws.handleProgress)
	http.HandleFunc("/api/graph", ws.handleGraph)
	http.HandleFunc("/api/query", ws.handleQuery)
	http.HandleFunc("/api/packages", ws.handlePackages)
	http.HandleFunc("/static/", ws.serveStatic)

	log.Printf("Web server starting on http://localhost:%s", ws.port)
	return http.ListenAndServe(":"+ws.port, nil)
}

func (ws *WebServer) serveIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "web/index.html")
}

func (ws *WebServer) serveStatic(w http.ResponseWriter, r *http.Request) {
	filepath := "web" + r.URL.Path[len("/static"):]
	http.ServeFile(w, r, filepath)
}

func (ws *WebServer) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req AnalysisRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ws.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.RepoURL == "" {
		ws.sendError(w, "Repository URL is required", http.StatusBadRequest)
		return
	}

	jobID := fmt.Sprintf("job_%d", time.Now().Unix())
	
	go func() {
		log.Printf("Starting analysis for repository: %s", req.RepoURL)
		err := ws.analyzer.AnalyzeRepository(req.RepoURL)
		if err != nil {
			log.Printf("Analysis failed for %s: %v", req.RepoURL, err)
		} else {
			log.Printf("Analysis completed successfully for %s", req.RepoURL)
		}
	}()

	response := AnalysisResponse{
		Success: true,
		Message: "Analysis started",
		JobID:   jobID,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (ws *WebServer) handleGraph(w http.ResponseWriter, r *http.Request) {
	packageName := r.URL.Query().Get("package")
	limit := r.URL.Query().Get("limit")
	if limit == "" {
		limit = "100"
	}

	query := `
	MATCH (f:Function)
	OPTIONAL MATCH (f)-[r:CALLS]->(target:Function)
	`
	
	if packageName != "" {
		query += fmt.Sprintf(" WHERE f.package = '%s'", packageName)
	}
	
	query += fmt.Sprintf(" RETURN f, r, target LIMIT %s", limit)

	functions, relationships, err := ws.executeGraphQuery(query)
	if err != nil {
		ws.sendError(w, fmt.Sprintf("Query failed: %v", err), http.StatusInternalServerError)
		return
	}

	graphData := ws.convertToGraphData(functions, relationships)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(graphData)
}

func (ws *WebServer) handleProgress(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	progress := ws.analyzer.GetProgress()
	json.NewEncoder(w).Encode(progress)
}

func (ws *WebServer) handleQuery(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req QueryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		ws.sendError(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	result, err := ws.executeCypherQuery(req.Query)
	if err != nil {
		response := QueryResponse{
			Success: false,
			Error:   err.Error(),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
		return
	}

	response := QueryResponse{
		Success: true,
		Data:    result,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (ws *WebServer) handlePackages(w http.ResponseWriter, r *http.Request) {
	packages, err := ws.getPackages()
	if err != nil {
		ws.sendError(w, fmt.Sprintf("Failed to get packages: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(packages)
}

func (ws *WebServer) executeGraphQuery(query string) ([]*Function, []*Relationship, error) {
	if err := ws.analyzer.graphDB.Connect(); err != nil {
		return nil, nil, fmt.Errorf("database connection failed: %w", err)
	}
	defer ws.analyzer.graphDB.Close()

	ctx := context.Background()
	session := ws.analyzer.graphDB.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		queryResult, err := tx.Run(ctx, query, nil)
		if err != nil {
			return nil, err
		}

		functions := make([]*Function, 0)
		relationships := make([]*Relationship, 0)

		for queryResult.Next(ctx) {
			record := queryResult.Record()
			
			// Extract function node
			if fValue, found := record.Get("f"); found && fValue != nil {
				if node, ok := fValue.(neo4j.Node); ok {
					function := ws.analyzer.graphDB.nodeToFunction(node)
					functions = append(functions, function)
				}
			}

			// Extract relationship
			if rValue, found := record.Get("r"); found && rValue != nil {
				if rel, ok := rValue.(neo4j.Relationship); ok {
					relationship := &Relationship{
						ID:     fmt.Sprintf("rel_%d", rel.ElementId),
						Type:   RelationshipCalls,
						Source: rel.StartElementId,
						Target: rel.EndElementId,
					}
					relationships = append(relationships, relationship)
				}
			}
		}

		return map[string]interface{}{
			"functions":     functions,
			"relationships": relationships,
		}, nil
	})

	if err != nil {
		return nil, nil, err
	}

	data := result.(map[string]interface{})
	functions := data["functions"].([]*Function)
	relationships := data["relationships"].([]*Relationship)

	return functions, relationships, nil
}

func (ws *WebServer) executeCypherQuery(query string) (interface{}, error) {
	if err := ws.analyzer.graphDB.Connect(); err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}
	defer ws.analyzer.graphDB.Close()

	ctx := context.Background()
	session := ws.analyzer.graphDB.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		queryResult, err := tx.Run(ctx, query, nil)
		if err != nil {
			return nil, err
		}

		records := make([]map[string]interface{}, 0)
		for queryResult.Next(ctx) {
			record := queryResult.Record()
			recordMap := make(map[string]interface{})
			
			for _, key := range record.Keys {
				if value, found := record.Get(key); found {
					recordMap[key] = value
				}
			}
			records = append(records, recordMap)
		}

		return records, nil
	})

	return result, err
}

func (ws *WebServer) getPackages() ([]string, error) {
	if err := ws.analyzer.graphDB.Connect(); err != nil {
		return nil, fmt.Errorf("database connection failed: %w", err)
	}
	defer ws.analyzer.graphDB.Close()

	ctx := context.Background()
	session := ws.analyzer.graphDB.driver.NewSession(ctx, neo4j.SessionConfig{})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := "MATCH (f:Function) RETURN DISTINCT f.package AS package ORDER BY f.package"
		queryResult, err := tx.Run(ctx, query, nil)
		if err != nil {
			return nil, err
		}

		packages := make([]string, 0)
		for queryResult.Next(ctx) {
			record := queryResult.Record()
			if pkg, found := record.Get("package"); found {
				if pkgStr, ok := pkg.(string); ok && pkgStr != "" {
					packages = append(packages, pkgStr)
				}
			}
		}

		return packages, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]string), nil
}

func (ws *WebServer) convertToGraphData(functions []*Function, relationships []*Relationship) *GraphData {
	nodeMap := make(map[string]*Node)
	nodes := make([]Node, 0)
	links := make([]Link, 0)

	// Convert functions to nodes
	for i, fn := range functions {
		group := ws.getPackageGroup(fn.Package)
		node := Node{
			ID:         fn.ID,
			Name:       fn.Name,
			Package:    fn.Package,
			File:       filepath.Base(fn.File),
			IsExported: fn.IsExported,
			IsMethod:   fn.IsMethod,
			Complexity: fn.Complexity,
			Group:      group,
		}
		nodes = append(nodes, node)
		nodeMap[fn.ID] = &nodes[i]
	}

	// Convert relationships to links
	for _, rel := range relationships {
		if _, exists := nodeMap[rel.Source]; !exists {
			continue
		}
		if _, exists := nodeMap[rel.Target]; !exists {
			continue
		}

		link := Link{
			Source: rel.Source,
			Target: rel.Target,
			Type:   string(rel.Type),
			Value:  1,
		}
		links = append(links, link)
	}

	return &GraphData{
		Nodes: nodes,
		Links: links,
	}
}

func (ws *WebServer) getPackageGroup(packageName string) int {
	hash := 0
	for _, c := range packageName {
		hash = (hash * 31 + int(c)) % 10
	}
	return hash
}

func (ws *WebServer) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}