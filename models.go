package main

import "go/token"

type Function struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Package     string            `json:"package"`
	File        string            `json:"file"`
	StartLine   int               `json:"start_line"`
	EndLine     int               `json:"end_line"`
	Signature   string            `json:"signature"`
	IsMethod    bool              `json:"is_method"`
	Receiver    string            `json:"receiver,omitempty"`
	Parameters  []Parameter       `json:"parameters"`
	Returns     []ReturnValue     `json:"returns"`
	DocComment  string            `json:"doc_comment,omitempty"`
	Complexity  int               `json:"complexity"`
	IsExported  bool              `json:"is_exported"`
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
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
	Context  string `json:"context"`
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
		ID:         generateFunctionID(pkg, name, file),
		Name:       name,
		Package:    pkg,
		File:       file,
		StartLine:  startLine,
		IsExported: isExported(name),
		Parameters: make([]Parameter, 0),
		Returns:    make([]ReturnValue, 0),
	}
}

func NewRelationship(relType RelationshipType, sourceID, targetID string) *Relationship {
	return &Relationship{
		ID:     generateRelationshipID(sourceID, targetID, relType),
		Type:   relType,
		Source: sourceID,
		Target: targetID,
	}
}

func generateFunctionID(pkg, name, file string) string {
	return pkg + "::" + name + "@" + file
}

func generateRelationshipID(source, target string, relType RelationshipType) string {
	return source + "->" + string(relType) + "->" + target
}

func isExported(name string) bool {
	if len(name) == 0 {
		return false
	}
	return name[0] >= 'A' && name[0] <= 'Z'
}