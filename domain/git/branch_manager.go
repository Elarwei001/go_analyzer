package git

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"go-analyzer/shared"
)

// BranchManager handles automatic git branch creation and scaffolding
type BranchManager struct {
	config         *shared.Config
	baseRepository string
	workingDir     string
}

func NewBranchManager(config *shared.Config, workingDir string) *BranchManager {
	return &BranchManager{
		config:     config,
		workingDir: workingDir,
	}
}

// CreateFeatureBranch creates a new git branch for a feature implementation
func (bm *BranchManager) CreateFeatureBranch(requirement string) (*shared.FeatureBranch, error) {
	// Generate branch name from requirement
	branchName := bm.generateBranchName(requirement)
	
	// Check if we're in a git repository
	if !bm.isGitRepository() {
		return nil, fmt.Errorf("not in a git repository")
	}
	
	// Create and checkout the new branch
	if err := bm.createBranch(branchName); err != nil {
		return nil, fmt.Errorf("failed to create branch: %w", err)
	}
	
	// Create feature branch structure
	featureBranch := &shared.FeatureBranch{
		Name:        branchName,
		Requirement: requirement,
		CreatedAt:   time.Now(),
		BaseBranch:  bm.getCurrentBranch(),
	}
	
	return featureBranch, nil
}

// generateBranchName creates a valid git branch name from a requirement
func (bm *BranchManager) generateBranchName(requirement string) string {
	// Convert to lowercase and replace spaces/special chars with hyphens
	name := strings.ToLower(requirement)
	name = strings.ReplaceAll(name, " ", "-")
	name = strings.ReplaceAll(name, "_", "-")
	
	// Remove special characters that aren't allowed in branch names
	var result strings.Builder
	for _, char := range name {
		if (char >= 'a' && char <= 'z') || (char >= '0' && char <= '9') || char == '-' {
			result.WriteRune(char)
		}
	}
	
	branchName := result.String()
	
	// Trim hyphens and limit length
	branchName = strings.Trim(branchName, "-")
	if len(branchName) > 50 {
		branchName = branchName[:50]
		branchName = strings.Trim(branchName, "-")
	}
	
	// Add feature prefix and timestamp for uniqueness
	timestamp := time.Now().Format("20060102")
	return fmt.Sprintf("feature/%s-%s", branchName, timestamp)
}

// isGitRepository checks if the current directory is in a git repository
func (bm *BranchManager) isGitRepository() bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	cmd.Dir = bm.workingDir
	err := cmd.Run()
	return err == nil
}

// getCurrentBranch gets the current git branch name
func (bm *BranchManager) getCurrentBranch() string {
	cmd := exec.Command("git", "branch", "--show-current")
	cmd.Dir = bm.workingDir
	output, err := cmd.Output()
	if err != nil {
		return "main"
	}
	return strings.TrimSpace(string(output))
}

// createBranch creates and checks out a new git branch
func (bm *BranchManager) createBranch(branchName string) error {
	// Create branch
	cmd := exec.Command("git", "checkout", "-b", branchName)
	cmd.Dir = bm.workingDir
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git checkout failed: %s", string(output))
	}
	
	return nil
}

// ScaffoldImplementation creates basic file structure for implementing a requirement
func (bm *BranchManager) ScaffoldImplementation(branch *shared.FeatureBranch, codeMapping *shared.CodeMapping) error {
	// Create feature directory structure
	featureDir := filepath.Join(bm.workingDir, "implementation", branch.Name)
	if err := os.MkdirAll(featureDir, 0755); err != nil {
		return fmt.Errorf("failed to create feature directory: %w", err)
	}
	
	// Create implementation plan file
	planFile := filepath.Join(featureDir, "implementation-plan.md")
	if err := bm.createImplementationPlan(planFile, branch, codeMapping); err != nil {
		return fmt.Errorf("failed to create implementation plan: %w", err)
	}
	
	// Create affected files listing
	filesFile := filepath.Join(featureDir, "affected-files.md") 
	if err := bm.createAffectedFilesList(filesFile, codeMapping); err != nil {
		return fmt.Errorf("failed to create affected files list: %w", err)
	}
	
	// Create TODO checklist
	todoFile := filepath.Join(featureDir, "TODO.md")
	if err := bm.createTodoChecklist(todoFile, branch, codeMapping); err != nil {
		return fmt.Errorf("failed to create TODO checklist: %w", err)
	}
	
	return nil
}

// createImplementationPlan generates a markdown implementation plan
func (bm *BranchManager) createImplementationPlan(filePath string, branch *shared.FeatureBranch, codeMapping *shared.CodeMapping) error {
	content := fmt.Sprintf(`# Implementation Plan: %s

**Branch**: %s
**Created**: %s
**Requirement**: %s

## Overview

This document outlines the implementation plan for the feature requirement.

## Analysis Results

- **Confidence Score**: %.2f
- **Relevant Functions Found**: %d
- **Domain Context**: %s

## Implementation Steps

1. **Analysis Phase** ✅
   - Requirement analyzed and mapped to code
   - Relevant functions identified

2. **Development Phase** ⏳
   - Implement core functionality
   - Modify relevant functions
   - Add new components as needed

3. **Testing Phase** ⏳
   - Write unit tests
   - Integration testing
   - Manual verification

4. **Documentation Phase** ⏳
   - Update code documentation
   - Update user documentation
   - Review implementation

## Notes

- This plan was generated automatically by Go Code Analyzer
- Review and modify as needed based on actual implementation requirements
- Check affected-files.md for detailed file impact analysis

`, 
		branch.Requirement,
		branch.Name, 
		branch.CreatedAt.Format("2006-01-02 15:04:05"),
		branch.Requirement,
		codeMapping.ConfidenceScore,
		len(codeMapping.RelevantFunctions),
		extractDomainContext(codeMapping))

	return os.WriteFile(filePath, []byte(content), 0644)
}

// createAffectedFilesList creates a list of files that might be affected
func (bm *BranchManager) createAffectedFilesList(filePath string, codeMapping *shared.CodeMapping) error {
	content := `# Affected Files Analysis

This document lists the files that may need to be modified for this implementation.

## Files to Review/Modify

`

	if len(codeMapping.RelevantFunctions) > 0 {
		content += "### Functions to Consider\n\n"
		for i, rf := range codeMapping.RelevantFunctions {
			if i >= 10 { // Limit to top 10
				content += fmt.Sprintf("... and %d more functions\n", len(codeMapping.RelevantFunctions)-10)
				break
			}
			content += fmt.Sprintf("- **%s** (Score: %.2f)\n", rf.Function.Name, rf.RelevanceScore)
			content += fmt.Sprintf("  - File: `%s`\n", rf.Function.File)
			content += fmt.Sprintf("  - Package: `%s`\n", rf.Function.Package)
			content += fmt.Sprintf("  - Change Type: %s\n", rf.ChangeType)
			content += "\n"
		}
	}

	if len(codeMapping.ContextBoundary.ExternalAPIs) > 0 {
		content += "### External APIs/Dependencies\n\n"
		for _, api := range codeMapping.ContextBoundary.ExternalAPIs {
			content += fmt.Sprintf("- %s\n", api)
		}
		content += "\n"
	}

	content += `
## Implementation Guidelines

1. **Review Existing Code**: Understand current implementation before making changes
2. **Follow Patterns**: Maintain consistency with existing codebase patterns  
3. **Test Coverage**: Ensure adequate test coverage for new/modified code
4. **Documentation**: Update relevant documentation and comments

---
*Generated by Go Code Analyzer*
`

	return os.WriteFile(filePath, []byte(content), 0644)
}

// createTodoChecklist creates a TODO checklist for implementation
func (bm *BranchManager) createTodoChecklist(filePath string, branch *shared.FeatureBranch, codeMapping *shared.CodeMapping) error {
	content := fmt.Sprintf(`# TODO Checklist: %s

## Pre-Implementation
- [ ] Review implementation plan
- [ ] Understand affected files and functions
- [ ] Set up development environment
- [ ] Review existing code patterns

## Core Implementation  
- [ ] Implement main feature logic
`, branch.Requirement)

	if len(codeMapping.RelevantFunctions) > 0 {
		content += "- [ ] Modify relevant functions:\n"
		for i, rf := range codeMapping.RelevantFunctions {
			if i >= 5 { // Limit to top 5
				break
			}
			content += fmt.Sprintf("  - [ ] %s (%s)\n", rf.Function.Name, rf.ChangeType)
		}
	}

	content += `
## Testing
- [ ] Write unit tests for new functionality
- [ ] Update existing tests if needed
- [ ] Run full test suite
- [ ] Manual testing and validation

## Documentation
- [ ] Update code comments
- [ ] Update API documentation
- [ ] Update user documentation if needed

## Code Review & Merge
- [ ] Self-review all changes
- [ ] Create pull request
- [ ] Address review feedback
- [ ] Merge to main branch

## Notes
- Add any implementation notes or considerations here
- Track blockers and dependencies

---
*Generated by Go Code Analyzer*
`

	return os.WriteFile(filePath, []byte(content), 0644)
}

// extractDomainContext extracts domain context from code mapping
func extractDomainContext(codeMapping *shared.CodeMapping) string {
	if len(codeMapping.RelevantFunctions) == 0 {
		return "general"
	}
	
	// Simple heuristic to determine domain based on function packages
	packages := make(map[string]int)
	for _, rf := range codeMapping.RelevantFunctions {
		parts := strings.Split(rf.Function.Package, "/")
		if len(parts) > 0 {
			domain := parts[len(parts)-1]
			packages[domain]++
		}
	}
	
	// Find most common domain
	maxCount := 0
	var dominantDomain string
	for domain, count := range packages {
		if count > maxCount {
			maxCount = count
			dominantDomain = domain
		}
	}
	
	if dominantDomain == "" {
		return "general"
	}
	
	return dominantDomain
}

// CommitScaffolding commits the scaffolding files to the branch
func (bm *BranchManager) CommitScaffolding(branch *shared.FeatureBranch) error {
	// Add scaffolding files
	cmd := exec.Command("git", "add", "implementation/")
	cmd.Dir = bm.workingDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git add failed: %s", string(output))
	}
	
	// Commit scaffolding
	commitMsg := fmt.Sprintf("Add implementation scaffolding for: %s\n\n🤖 Generated with Go Code Analyzer", branch.Requirement)
	cmd = exec.Command("git", "commit", "-m", commitMsg)
	cmd.Dir = bm.workingDir
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git commit failed: %s", string(output))
	}
	
	return nil
}