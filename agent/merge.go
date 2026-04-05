package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"secondmem/config"
)

// mergeResponse represents the LLM's merge decision
type mergeResponse struct {
	ShouldMerge       bool    `json:"should_merge"`
	OverlapPercentage float64 `json:"overlap_percentage"`
	MergedContent     string  `json:"merged_content"`
	MergedFilename    string  `json:"merged_filename"`
	Reason            string  `json:"reason"`
}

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

	skillContext := BuildSystemPrompt("MERGE")

	content1, err := os.ReadFile(file1)
	if err != nil {
		return err
	}
	content2, err := os.ReadFile(file2)
	if err != nil {
		return err
	}

	userPrompt := fmt.Sprintf(`File 1:
%s

File 2:
%s

Determine if these files have >70%% semantic overlap and should be merged.
If yes, produce a merged version that deduplicates content and combines intelligently.
Return JSON:
{
  "should_merge": true,
  "overlap_percentage": 75,
  "merged_content": "the complete merged content",
  "merged_filename": "descriptive-name.md",
  "reason": "brief explanation"
}`, string(content1), string(content2))

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return fmt.Errorf("merge analysis failed: %w", err)
	}

	mergeResult, err := ParseJSON[mergeResponse](response)
	if err != nil {
		Info("merge", "Failed to parse merge response, falling back to basic merge")
		mergeResult = basicMerge(file1, file2, content1, content2)
	}

	if !mergeResult.ShouldMerge {
		Info("merge", "Files do not have sufficient overlap to merge", map[string]string{
			"file1":   file1,
			"file2":   file2,
			"overlap": fmt.Sprintf("%.0f%%", mergeResult.OverlapPercentage),
		})
		return nil
	}

	dir := filepath.Dir(file1)
	mergedFilename := toKebabCase(mergeResult.MergedFilename)
	if mergedFilename == "" {
		mergedFilename = toKebabCase(filepath.Base(file1))
	}
	if !strings.HasSuffix(mergedFilename, ".md") {
		mergedFilename += ".md"
	}

	mergedPath := filepath.Join(dir, mergedFilename)

	mergedContent := fmt.Sprintf(`# %s

**Merged from:** %s, %s
**Merge Date:** %s
**Overlap:** %.0f%%

---

%s

---

## Related
`, strings.Title(strings.TrimSuffix(mergedFilename, ".md")),
		filepath.Base(file1), filepath.Base(file2),
		Now(), mergeResult.OverlapPercentage,
		mergeResult.MergedContent)

	if err := os.WriteFile(mergedPath, []byte(mergedContent), 0644); err != nil {
		return fmt.Errorf("failed to write merged file: %w", err)
	}

	hierarchyPath := filepath.Join(dir, "hierarchy.md")
	if err := AddFileToHierarchy(hierarchyPath, mergedFilename, fmt.Sprintf("Merged from %s and %s", filepath.Base(file1), filepath.Base(file2))); err != nil {
		Warn("merge", "Failed to update hierarchy", map[string]string{"error": err.Error()})
	}

	if err := UpdateCrossReferences(file1, mergedPath, dir); err != nil {
		Warn("merge", "Failed to update cross-references for file1", map[string]string{"error": err.Error()})
	}
	if err := UpdateCrossReferences(file2, mergedPath, dir); err != nil {
		Warn("merge", "Failed to update cross-references for file2", map[string]string{"error": err.Error()})
	}

	os.Remove(file1)
	os.Remove(file2)

	LogOperation("rebalance", fmt.Sprintf("MERGE | files: %s, %s | result: %s | overlap: %.0f%%",
		filepath.Base(file1), filepath.Base(file2), mergedFilename, mergeResult.OverlapPercentage))

	Info("merge", "Merge operation completed", map[string]string{
		"result":  mergedFilename,
		"overlap": fmt.Sprintf("%.0f%%", mergeResult.OverlapPercentage),
	})

	return nil
}

func basicMerge(file1, file2 string, content1, content2 []byte) *mergeResponse {
	name1 := strings.TrimSuffix(filepath.Base(file1), ".md")
	name2 := strings.TrimSuffix(filepath.Base(file2), ".md")
	mergedName := name1
	if len(name2) > len(name1) {
		mergedName = name2
	}

	mergedContent := fmt.Sprintf("%s\n\n---\n\n%s", string(content1), string(content2))

	return &mergeResponse{
		ShouldMerge:       true,
		OverlapPercentage: 50,
		MergedContent:     mergedContent,
		MergedFilename:    mergedName,
		Reason:            "Fallback: basic concatenation merge",
	}
}
