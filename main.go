package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	var (
		mode       = flag.String("mode", "cli", "Mode to run: cli or web")
		repoURL    = flag.String("repo", "", "GitHub repository URL to analyze (CLI mode)")
		configPath = flag.String("config", "config.yaml", "Path to configuration file")
		webPort    = flag.String("port", "", "Web server port (overrides config)")
	)
	flag.Parse()

	// Load configuration from YAML file
	config, err := LoadConfig(*configPath)
	if err != nil {
		log.Printf("Warning: Could not load config file %s: %v", *configPath, err)
		log.Println("Using default configuration...")
		config = &Config{}
		config.Analyzer.SourceDir = "../source"
		config.Database.Neo4j.URI = "neo4j://localhost:7687"
		config.Database.Neo4j.Username = "neo4j"
		config.Database.Neo4j.Password = "password"
		config.Web.Port = "8080"
	}
	
	// Override web port if provided via command line
	if *webPort != "" {
		config.Web.Port = *webPort
	}

	analyzer := NewAnalyzer(config)

	switch *mode {
	case "web":
		fmt.Printf("Starting Go Analyzer Web Interface on port %s\n", config.Web.Port)
		fmt.Printf("Neo4j connection: %s\n", config.Database.Neo4j.URI)
		fmt.Printf("Open http://localhost:%s in your browser\n", config.Web.Port)
		
		// Test Neo4j connection
		if err := analyzer.graphDB.Connect(); err != nil {
			log.Fatalf("Failed to connect to Neo4j: %v", err)
		}
		// Close test connection - each analysis will create its own connection
		analyzer.graphDB.Close()
		
		server := NewWebServer(analyzer, config.Web.Port)
		if err := server.Start(); err != nil {
			log.Fatalf("Web server failed: %v", err)
		}

	case "cli":
		if *repoURL == "" {
			fmt.Println("CLI Usage: go run . -mode cli -repo <github-url>")
			fmt.Println("Web Usage: go run . -mode web")
			flag.PrintDefaults()
			os.Exit(1)
		}

		fmt.Printf("Analyzing repository: %s\n", *repoURL)
		if err := analyzer.AnalyzeRepository(*repoURL); err != nil {
			log.Fatalf("Analysis failed: %v", err)
		}
		fmt.Println("Analysis completed successfully!")

	default:
		fmt.Printf("Invalid mode: %s. Use 'cli' or 'web'\n", *mode)
		os.Exit(1)
	}
}