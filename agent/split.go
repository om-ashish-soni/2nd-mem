package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"secondmem/config"
)

// Split splits a large file into a subdirectory by themes
func Split(filePath string) error {
	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return err
	}

	llm, err := getLLMProvider(cfg)
	if err != nil {
		return err
	}

	// Read skill.md
	skillPath := filepath.Join(filepath.Dir(config.GetConfigPath()), "skill.md")
	skillContent, err := os.ReadFile(skillPath)
	if err != nil {
		return fmt.Errorf("failed to read skill.md: %w", err)
	}

	// Read the file
	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	// LLM: identify 2-4 themes
	systemPrompt := string(skillContent) + "\n\nYou are in SPLIT mode. Follow Split Rules exactly."
	userPrompt := fmt.Sprintf(`File content to split:
%s

Identify 2-4 major themes. Return JSON:
{
  "themes": ["theme1", "theme2"],
  "descriptions": ["desc1", "desc2"]
}`, string(content))

	themeJSON, err := llm.Complete(systemPrompt, userPrompt)
	if err != nil {
		return err
	}

	var themeResp struct {
		Themes       []string `json:"themes"`
		Descriptions []string `json:"descriptions"`
	}
	if err := json.Unmarshal([]byte(themeJSON), &themeResp); err != nil {
		return err
	}

	// Create subdirectory
	dir := filepath.Dir(filePath)
	baseName := strings.TrimSuffix(filepath.Base(filePath), ".md")
	subDir := filepath.Join(dir, baseName)
	os.MkdirAll(subDir, 0755)

	// For each theme, create file with relevant content
	// Simple: split content evenly for now
	lines := strings.Split(string(content), "\n")
	chunkSize := len(lines) / len(themeResp.Themes)

	for i, theme := range themeResp.Themes {
		start := i * chunkSize
		end := start + chunkSize
		if i == len(themeResp.Themes)-1 {
			end = len(lines)
		}

		chunkContent := strings.Join(lines[start:end], "\n")
		themeFile := filepath.Join(subDir, theme+".md")

		formattedContent := fmt.Sprintf("# %s\n\n**Topic:** %s\n\n%s", strings.Title(theme), baseName, chunkContent)
		os.WriteFile(themeFile, []byte(formattedContent), 0644)
	}

	// Create hierarchy.md in subdir
	hierarchyContent := fmt.Sprintf(`# Hierarchy: %s

## Overview
Split from %s.md due to size.

## Contents

### Files
`, strings.Title(baseName), baseName)

	for _, theme := range themeResp.Themes {
		hierarchyContent += fmt.Sprintf("- [%s.md](%s.md) — %s\n", theme, theme, theme)
	}

	hierarchyPath := filepath.Join(subDir, "hierarchy.md")
	os.WriteFile(hierarchyPath, []byte(hierarchyContent), 0644)

	// Update parent hierarchy.md
	parentHierarchy := filepath.Join(dir, "hierarchy.md")
	updateDirHierarchy(parentHierarchy, baseName+"/", fmt.Sprintf("Split from %s.md", baseName))

	// Delete original file
	os.Remove(filePath)

	return nil
}
