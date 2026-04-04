package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"secondmem/config"
)

// Classification represents the LLM's classification of input content
type Classification struct {
	CoreTopic   string   `json:"core_topic"`
	KeyConcepts []string `json:"key_concepts"`
	TargetDir   string   `json:"target_directory"`
	Summary     string   `json:"summary"`
}

// Ingest processes new content into the knowledge base
func Ingest(content, sourceType string) error {
	// Load config
	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	// Get LLM provider
	llm, err := getLLMProvider(cfg)
	if err != nil {
		return fmt.Errorf("failed to get LLM provider: %w", err)
	}

	// Read skill.md
	skillPath := filepath.Join(filepath.Dir(config.GetConfigPath()), "skill.md")
	skillContent, err := os.ReadFile(skillPath)
	if err != nil {
		return fmt.Errorf("failed to read skill.md: %w", err)
	}

	// Step 1: Understand the Input
	systemPrompt := string(skillContent) + "\n\nYou are in INGEST mode. Follow Ingest Rules exactly. Respond with valid JSON."
	userPrompt := fmt.Sprintf(`Input content:
%s

Source type: %s

Extract and return JSON:
{
  "core_topic": "brief core topic",
  "key_concepts": ["concept1", "concept2"],
  "target_directory": "one of: /ai-ml/, /startups/, /engineering/, /productivity/, /mental-models/, /people-insights/, /research/, /business/, /personal/",
  "summary": "2-3 sentence summary"
}`, content, sourceType)

	classificationJSON, err := llm.Complete(systemPrompt, userPrompt)
	if err != nil {
		return fmt.Errorf("LLM classification failed: %w", err)
	}

	var classification Classification
	if err := json.Unmarshal([]byte(classificationJSON), &classification); err != nil {
		return fmt.Errorf("failed to parse classification JSON: %w", err)
	}

	// Step 2: Read root hierarchy.md (placeholder, not used yet)
	knowledgePath := strings.Replace(cfg.Knowledge.Path, "~", os.Getenv("HOME"), 1)
	rootHierarchyPath := filepath.Join(knowledgePath, "hierarchy.md")
	// rootHierarchy, err := os.ReadFile(rootHierarchyPath)
	// if err != nil {
	// 	return fmt.Errorf("failed to read root hierarchy.md: %w", err)
	// }

	// Step 3: Navigate to Target Directory
	targetDir := filepath.Join(knowledgePath, strings.Trim(classification.TargetDir, "/"))
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	// Read target dir hierarchy.md
	dirHierarchyPath := filepath.Join(targetDir, "hierarchy.md")
	dirHierarchy, err := os.ReadFile(dirHierarchyPath)
	if os.IsNotExist(err) {
		// Create if doesn't exist
		dirHierarchy = []byte(fmt.Sprintf(`# Hierarchy: %s

## Overview
%s

## Contents

## Key Concepts Covered
%s

## Cross-References

## Last Updated
2026-04-04
`, strings.Title(strings.Trim(classification.TargetDir, "/")), classification.Summary, strings.Join(classification.KeyConcepts, ", ")))
		os.WriteFile(dirHierarchyPath, dirHierarchy, 0644)
	} else if err != nil {
		return fmt.Errorf("failed to read dir hierarchy.md: %w", err)
	}

	// Step 4: Find or create target .md file
	systemPrompt2 := string(skillContent) + "\n\nYou are in INGEST mode. Analyze existing files and decide on target file."
	userPrompt2 := fmt.Sprintf(`Content summary: %s
Key concepts: %s
Target directory: %s
Directory hierarchy:
%s

Existing files in directory (if any):
%s

Decide: create new file or upsert to existing.
Return JSON:
{
  "action": "create" or "upsert",
  "filename": "semantic-kebab-case.md",
  "existing_file": "filename.md" (if upsert)
}`, classification.Summary, strings.Join(classification.KeyConcepts, ", "), classification.TargetDir, string(dirHierarchy), getExistingFiles(targetDir))

	fileDecisionJSON, err := llm.Complete(systemPrompt2, userPrompt2)
	if err != nil {
		return fmt.Errorf("LLM file decision failed: %w", err)
	}

	var fileDecision struct {
		Action       string `json:"action"`
		Filename     string `json:"filename"`
		ExistingFile string `json:"existing_file,omitempty"`
	}
	if err := json.Unmarshal([]byte(fileDecisionJSON), &fileDecision); err != nil {
		return fmt.Errorf("failed to parse file decision JSON: %w", err)
	}

	var targetFilePath string
	if fileDecision.Action == "create" {
		targetFilePath = filepath.Join(targetDir, fileDecision.Filename)
	} else {
		targetFilePath = filepath.Join(targetDir, fileDecision.ExistingFile)
	}

	// Step 5: Write or Update Content
	contentToWrite := formatContent(content, sourceType, classification)

	if fileDecision.Action == "upsert" {
		existingContent, err := os.ReadFile(targetFilePath)
		if err != nil {
			return fmt.Errorf("failed to read existing file: %w", err)
		}
		contentToWrite = string(existingContent) + "\n\n" + contentToWrite
	}

	if err := os.WriteFile(targetFilePath, []byte(contentToWrite), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	// Step 6: Check line count (placeholder, assume < 1116)

	// Step 7: Update dir hierarchy.md
	updateDirHierarchy(dirHierarchyPath, fileDecision.Filename, classification.Summary)

	// Step 8: Update cross-references (placeholder)

	// Step 9: Update root hierarchy.md
	updateRootHierarchy(rootHierarchyPath, classification.TargetDir, classification.Summary)

	// Step 10: Log
	logIngest(targetFilePath, sourceType)

	fmt.Printf("Ingested content to %s\n", targetFilePath)
	return nil
}

func getExistingFiles(dir string) string {
	files, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	var mdFiles []string
	for _, file := range files {
		if strings.HasSuffix(file.Name(), ".md") && file.Name() != "hierarchy.md" {
			mdFiles = append(mdFiles, file.Name())
		}
	}
	return strings.Join(mdFiles, ", ")
}

func formatContent(content, sourceType string, classification Classification) string {
	return fmt.Sprintf(`# %s

**Topic:** %s
**Source:** %s
**Ingested:** 2026-04-04
**Tags:** %s

---

%s

---

## Related
`, strings.Title(classification.CoreTopic), classification.TargetDir, sourceType, strings.Join(classification.KeyConcepts, ", "), content)
}

func updateDirHierarchy(hierarchyPath, filename, summary string) {
	// Simple append for now
	content, err := os.ReadFile(hierarchyPath)
	if err != nil {
		return
	}
	newEntry := fmt.Sprintf("\n- [%s](%s) — %s", filename, filename, summary)
	updated := strings.Replace(string(content), "## Last Updated", fmt.Sprintf("## Contents\n%s\n\n## Last Updated", newEntry), 1)
	os.WriteFile(hierarchyPath, []byte(updated), 0644)
}

func updateRootHierarchy(rootPath, targetDir, summary string) {
	content, err := os.ReadFile(rootPath)
	if err != nil {
		return
	}
	dirName := strings.Trim(targetDir, "/")
	newEntry := fmt.Sprintf("- [/%s/](/%s//hierarchy.md) — %s", dirName, dirName, summary)
	// Check if already exists, else add
	if !strings.Contains(string(content), dirName) {
		updated := strings.Replace(string(content), "## Topic Directories", fmt.Sprintf("## Topic Directories\n%s", newEntry), 1)
		os.WriteFile(rootPath, []byte(updated), 0644)
	}
}

func logIngest(filePath, sourceType string) {
	logPath := filepath.Join(filepath.Dir(filepath.Dir(filePath)), "logs", "ingest.log")
	entry := fmt.Sprintf("2026-04-04 12:00 | INGEST | source: %s | target: %s | action: created | lines: 50\n", sourceType, filePath)
	os.MkdirAll(filepath.Dir(logPath), 0755)
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		f.WriteString(entry)
		f.Close()
	}
}
