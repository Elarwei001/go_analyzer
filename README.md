# Go Code Analyzer

A system that analyzes Go projects, extracts functions and their relationships using AST tools, and stores them in a Neo4j graph database.

## Features

- Clone Go repositories from GitHub URLs
- Parse Go source code using AST analysis
- Extract function definitions, signatures, and metadata
- Identify function call relationships
- Store data in Neo4j graph database
- Support for methods, interfaces, and complex types

## Prerequisites

- Go 1.23+ (automatically upgraded by dependencies)
- Neo4j database running locally or remotely
- Git command-line tool

## Setup

1. **Start Neo4j Database**
   ```bash
   # Using Docker
   docker run -d \
     --name neo4j \
     -p 7474:7474 -p 7687:7687 \
     -e NEO4J_AUTH=neo4j/password \
     neo4j:latest
   
   # Or install Neo4j locally and start the service
   ```

2. **Build the Analyzer**
   ```bash
   cd go-analyzer
   go build -o analyzer
   ```

## Usage

```bash
# Basic usage
./analyzer -repo https://github.com/owner/repository

# Custom options
./analyzer \
  -repo https://github.com/owner/repository \
  -source ../custom-source \
  -neo4j neo4j://localhost:7687 \
  -user neo4j \
  -pass yourpassword
```

### Command Line Options

- `-repo`: GitHub repository URL to analyze (required)
- `-source`: Directory to clone repositories (default: "../source")
- `-neo4j`: Neo4j database URI (default: "neo4j://localhost:7687")
- `-user`: Neo4j username (default: "neo4j")
- `-pass`: Neo4j password (default: "password")

## Data Model

### Function Nodes
Each function is stored as a node with properties:
- `id`: Unique identifier (package::name@file)
- `name`: Function name
- `package`: Go package path
- `file`: Source file path
- `start_line`, `end_line`: Function location
- `signature`: Complete function signature
- `is_method`: Whether it's a method
- `receiver`: Method receiver type
- `parameters`: JSON array of parameters
- `returns`: JSON array of return values
- `doc_comment`: Documentation comment
- `complexity`: Cyclomatic complexity
- `is_exported`: Whether function is exported

### Relationships
- `CALLS`: Function A calls Function B
- `IMPLEMENTS`: Method implements interface
- `DEPENDS_ON`: Package dependency

## Querying the Database

Connect to Neo4j browser (http://localhost:7474) and run Cypher queries:

```cypher
# Find all exported functions
MATCH (f:Function) WHERE f.is_exported = true RETURN f

# Find function call relationships
MATCH (a:Function)-[r:CALLS]->(b:Function) RETURN a.name, b.name

# Find most complex functions
MATCH (f:Function) RETURN f.name, f.complexity ORDER BY f.complexity DESC LIMIT 10

# Find functions by package
MATCH (f:Function) WHERE f.package CONTAINS "main" RETURN f
```

## Architecture

- **Git Client**: Clones repositories using git command
- **AST Parser**: Uses Go's `go/ast`, `go/parser`, and `golang.org/x/tools/go/packages`
- **Graph Database**: Neo4j for storing function entities and relationships
- **CLI Interface**: Command-line tool for triggering analysis

## Limitations

- Requires compilable Go code
- May skip packages with compilation errors
- Function call analysis limited to static analysis
- Dynamic calls (reflection, function pointers) not fully supported