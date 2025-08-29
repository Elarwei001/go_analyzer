package main

import (
	"flag"
	"fmt"
	"log"
	"os"
)

func main() {
	var (
		repoURL    = flag.String("repo", "", "GitHub repository URL to analyze")
		sourceDir  = flag.String("source", "../source", "Directory to clone repositories")
		neo4jURI   = flag.String("neo4j", "neo4j://localhost:7687", "Neo4j database URI")
		neo4jUser  = flag.String("user", "neo4j", "Neo4j username")
		neo4jPass  = flag.String("pass", "password", "Neo4j password")
	)
	flag.Parse()

	if *repoURL == "" {
		fmt.Println("Usage: go-analyzer -repo <github-url>")
		flag.PrintDefaults()
		os.Exit(1)
	}

	analyzer := NewAnalyzer(&Config{
		SourceDir: *sourceDir,
		Neo4jURI:  *neo4jURI,
		Neo4jUser: *neo4jUser,
		Neo4jPass: *neo4jPass,
	})

	if err := analyzer.AnalyzeRepository(*repoURL); err != nil {
		log.Fatalf("Analysis failed: %v", err)
	}

	fmt.Println("Analysis completed successfully!")
}