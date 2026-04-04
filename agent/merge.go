package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"secondmem/config"
)

// Merge merges two semantically overlapping files
func Merge(file1, file2 string) error {
	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return err
	}

	llm, err := getLLMProvider(cfg)
	if err != nil {
		return err
	}

	// Read both files
	content1, err := os.ReadFile(file1)
	if err != nil {
		return err
	}
	content2, err := os.ReadFile(file2)
	if err != nil {
		return err
	}

	// LLM: determine if they overlap >70%
	systemPrompt := "You are a knowledge merger. Determine if two files have >70% semantic overlap."
	userPrompt := fmt.Sprintf(`File 1: %s

File 2: %s

Do these files cover the same topic with >70% overlap? Answer yes or no, and explain.`, string(content1), string(content2))

	response, err := llm.Complete(systemPrompt, userPrompt)
	if err != nil {
		return err
	}

	if !strings.Contains(strings.ToLower(response), "yes") {
		return nil // no merge
	}

	// Merge: choose descriptive name, combine content
	name1 := strings.TrimSuffix(filepath.Base(file1), ".md")
	name2 := strings.TrimSuffix(filepath.Base(file2), ".md")
	mergedName := name1 // or LLM choose
	if len(name2) > len(name1) {
		mergedName = name2
	}

	mergedContent := fmt.Sprintf("# %s\n\n**Merged from:** %s, %s\n\n%s\n\n---\n\n%s", strings.Title(mergedName), name1, name2, string(content1), string(content2))

	mergedPath := filepath.Join(filepath.Dir(file1), mergedName+".md")
	os.WriteFile(mergedPath, []byte(mergedContent), 0644)

	// Update hierarchy.md
	dir := filepath.Dir(file1)
	hierarchyPath := filepath.Join(dir, "hierarchy.md")
	updateDirHierarchy(hierarchyPath, mergedName+".md", fmt.Sprintf("Merged from %s and %s", name1, name2))

	// Delete originals
	os.Remove(file1)
	os.Remove(file2)

	return nil
}
