package agent

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"secondmem/config"
)

// themeResult represents a theme identified during split
type themeResult struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	StartLine   int    `json:"start_line"`
	EndLine     int    `json:"end_line"`
}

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

	skillContext := BuildSystemPrompt("SPLIT")

	content, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	userPrompt := fmt.Sprintf(`File content to split:
%s

Identify 2-4 major themes and which lines belong to each theme.
Return line ranges for each theme. Return JSON:
{
  "themes": [
    {"name": "theme-name", "description": "what this covers", "start_line": 1, "end_line": 50}
  ]
}`, string(content))

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return fmt.Errorf("theme identification failed: %w", err)
	}

	type splitResponse struct {
		Themes []themeResult `json:"themes"`
	}

	splitResult, err := ParseJSON[splitResponse](response)
	if err != nil {
		Info("split", "Theme parsing failed, falling back to even split")
		splitResult = &splitResponse{Themes: fallbackThemes(filePath, content)}
	}

	dir := filepath.Dir(filePath)
	baseName := strings.TrimSuffix(filepath.Base(filePath), ".md")
	subDir := filepath.Join(dir, baseName)
	if err := os.MkdirAll(subDir, 0755); err != nil {
		return fmt.Errorf("failed to create subdirectory: %w", err)
	}

	scanner := bufio.NewScanner(strings.NewReader(string(content)))
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	for _, theme := range splitResult.Themes {
		start := max(0, theme.StartLine-1)
		end := min(len(lines), theme.EndLine)

		if start >= len(lines) {
			continue
		}

		chunkContent := strings.Join(lines[start:end], "\n")
		themeFile := filepath.Join(subDir, toKebabCase(theme.Name)+".md")

		formattedContent := fmt.Sprintf(`# %s

**Source:** Split from %s
**Split Date:** %s
**Tags:** %s

---

%s

---

## Related
`, strings.Title(theme.Name), baseName, Now(), theme.Description, chunkContent)

		if err := os.WriteFile(themeFile, []byte(formattedContent), 0644); err != nil {
			Warn("split", "Failed to write theme file", map[string]string{"file": themeFile, "error": err.Error()})
			continue
		}
	}

	hierarchyContent := CreateHierarchyTemplate(
		strings.Title(baseName),
		fmt.Sprintf("Split from %s.md due to size exceeding %d lines.", baseName, cfg.Knowledge.MaxFileLines),
	)

	for _, theme := range splitResult.Themes {
		themeName := toKebabCase(theme.Name)
		hierarchyContent += fmt.Sprintf("- [%s.md](%s.md) — %s\n", themeName, themeName, theme.Description)
	}

	hierarchyContent = strings.Replace(hierarchyContent, "## Files\n", fmt.Sprintf("## Files\n"), 1)
	hierarchyPath := filepath.Join(subDir, "hierarchy.md")
	if err := os.WriteFile(hierarchyPath, []byte(hierarchyContent), 0644); err != nil {
		Warn("split", "Failed to write hierarchy", map[string]string{"error": err.Error()})
	}

	parentHierarchy := filepath.Join(dir, "hierarchy.md")
	if err := AddSubfolderToHierarchy(parentHierarchy, baseName, fmt.Sprintf("Split from %s.md", baseName)); err != nil {
		Warn("split", "Failed to update parent hierarchy", map[string]string{"error": err.Error()})
	}

	if err := UpdateCrossReferences(filePath, subDir, filepath.Dir(dir)); err != nil {
		Warn("split", "Failed to update cross-references", map[string]string{"error": err.Error()})
	}

	if err := os.Remove(filePath); err != nil {
		Warn("split", "Failed to remove original file", map[string]string{"error": err.Error()})
	}

	LogOperation("rebalance", fmt.Sprintf("SPLIT | source: %s | themes: %d | subdir: %s",
		filePath, len(splitResult.Themes), subDir))

	Info("split", "Split operation completed", map[string]string{
		"source": filePath,
		"themes": fmt.Sprintf("%d", len(splitResult.Themes)),
	})

	return nil
}

func fallbackThemes(filePath string, content []byte) []themeResult {
	scanner := bufio.NewScanner(strings.NewReader(string(content)))
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	chunkSize := len(lines) / 2
	return []themeResult{
		{Name: "part-one", Description: "First part", StartLine: 1, EndLine: chunkSize},
		{Name: "part-two", Description: "Second part", StartLine: chunkSize + 1, EndLine: len(lines)},
	}
}

func toKebabCase(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = strings.ReplaceAll(s, "_", "-")
	return s
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
