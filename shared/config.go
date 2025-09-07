package shared

import (
	"io/ioutil"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Database struct {
		Neo4j struct {
			URI      string `yaml:"uri"`
			Username string `yaml:"username"`
			Password string `yaml:"password"`
			Database string `yaml:"database"`
		} `yaml:"neo4j"`
	} `yaml:"database"`
	
	Analyzer struct {
		SourceDir string `yaml:"source_dir"`
	} `yaml:"analyzer"`
	
	Web struct {
		Port string `yaml:"port"`
		Host string `yaml:"host"`
	} `yaml:"web"`
	
	Parsing struct {
		MaxConcurrency int    `yaml:"max_concurrency"`
		Timeout        string `yaml:"timeout"`
	} `yaml:"parsing"`
	
	AI struct {
		Analysis struct {
			Enabled       bool   `yaml:"enabled"`
			RetryAttempts int    `yaml:"retry_attempts"`
			BatchSize     int    `yaml:"batch_size"`
		} `yaml:"analysis"`
		
		Model struct {
			Provider   string `yaml:"provider"`
			Name       string `yaml:"name"`
			ModelName  string `yaml:"model_name"`
			Timeout    int    `yaml:"timeout"`
			MaxTokens  int    `yaml:"max_tokens"`
			Endpoint   string `yaml:"endpoint"`
		} `yaml:"model"`
		
		API struct {
			BaseURL string `yaml:"base_url"`
			Key     string `yaml:"key"`
		} `yaml:"api"`
	} `yaml:"ai"`
}

// LoadConfig loads configuration from a YAML file
func LoadConfig(filename string) (*Config, error) {
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	var config Config
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

// DefaultConfig returns a default configuration
func DefaultConfig() *Config {
	config := &Config{}
	config.Analyzer.SourceDir = "../source"
	config.Database.Neo4j.URI = "neo4j://localhost:7687"
	config.Database.Neo4j.Username = "neo4j"
	config.Database.Neo4j.Password = "password"
	config.Web.Port = "8080"
	config.Web.Host = "localhost"
	config.Parsing.MaxConcurrency = 4
	config.Parsing.Timeout = "30s"
	config.AI.Analysis.Enabled = true
	config.AI.Analysis.RetryAttempts = 3
	config.AI.Analysis.BatchSize = 10
	config.AI.Model.Provider = "openai"
	config.AI.Model.Name = "gpt-3.5-turbo"
	config.AI.Model.ModelName = "gpt-3.5-turbo"
	config.AI.Model.Timeout = 30
	config.AI.Model.MaxTokens = 1000
	config.AI.Model.Endpoint = "https://api.openai.com/v1/chat/completions"
	return config
}

