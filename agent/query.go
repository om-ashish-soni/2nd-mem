package agent

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"secondmem/config"
)

// Ask queries the knowledge base and returns an answer
func Ask(query string, cite bool) (string, []string, error) {
	// Load config
	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return "", nil, fmt.Errorf("failed to load config: %w", err)
	}

	// Get LLM provider
	llm, err := getLLMProvider(cfg)
	if err != nil {
		return "", nil, fmt.Errorf("failed to get LLM provider: %w", err)
	}

	// Read skill.md
	skillPath := filepath.Join(filepath.Dir(config.GetConfigPath()), "skill.md")
	skillContent, err := os.ReadFile(skillPath)
	if err != nil {
		return "", nil, fmt.Errorf("failed to read skill.md: %w", err)
	}

	// Step 1: Read root hierarchy.md
	knowledgePath := strings.Replace(cfg.Knowledge.Path, "~", os.Getenv("HOME"), 1)
	rootHierarchyPath := filepath.Join(knowledgePath, "hierarchy.md")
	rootHierarchy, err := os.ReadFile(rootHierarchyPath)
	if err != nil {
		return "", nil, fmt.Errorf("failed to read root hierarchy.md: %w", err)
	}

	// Step 2: LLM: Identify 1-3 relevant dirs
	systemPrompt := string(skillContent) + "\n\nYou are in QUERY mode. Follow Query Rules exactly. Respond with valid JSON."
	userPrompt := fmt.Sprintf(`Query: %s

Root hierarchy:
%s

Identify 1-3 most relevant top-level directories. Return JSON:
{
  "relevant_dirs": ["/dir1/", "/dir2/"],
  "reasoning": "brief explanation"
}`, query, string(rootHierarchy))

	dirJSON, err := llm.Complete(systemPrompt, userPrompt)
	if err != nil {
		return "", nil, fmt.Errorf("LLM dir identification failed: %w", err)
	}

	var dirResp struct {
		RelevantDirs []string `json:"relevant_dirs"`
	}
	if err := json.Unmarshal([]byte(dirJSON), &dirResp); err != nil {
		return "", nil, fmt.Errorf("failed to parse dir response: %w", err)
	}

	// Step 3: Read relevant dir hierarchies
	var allDirContent strings.Builder
	for _, dir := range dirResp.RelevantDirs {
		dirPath := filepath.Join(knowledgePath, strings.Trim(dir, "/"), "hierarchy.md")
		if content, err := os.ReadFile(dirPath); err == nil {
			allDirContent.WriteString(fmt.Sprintf("\n--- %s ---\n%s", dir, string(content)))
		}
	}

	// Step 4: LLM: Identify 2-5 relevant files
	userPrompt2 := fmt.Sprintf(`Query: %s

Directory hierarchies:
%s

Identify 2-5 most relevant .md files across these directories. Return JSON:
{
  "relevant_files": ["dir/file.md", "dir/file2.md"],
  "reasoning": "brief explanation"
}`, query, allDirContent.String())

	fileJSON, err := llm.Complete(systemPrompt, userPrompt2)
	if err != nil {
		return "", nil, fmt.Errorf("LLM file identification failed: %w", err)
	}

	var fileResp struct {
		RelevantFiles []string `json:"relevant_files"`
	}
	if err := json.Unmarshal([]byte(fileJSON), &fileResp); err != nil {
		return "", nil, fmt.Errorf("failed to parse file response: %w", err)
	}

	// Step 5: Read relevant files
	var allContent strings.Builder
	sources := []string{}
	for _, file := range fileResp.RelevantFiles {
		filePath := filepath.Join(knowledgePath, file)
		if content, err := os.ReadFile(filePath); err == nil {
			allContent.WriteString(fmt.Sprintf("\n--- %s ---\n%s", file, string(content)))
			if cite {
				sources = append(sources, file)
			}
		}
	}

	if allContent.Len() == 0 {
		return fmt.Sprintf("I don't have knowledge on '%s' yet.\n\nTo add it, run:\n  secondmem ingest \"your content here\"", query), nil, nil
	}

	// Step 6: LLM: Synthesize answer
	userPrompt3 := fmt.Sprintf(`Query: %s

Relevant knowledge:
%s

Synthesize a direct answer. Be concise but comprehensive. Cite specific files if relevant.`, query, allContent.String())

	answer, err := llm.Complete(systemPrompt, userPrompt3)
	if err != nil {
		return "", nil, fmt.Errorf("LLM synthesis failed: %w", err)
	}

	return answer, sources, nil
}
