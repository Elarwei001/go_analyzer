package api_service

import (
	"fmt"
	"log"
	"net/http"

	"go-analyzer/domain/analysis"
	"go-analyzer/domain/demo"
	"go-analyzer/domain/requirements"
)

type WebServer struct {
	analyzer      *analysis.Analyzer
	reqProcessor  *requirements.RequirementProcessor
	demoGenerator *demo.DemoGenerator
	port          string
}

func NewWebServer(analyzer *analysis.Analyzer, reqProcessor *requirements.RequirementProcessor, demoGenerator *demo.DemoGenerator, port string) *WebServer {
	return &WebServer{
		analyzer:      analyzer,
		reqProcessor:  reqProcessor,
		demoGenerator: demoGenerator,
		port:          port,
	}
}

func (ws *WebServer) Start() error {
	// Serve static files
	http.Handle("/", http.FileServer(http.Dir("web/")))
	
	// API endpoints - simplified stubs for now
	http.HandleFunc("/api/analyze", ws.handleAnalyze)
	http.HandleFunc("/api/progress", ws.handleProgress)
	
	fmt.Printf("Web server starting on port %s\n", ws.port)
	fmt.Printf("Access the web interface at: http://localhost:%s\n", ws.port)
	
	return http.ListenAndServe(":"+ws.port, nil)
}

func (ws *WebServer) handleAnalyze(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(`{"success": true, "message": "API endpoints are being migrated to new DDD architecture"}`))
}

func (ws *WebServer) handleProgress(w http.ResponseWriter, r *http.Request) {
	progress := ws.analyzer.GetProgress()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	
	response := fmt.Sprintf(`{
		"stage": "%s",
		"current_step": %d,
		"total_steps": %d,
		"functions_found": %d,
		"relations_found": %d,
		"is_complete": %t,
		"message": "%s"
	}`, 
		progress.Stage,
		progress.CurrentStep,
		progress.TotalSteps,
		progress.FunctionsFound,
		progress.RelationsFound,
		progress.IsComplete,
		progress.Message)
	
	w.Write([]byte(response))
}

func (ws *WebServer) sendError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	response := fmt.Sprintf(`{"success": false, "error": "%s"}`, message)
	w.Write([]byte(response))
	log.Printf("API Error: %s", message)
}