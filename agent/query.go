package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"secondmem/config"
	"secondmem/providers"
)

// fileWithContent holds a file path and its content
type fileWithContent struct {
	path    string
	content string
}

// Ask queries the knowledge base and returns an answer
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

	rootHierarchyPath := filepath.Join(knowledgePath, "hierarchy.md")
	rootHierarchy, err := os.ReadFile(rootHierarchyPath)
	if err != nil {
		return "", nil, fmt.Errorf("failed to read root hierarchy.md: %w", err)
	}

	Info("query", "Starting query operation", map[string]string{
		"query": query,
		"cite":  fmt.Sprintf("%v", cite),
	})

	dirResp, err := identifyRelevantDirs(query, string(rootHierarchy), llm, skillContext)
	if err != nil {
		return "", nil, fmt.Errorf("dir identification failed: %w", err)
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
		return "", nil, fmt.Errorf("file identification failed: %w", err)
	}

	var filesToRead []fileWithContent

	for _, file := range fileResp.RelevantFiles {
		filePath := filepath.Join(knowledgePath, file)
		if content, err := os.ReadFile(filePath); err == nil {
			filesToRead = append(filesToRead, fileWithContent{path: file, content: string(content)})
		}
	}

	if len(filesToRead) == 0 {
		suggestion := suggestNearestTopics(query, string(rootHierarchy), llm, skillContext)
		answer := fmt.Sprintf("I don't have knowledge on '%s' yet.", query)
		if suggestion != "" {
			answer += fmt.Sprintf("\n\nHowever, I have related content on: %s", suggestion)
		}
		answer += "\n\nTo add this knowledge, run:\n  secondmem ingest \"your content here\""
		return answer, nil, nil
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

	var allContent strings.Builder
	sources := []string{}
	for _, fc := range filesToRead {
		allContent.WriteString(fmt.Sprintf("\n--- %s ---\n%s", fc.path, fc.content))
		if cite {
			sources = append(sources, fc.path)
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

func suggestNearestTopics(query, rootHierarchy string, llm providers.LLMProvider, skillContext string) string {
	userPrompt := fmt.Sprintf(`Query: %s

Available topics:
%s

What topics might be somewhat related? List up to 3. Return JSON:
{
  "suggested_topics": ["topic1", "topic2"]
}`, query, rootHierarchy)

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return ""
	}

	type suggestionResponse struct {
		SuggestedTopics []string `json:"suggested_topics"`
	}

	result, err := ParseJSON[suggestionResponse](response)
	if err != nil {
		return ""
	}

	return strings.Join(result.SuggestedTopics, ", ")
}

func synthesizeAnswer(query, content string, llm providers.LLMProvider, skillContext string) (string, error) {
	userPrompt := fmt.Sprintf(`Query: %s

Relevant knowledge:
%s

Synthesize a Direct answer. Be concise but comprehensive. Cite specific files if relevant.`, query, content)

	return llm.Complete(skillContext, userPrompt)
}
