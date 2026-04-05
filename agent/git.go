package agent

import (
	"bufio"
	"fmt"
	"os/exec"
	"strings"
)

// GitInit initializes a git repository in the knowledge base
func GitInit(knowledgePath string) error {
	if IsGitRepo(knowledgePath) {
		return nil
	}

	cmd := exec.Command("git", "init")
	cmd.Dir = knowledgePath
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git init failed: %s", string(output))
	}

	Info("git", "Initialized git repository", map[string]string{"path": knowledgePath})
	return nil
}

// GitCommit stages and commits changes in the knowledge base
func GitCommit(knowledgePath, message string) error {
	if !IsGitRepo(knowledgePath) {
		if err := GitInit(knowledgePath); err != nil {
			return fmt.Errorf("failed to initialize git: %w", err)
		}
	}

	addCmd := exec.Command("git", "add", ".")
	addCmd.Dir = knowledgePath
	if output, err := addCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git add failed: %s", string(output))
	}

	statusCmd := exec.Command("git", "diff", "--cached", "--quiet")
	statusCmd.Dir = knowledgePath
	if statusCmd.Run() == nil {
		Info("git", "No changes to commit")
		return nil
	}

	commitCmd := exec.Command("git", "commit", "-m", message)
	commitCmd.Dir = knowledgePath
	if output, err := commitCmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git commit failed: %s", string(output))
	}

	Info("git", "Committed changes", map[string]string{"message": message})
	return nil
}

// IsGitRepo checks if a directory is a git repository
func IsGitRepo(path string) bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	cmd.Dir = path
	return cmd.Run() == nil
}

// IsGitAvailable checks if git is installed and available
func IsGitAvailable() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

// GitLog returns recent git log entries
func GitLog(knowledgePath string, count int) ([]string, error) {
	if !IsGitRepo(knowledgePath) {
		return nil, fmt.Errorf("not a git repository")
	}

	cmd := exec.Command("git", "log", fmt.Sprintf("--oneline"), fmt.Sprintf("-%d", count))
	cmd.Dir = knowledgePath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("git log failed: %s", string(output))
	}

	scanner := bufio.NewScanner(strings.NewReader(strings.TrimSpace(string(output))))
	var result []string
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			result = append(result, line)
		}
	}

	return result, nil
}

// GitStatus returns the current git status
func GitStatus(knowledgePath string) (string, error) {
	if !IsGitRepo(knowledgePath) {
		return "Not a git repository", nil
	}

	cmd := exec.Command("git", "status", "--short")
	cmd.Dir = knowledgePath
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("git status failed: %s", string(output))
	}

	if len(output) == 0 {
		return "Working tree clean", nil
	}

	return string(output), nil
}

// EnsureGitRepo initializes git if not already present and auto-commit is enabled
func EnsureGitRepo(knowledgePath string, autoCommit bool) error {
	if !IsGitAvailable() {
		return nil
	}

	if !IsGitRepo(knowledgePath) {
		if err := GitInit(knowledgePath); err != nil {
			return err
		}
	}

	if autoCommit {
		return GitCommit(knowledgePath, "init: Initialize knowledge base version control")
	}

	return nil
}
