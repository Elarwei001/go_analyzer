package ast

import (
	"go/token"
	"time"
)

type Function struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Package          string            `json:"package"`
	File             string            `json:"file"`
	StartLine        int               `json:"start_line"`
	EndLine          int               `json:"end_line"`
	Signature        string            `json:"signature"`
	IsMethod         bool              `json:"is_method"`
	Receiver         string            `json:"receiver,omitempty"`
	Parameters       []Parameter       `json:"parameters"`
	Returns          []ReturnValue     `json:"returns"`
	DocComment       string            `json:"doc_comment,omitempty"`
	Complexity       int               `json:"complexity"`
	IsExported       bool              `json:"is_exported"`
	SemanticAnalysis *SemanticAnalysis `json:"semantic_analysis,omitempty"`
	SourceCode       string            `json:"source_code,omitempty"`
}

type SemanticAnalysis struct {
	ConceptualPurpose    string       `json:"conceptual_purpose"`
	DomainKeywords       []string     `json:"domain_keywords"`
	IntentClassification string       `json:"intent_classification"`
	DataFlow             DataFlowInfo `json:"data_flow"`
	BusinessRules        []string     `json:"business_rules"`
	IntegrationPoints    []string     `json:"integration_points"`
	SemanticEmbedding    []float32    `json:"semantic_embedding,omitempty"`
	AnalyzedAt           time.Time    `json:"analyzed_at"`
	Confidence           float64      `json:"confidence"`
}

type DataFlowInfo struct {
	InputTypes      []string `json:"input_types"`
	OutputTypes     []string `json:"output_types"`
	Transformations []string `json:"transformations"`
	SideEffects     []string `json:"side_effects"`
}

type Parameter struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type ReturnValue struct {
	Name string `json:"name,omitempty"`
	Type string `json:"type"`
}

type Relationship struct {
	ID         string           `json:"id"`
	Type       RelationshipType `json:"type"`
	Source     string           `json:"source"`
	Target     string           `json:"target"`
	SourceFunc *Function        `json:"source_func,omitempty"`
	TargetFunc *Function        `json:"target_func,omitempty"`
	CallSite   *CallSite        `json:"call_site,omitempty"`
}

type RelationshipType string

const (
	RelationshipCalls        RelationshipType = "CALLS"
	RelationshipImplements   RelationshipType = "IMPLEMENTS"
	RelationshipDependsOn    RelationshipType = "DEPENDS_ON"
	RelationshipOverrides    RelationshipType = "OVERRIDES"
	RelationshipInheritsFrom RelationshipType = "INHERITS_FROM"
)

type CallSite struct {
	File    string `json:"file"`
	Line    int    `json:"line"`
	Column  int    `json:"column"`
	Context string `json:"context"`
}

func NewFunction(name, pkg, file string, pos token.Pos, fset *token.FileSet) *Function {
	// Handle nil fset gracefully
	var startLine int
	if fset != nil {
		position := fset.Position(pos)
		startLine = position.Line
	} else {
		startLine = 1 // Default to line 1 if fset is nil
	}

	return &Function{
		ID:         GenerateFunctionID(pkg, name, file),
		Name:       name,
		Package:    pkg,
		File:       file,
		StartLine:  startLine,
		IsExported: IsExported(name),
		Parameters: make([]Parameter, 0),
		Returns:    make([]ReturnValue, 0),
	}
}

func NewRelationship(relType RelationshipType, sourceID, targetID string) *Relationship {
	return &Relationship{
		ID:     GenerateRelationshipID(sourceID, targetID, relType),
		Type:   relType,
		Source: sourceID,
		Target: targetID,
	}
}

func GenerateFunctionID(pkg, name, file string) string {
	return pkg + "::" + name + "@" + file
}

func GenerateRelationshipID(source, target string, relType RelationshipType) string {
	return source + "->" + string(relType) + "->" + target
}

func IsExported(name string) bool {
	if len(name) == 0 {
		return false
	}
	return name[0] >= 'A' && name[0] <= 'Z'
}