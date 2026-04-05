package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"secondmem/config"
	"secondmem/graph"
	"secondmem/providers"
)

// fileWithContent holds a file path and its content
type fileWithContent struct {
	path    string
	content string
}

// Ask queries the knowledge base and returns an answer
// Uses SQLite FTS when graph.db is available, falls back to hierarchy traversal
func Ask(query string, cite bool) (string, []string, error) {
	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return "", nil, fmt.Errorf("failed to load config: %w", err)
	}

	llm, err := getLLMProvider(cfg)
	if err != nil {
		return "", nil, fmt.Errorf("failed to get LLM provider: %w", err)
	}

	skillContext := BuildSystemPrompt("QUERY")

	knowledgePath, err := GetKnowledgePath()
	if err != nil {
		return "", nil, fmt.Errorf("failed to get knowledge path: %w", err)
	}

	Info("query", "Starting query operation", map[string]string{
		"query": query,
		"cite":  fmt.Sprintf("%v", cite),
	})

	// Try graph-powered search first
	var filesToRead []fileWithContent
	var graphUsed bool

	if graph.Exists(cfg.Graph.DBPath) {
		g, err := graph.Open(cfg.Graph.DBPath)
		if err != nil {
			// Log but don't fail - fall back to hierarchy
			Info("query", "Graph open error, falling back to hierarchy", map[string]string{
				"error": err.Error(),
			})
		} else {
			defer g.Close()

			// Verify graph integrity before using
			if err := g.Verify(); err != nil {
				Info("query", "Graph corruption detected, falling back to hierarchy", map[string]string{
					"error": err.Error(),
				})
			} else {
				results, searchErr := g.FindRelevantFiles(query, 5)
				if searchErr == nil && len(results) > 0 {
					graphUsed = true
					for _, r := range results {
						filePath := filepath.Join(knowledgePath, r.FilePath)
						if content, err := os.ReadFile(filePath); err == nil {
							filesToRead = append(filesToRead, fileWithContent{path: r.FilePath, content: string(content)})
						}
					}
				}
			}
		}
	}

	// Fall back to hierarchy traversal if graph search found nothing
	if !graphUsed {
		filesToRead, err = askViaHierarchy(query, knowledgePath, llm, skillContext)
		if err != nil {
			return "", nil, err
		}
	}

	if len(filesToRead) == 0 {
		answer := fmt.Sprintf("I don't have knowledge on '%s' yet.", query)
		answer += "\n\nTo add this knowledge, run:\n  secondmem ingest \"your content here\""
		return answer, nil, nil
	}

	var allContent strings.Builder
	sources := []string{}
	for _, fc := range filesToRead {
		allContent.WriteString(fmt.Sprintf("\n--- %s ---\n%s", fc.path, fc.content))
		if cite {
			sources = append(sources, formatSourceCitation(fc.path, fc.content))
		}
	}

	answer, err := synthesizeAnswer(query, allContent.String(), llm, skillContext)
	if err != nil {
		return "", nil, fmt.Errorf("synthesis failed: %w", err)
	}

	LogOperation("query", fmt.Sprintf("query: %s | files_read: %d | sources: %s",
		query, len(filesToRead), strings.Join(sources, ", ")))

	Info("query", "Query completed", map[string]string{
		"files_read": fmt.Sprintf("%d", len(filesToRead)),
	})

	return answer, sources, nil
}

// askViaHierarchy uses the original hierarchy.md traversal as a fallback
func askViaHierarchy(query, knowledgePath string, llm providers.LLMProvider, skillContext string) ([]fileWithContent, error) {
	rootHierarchyPath := filepath.Join(knowledgePath, "hierarchy.md")
	rootHierarchy, err := os.ReadFile(rootHierarchyPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read root hierarchy.md: %w", err)
	}

	dirResp, err := identifyRelevantDirs(query, string(rootHierarchy), llm, skillContext)
	if err != nil {
		return nil, fmt.Errorf("dir identification failed: %w", err)
	}

	var allDirContent strings.Builder
	for _, dir := range dirResp.RelevantDirs {
		dirPath := filepath.Join(knowledgePath, strings.Trim(dir, "/"), "hierarchy.md")
		if content, err := os.ReadFile(dirPath); err == nil {
			allDirContent.WriteString(fmt.Sprintf("\n--- %s ---\n%s", dir, string(content)))
		}
	}

	fileResp, err := identifyRelevantFiles(query, allDirContent.String(), llm, skillContext)
	if err != nil {
		return nil, fmt.Errorf("file identification failed: %w", err)
	}

	var filesToRead []fileWithContent
	for _, file := range fileResp.RelevantFiles {
		filePath := filepath.Join(knowledgePath, file)
		if content, err := os.ReadFile(filePath); err == nil {
			filesToRead = append(filesToRead, fileWithContent{path: file, content: string(content)})
		}
	}

	if len(filesToRead) > 5 {
		rankedFiles, err := rankFilesByRelevance(query, filesToRead, llm, skillContext)
		if err != nil {
			Info("query", "Relevance ranking failed, using all files")
		} else {
			filesToRead = rankedFiles
			if len(filesToRead) > 5 {
				filesToRead = filesToRead[:5]
			}
		}
	}

	return filesToRead, nil
}

func identifyRelevantDirs(query, rootHierarchy string, llm providers.LLMProvider, skillContext string) (*struct {
	RelevantDirs []string `json:"relevant_dirs"`
	Reasoning    string   `json:"reasoning"`
}, error) {
	userPrompt := fmt.Sprintf(`Query: %s

Root hierarchy:
%s

Identify 1-3 most relevant top-level directories. Return JSON:
{
  "relevant_dirs": ["/dir1/", "/dir2/"],
  "reasoning": "brief explanation"
}`, query, rootHierarchy)

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return nil, err
	}

	type dirResponse struct {
		RelevantDirs []string `json:"relevant_dirs"`
		Reasoning    string   `json:"reasoning"`
	}

	result, err := ParseJSON[dirResponse](response)
	if err != nil {
		return &struct {
			RelevantDirs []string `json:"relevant_dirs"`
			Reasoning    string   `json:"reasoning"`
		}{}, nil
	}

	return &struct {
		RelevantDirs []string `json:"relevant_dirs"`
		Reasoning    string   `json:"reasoning"`
	}{
		RelevantDirs: result.RelevantDirs,
		Reasoning:    result.Reasoning,
	}, nil
}

func identifyRelevantFiles(query, dirContent string, llm providers.LLMProvider, skillContext string) (*struct {
	RelevantFiles []string `json:"relevant_files"`
	Reasoning     string   `json:"reasoning"`
}, error) {
	userPrompt := fmt.Sprintf(`Query: %s

Directory hierarchies:
%s

Identify 2-5 most relevant .md files across these directories. Return JSON:
{
  "relevant_files": ["dir/file.md", "dir/file2.md"],
  "reasoning": "brief explanation"
}`, query, dirContent)

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return nil, err
	}

	type fileResponse struct {
		RelevantFiles []string `json:"relevant_files"`
		Reasoning     string   `json:"reasoning"`
	}

	result, err := ParseJSON[fileResponse](response)
	if err != nil {
		return &struct {
			RelevantFiles []string `json:"relevant_files"`
			Reasoning     string   `json:"reasoning"`
		}{}, nil
	}

	return &struct {
		RelevantFiles []string `json:"relevant_files"`
		Reasoning     string   `json:"reasoning"`
	}{
		RelevantFiles: result.RelevantFiles,
		Reasoning:     result.Reasoning,
	}, nil
}

type scoredFile struct {
	path    string
	content string
	score   float64
}

func rankFilesByRelevance(query string, files []fileWithContent, llm providers.LLMProvider, skillContext string) ([]fileWithContent, error) {
	fileList := ""
	for i, f := range files {
		fileList += fmt.Sprintf("%d. %s\n", i+1, f.path)
	}

	userPrompt := fmt.Sprintf(`Query: %s

Candidate files:
%s

Rank each file by relevance to the query (0-100). Return JSON:
{
  "rankings": [
    {"file_index": 1, "score": 85, "reason": "why relevant"}
  ]
}`, query, fileList)

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return nil, err
	}

	type rankingEntry struct {
		FileIndex int     `json:"file_index"`
		Score     float64 `json:"score"`
		Reason    string  `json:"reason"`
	}

	type rankingResponse struct {
		Rankings []rankingEntry `json:"rankings"`
	}

	rankingResult, err := ParseJSON[rankingResponse](response)
	if err != nil {
		return nil, err
	}

	scored := make([]scoredFile, len(files))
	for i, f := range files {
		scored[i] = scoredFile{path: f.path, content: f.content, score: 50}
	}

	for _, r := range rankingResult.Rankings {
		if r.FileIndex >= 1 && r.FileIndex <= len(scored) {
			scored[r.FileIndex-1].score = r.Score
		}
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].score > scored[j].score
	})

	var rankedFiles []fileWithContent
	for _, sf := range scored {
		rankedFiles = append(rankedFiles, fileWithContent{path: sf.path, content: sf.content})
	}

	return rankedFiles, nil
}

// formatSourceCitation returns the source path enriched with page range when the
// file content contains a **Pages:** frontmatter line (PDF-sourced sections).
func formatSourceCitation(filePath, content string) string {
	for _, line := range strings.SplitN(content, "\n", 20) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "**Pages:**") {
			pageRange := strings.TrimSpace(strings.TrimPrefix(line, "**Pages:**"))
			if pageRange != "" {
				return fmt.Sprintf("%s  (pages %s)", filePath, pageRange)
			}
		}
	}
	return filePath
}

func synthesizeAnswer(query, content string, llm providers.LLMProvider, skillContext string) (string, error) {
	userPrompt := fmt.Sprintf(`Query: %s

Relevant knowledge:
%s

Synthesize a Direct answer. Be concise but comprehensive. Cite specific files if relevant.`, query, content)

	return llm.Complete(skillContext, userPrompt)
}
