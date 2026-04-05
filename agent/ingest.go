package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"secondmem/config"
	"secondmem/providers"
)

// Classification represents the LLM's classification of input content
type Classification struct {
	CoreTopic   string   `json:"core_topic"`
	KeyConcepts []string `json:"key_concepts"`
	TargetDir   string   `json:"target_directory"`
	Summary     string   `json:"summary"`
}

// UpsertDecision represents the LLM's decision on how to upsert content
type UpsertDecision struct {
	Action        string `json:"action"`
	Filename      string `json:"filename"`
	ExistingFile  string `json:"existing_file,omitempty"`
	Section       string `json:"section,omitempty"`
	MergeStrategy string `json:"merge_strategy,omitempty"`
}

// Ingest processes new content into the knowledge base
func Ingest(content, sourceType string) error {
	return IngestWithOptions(content, sourceType, IngestOptions{})
}

// IngestOptions holds optional flags for ingest
type IngestOptions struct {
	Force        bool
	GitCommit    bool
	SkipDedup    bool
	SkipConflict bool
	PDFStrategy  string // "auto" | "flat" | "structured" — controls PDF routing
	SkipConfirm  bool   // skip cost-estimate confirmation prompt (--yes flag)
}

// IngestWithOptions processes new content with configurable options
func IngestWithOptions(content, sourceType string, opts IngestOptions) error {
	Info("ingest", "Starting ingest operation", map[string]string{
		"source_type": sourceType,
		"word_count":  fmt.Sprintf("%d", len(strings.Fields(content))),
	})

	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	llm, err := getLLMProvider(cfg)
	if err != nil {
		return fmt.Errorf("failed to get LLM provider: %w", err)
	}

	knowledgePath, err := GetKnowledgePath()
	if err != nil {
		return fmt.Errorf("failed to get knowledge path: %w", err)
	}

	if ShouldChunk(content) {
		Info("ingest", "Content exceeds 5000 words, chunking")
		return ingestChunked(content, sourceType, cfg, llm, knowledgePath, opts)
	}

	if !opts.SkipDedup {
		dupResult, err := CheckDuplicate(content, knowledgePath, llm)
		if err != nil {
			Warn("ingest", "Dedup check failed, proceeding", map[string]string{"error": err.Error()})
		} else if dupResult != nil {
			if dupResult.IsExact && !opts.Force {
				Info("ingest", "Exact duplicate detected, skipping", map[string]string{"file": dupResult.FilePath})
				fmt.Printf("Duplicate content detected. File already exists: %s (use --force to override)\n", dupResult.FilePath)
				return nil
			}
			if dupResult.Similarity > 80 && !opts.Force {
				Info("ingest", "High similarity detected", map[string]string{
					"file":       dupResult.FilePath,
					"similarity": fmt.Sprintf("%.0f%%", dupResult.Similarity),
				})
				fmt.Printf("Similar content exists in %s (%.0f%% similar). Appending to existing file.\n", dupResult.FilePath, dupResult.Similarity)
			}
		}
	}

	return ingestSingle(content, sourceType, cfg, llm, knowledgePath, opts)
}

func ingestChunked(content, sourceType string, cfg *config.Config, llm providers.LLMProvider, knowledgePath string, opts IngestOptions) error {
	chunks := ChunkContent(content)
	Info("ingest", fmt.Sprintf("Split into %d chunks", len(chunks)))

	for i, chunk := range chunks {
		Info("ingest", fmt.Sprintf("Processing chunk %d/%d", i+1, len(chunks)))

		chunkContent := fmt.Sprintf("[Chunk %d/%d of %s]\n\n%s",
			chunk.ChunkIndex+1, chunk.TotalChunks, sourceType, chunk.Content)

		if err := ingestSingle(chunkContent, fmt.Sprintf("%s:chunk-%d", sourceType, i+1), cfg, llm, knowledgePath, opts); err != nil {
			Error("ingest", fmt.Sprintf("Chunk %d failed", i+1), map[string]string{"error": err.Error()})
			return fmt.Errorf("chunk %d ingest failed: %w", i+1, err)
		}
	}

	Info("ingest", "All chunks ingested successfully")
	return nil
}

func ingestSingle(content, sourceType string, cfg *config.Config, llm providers.LLMProvider, knowledgePath string, opts IngestOptions) error {
	skillContext := BuildSystemPrompt("INGEST")

	classification, err := classifyContent(content, sourceType, llm, skillContext)
	if err != nil {
		return fmt.Errorf("classification failed: %w", err)
	}

	targetDir := filepath.Join(knowledgePath, strings.Trim(classification.TargetDir, "/"))
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return fmt.Errorf("failed to create target directory: %w", err)
	}

	dirHierarchyPath := filepath.Join(targetDir, "hierarchy.md")
	if _, err := os.Stat(dirHierarchyPath); os.IsNotExist(err) {
		template := CreateHierarchyTemplate(
			strings.Title(strings.Trim(classification.TargetDir, "/")),
			classification.Summary,
		)
		if err := os.WriteFile(dirHierarchyPath, []byte(template), 0644); err != nil {
			return fmt.Errorf("failed to create hierarchy template: %w", err)
		}
	}

	fileDecision, err := decideFileAction(classification, targetDir, llm, skillContext)
	if err != nil {
		return fmt.Errorf("file decision failed: %w", err)
	}

	var targetFilePath string
	if fileDecision.Action == "create" {
		targetFilePath = filepath.Join(targetDir, fileDecision.Filename)
	} else {
		targetFilePath = filepath.Join(targetDir, fileDecision.ExistingFile)
	}

	contentToWrite := formatContent(content, sourceType, *classification)

	if fileDecision.Action == "upsert" && fileDecision.MergeStrategy != "" {
		existingContent, err := os.ReadFile(targetFilePath)
		if err != nil {
			return fmt.Errorf("failed to read existing file: %w", err)
		}

		if !opts.SkipConflict {
			conflictResult, err := DetectConflicts(contentToWrite, string(existingContent), llm)
			if err != nil {
				Warn("ingest", "Conflict detection failed, proceeding", map[string]string{"error": err.Error()})
			} else if conflictResult.HasConflict {
				Info("ingest", "Conflicts detected, flagging", map[string]string{
					"count": fmt.Sprintf("%d", len(conflictResult.Conflicts)),
				})
				contentToWrite = addConflictMarkers(contentToWrite, conflictResult)
			}
		}

		contentToWrite, err = smartUpsert(string(existingContent), contentToWrite, fileDecision, llm, skillContext)
		if err != nil {
			Info("ingest", "Smart upsert failed, falling back to append")
			contentToWrite = string(existingContent) + "\n\n" + formatContent(content, sourceType, *classification)
		}
	}

	if err := os.WriteFile(targetFilePath, []byte(contentToWrite), 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	Info("ingest", "Content written", map[string]string{"file": targetFilePath})

	lineCount := countLines(targetFilePath)
	if lineCount > cfg.Knowledge.MaxFileLines {
		Info("ingest", "File exceeds line limit, triggering split", map[string]string{
			"lines": fmt.Sprintf("%d", lineCount),
			"limit": fmt.Sprintf("%d", cfg.Knowledge.MaxFileLines),
		})
		if err := Split(targetFilePath); err != nil {
			Warn("ingest", "Auto-split failed", map[string]string{"error": err.Error()})
		}
	}

	if err := AddFileToHierarchy(dirHierarchyPath, filepath.Base(targetFilePath), classification.Summary); err != nil {
		Warn("ingest", "Failed to update directory hierarchy", map[string]string{"error": err.Error()})
	}

	relatedFiles, err := IdentifyRelatedFiles(content, knowledgePath, llm)
	if err != nil {
		Warn("ingest", "Cross-reference identification failed", map[string]string{"error": err.Error()})
	} else if len(relatedFiles) > 0 {
		if err := AddCrossReferences(targetFilePath, relatedFiles, knowledgePath); err != nil {
			Warn("ingest", "Failed to add cross-references", map[string]string{"error": err.Error()})
		} else {
			Info("ingest", fmt.Sprintf("Added %d cross-references", len(relatedFiles)))
		}
	}

	rootHierarchyPath := filepath.Join(knowledgePath, "hierarchy.md")
	targetDirName := strings.Trim(classification.TargetDir, "/")
	if err := AddSubfolderToHierarchy(rootHierarchyPath, targetDirName, classification.Summary); err != nil {
		Warn("ingest", "Failed to update root hierarchy", map[string]string{"error": err.Error()})
	}

	LogOperation("ingest", fmt.Sprintf("source: %s | target: %s | action: %s | lines: %d",
		sourceType, targetFilePath, fileDecision.Action, lineCount))

	Info("ingest", "Ingest operation completed", map[string]string{"file": targetFilePath})
	fmt.Printf("Ingested content to %s\n", targetFilePath)
	return nil
}

func classifyContent(content, sourceType string, llm providers.LLMProvider, skillContext string) (*Classification, error) {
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

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("LLM classification failed: %w", err)
	}

	classification, err := ParseJSON[Classification](response)
	if err != nil {
		Error("ingest", "Failed to parse classification JSON", map[string]string{
			"response": response[:min(len(response), 500)],
		})
		return nil, fmt.Errorf("failed to parse classification JSON: %w", err)
	}

	if missing := ValidateRequiredFields(map[string]string{
		"core_topic":       classification.CoreTopic,
		"target_directory": classification.TargetDir,
	}); len(missing) > 0 {
		return nil, fmt.Errorf("classification missing required fields: %v", missing)
	}

	return classification, nil
}

func decideFileAction(classification *Classification, targetDir string, llm providers.LLMProvider, skillContext string) (*UpsertDecision, error) {
	existingFiles := getExistingFiles(targetDir)

	dirHierarchy, err := os.ReadFile(filepath.Join(targetDir, "hierarchy.md"))
	dirHierarchyStr := ""
	if err == nil {
		dirHierarchyStr = string(dirHierarchy)
	}

	userPrompt := fmt.Sprintf(`Content summary: %s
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
  "existing_file": "filename.md",
  "section": "## Section name (if upsert)",
  "merge_strategy": "append|replace|combine"
}`, classification.Summary, strings.Join(classification.KeyConcepts, ", "),
		classification.TargetDir, dirHierarchyStr, existingFiles)

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("LLM file decision failed: %w", err)
	}

	decision, err := ParseJSON[UpsertDecision](response)
	if err != nil {
		Error("ingest", "Failed to parse file decision JSON", map[string]string{
			"response": response[:min(len(response), 500)],
		})
		return nil, fmt.Errorf("failed to parse file decision JSON: %w", err)
	}

	if decision.Action == "" {
		decision.Action = "create"
	}

	if decision.Action == "create" && decision.Filename == "" {
		decision.Filename = strings.ToLower(strings.ReplaceAll(classification.CoreTopic, " ", "-")) + ".md"
	}

	return decision, nil
}

func smartUpsert(existingContent, newContent string, decision *UpsertDecision, llm providers.LLMProvider, skillContext string) (string, error) {
	if decision.MergeStrategy == "append" || decision.Section == "" {
		return existingContent + "\n\n" + newContent, nil
	}

	userPrompt := fmt.Sprintf(`Existing file content:
%s

New content to merge:
%s

Target section: %s
Merge strategy: %s

Merge the new content into the existing content intelligently.
Return the complete updated file content.`, existingContent, newContent, decision.Section, decision.MergeStrategy)

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return "", err
	}

	return response, nil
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
**Ingested:** %s
**Tags:** %s

---

%s

---

## Related
`, strings.Title(classification.CoreTopic), classification.TargetDir, sourceType, Now(), strings.Join(classification.KeyConcepts, ", "), content)
}

func addConflictMarkers(content string, conflicts *ConflictResult) string {
	marker := "\n\n<!-- CONFLICT: The following content conflicts with existing knowledge -->\n"
	for _, c := range conflicts.Conflicts {
		marker += fmt.Sprintf("<!-- Conflict: %s vs %s (%s) -->\n", truncate(c.Existing, 100), truncate(c.New, 100), c.Reason)
	}
	marker += "<!-- END CONFLICT -->\n\n"
	return marker + content
}
