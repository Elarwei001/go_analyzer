package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

type GitRepository struct {
	sourceDir   string
	progressCallback func(string) // Callback for progress updates
}

func (g *GitRepository) SetProgressCallback(callback func(string)) {
	g.progressCallback = callback
}

func NewGitRepository(sourceDir string) *GitRepository {
	return &GitRepository{
		sourceDir: sourceDir,
	}
}

func (g *GitRepository) Clone(repoURL string) (string, error) {
	if err := os.MkdirAll(g.sourceDir, 0755); err != nil {
		return "", fmt.Errorf("failed to create source directory: %w", err)
	}

	repoName := g.extractRepoName(repoURL)
	targetPath := filepath.Join(g.sourceDir, repoName)

	if _, err := os.Stat(targetPath); err == nil {
		// Repository already exists, just update it with git pull
		fmt.Printf("Repository already exists at %s, updating...\n", targetPath)
		if g.progressCallback != nil {
			g.progressCallback("Repository exists, updating with git pull...")
		}
		
		return g.updateRepository(targetPath)
	}

	// Repository doesn't exist, clone it
	if g.progressCallback != nil {
		g.progressCallback("Starting git clone...")
	}
	cmd := exec.Command("git", "clone", "--progress", repoURL, targetPath)
	
	// Capture both stdout and stderr for progress info
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", fmt.Errorf("failed to create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start git clone: %w", err)
	}

	// Read progress output in real-time
	scanner := bufio.NewScanner(stderr)
	var lastProgress string
	
	for scanner.Scan() {
		line := scanner.Text()
		if g.progressCallback != nil {
			// Clean up git progress line (remove carriage returns and extra spaces)
			cleanLine := strings.TrimSpace(strings.ReplaceAll(line, "\r", ""))
			
			// Only show meaningful progress updates and avoid duplicates
			if cleanLine != "" && cleanLine != lastProgress {
				if strings.Contains(cleanLine, "%") || 
				   strings.Contains(cleanLine, "Receiving objects") || 
				   strings.Contains(cleanLine, "Resolving deltas") || 
				   strings.Contains(cleanLine, "Counting objects") ||
				   strings.Contains(cleanLine, "Compressing objects") ||
				   strings.Contains(cleanLine, "done") {
					
					// Show all meaningful progress updates
					g.progressCallback(fmt.Sprintf("Git: %s", cleanLine))
					lastProgress = cleanLine
				}
			}
		}
	}

	if err := cmd.Wait(); err != nil {
		return "", fmt.Errorf("git clone failed: %w", err)
	}

	return targetPath, nil
}

func (g *GitRepository) updateRepository(repoPath string) (string, error) {
	// Change to repository directory and run git pull
	cmd := exec.Command("git", "-C", repoPath, "pull", "--progress", "origin")
	
	// Capture stderr for progress info (git outputs progress to stderr)
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", fmt.Errorf("failed to create stderr pipe for git pull: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start git pull: %w", err)
	}

	// Read progress output in real-time
	scanner := bufio.NewScanner(stderr)
	var lastProgress string
	
	for scanner.Scan() {
		line := scanner.Text()
		if g.progressCallback != nil {
			// Clean up git progress line
			cleanLine := strings.TrimSpace(strings.ReplaceAll(line, "\r", ""))
			
			// Only show meaningful progress updates and avoid duplicates
			if cleanLine != "" && cleanLine != lastProgress {
				if strings.Contains(cleanLine, "%") || 
				   strings.Contains(cleanLine, "Receiving objects") || 
				   strings.Contains(cleanLine, "Resolving deltas") || 
				   strings.Contains(cleanLine, "Counting objects") ||
				   strings.Contains(cleanLine, "Compressing objects") ||
				   strings.Contains(cleanLine, "From ") ||
				   strings.Contains(cleanLine, "Already up to date") ||
				   strings.Contains(cleanLine, "Fast-forward") ||
				   strings.Contains(cleanLine, "done") {
					
					// Show all meaningful progress updates
					g.progressCallback(fmt.Sprintf("Git: %s", cleanLine))
					lastProgress = cleanLine
				}
			}
		}
	}

	if err := cmd.Wait(); err != nil {
		return "", fmt.Errorf("git pull failed: %w", err)
	}

	if g.progressCallback != nil {
		g.progressCallback("Repository updated successfully")
	}
	
	return repoPath, nil
}

// shouldShowProgress determines if we should show this progress update
// Only show every 20% to avoid spam
func shouldShowProgress(line string) bool {
	re := regexp.MustCompile(`(\d+)%`)
	matches := re.FindStringSubmatch(line)
	if len(matches) > 1 {
		if percent, err := strconv.Atoi(matches[1]); err == nil {
			// Show progress every 20% (20, 40, 60, 80, 100)
			return percent%20 == 0 && percent > 0
		}
	}
	return false
}

func (g *GitRepository) extractRepoName(repoURL string) string {
	parts := strings.Split(strings.TrimSuffix(repoURL, ".git"), "/")
	if len(parts) > 0 {
		return parts[len(parts)-1]
	}
	return "repository"
}