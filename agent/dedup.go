package agent

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"secondmem/providers"
)

// DuplicateResult represents a potential duplicate
type DuplicateResult struct {
	FilePath   string  `json:"file_path"`
	Similarity float64 `json:"similarity"`
	IsExact    bool    `json:"is_exact"`
}

// CheckDuplicate checks if content already exists in KB
func CheckDuplicate(content string, knowledgePath string, llm providers.LLMProvider) (*DuplicateResult, error) {
	contentHash := hashContent(content)

	exactMatch := checkExactHash(contentHash, knowledgePath)
	if exactMatch != "" {
		return &DuplicateResult{
			FilePath:   exactMatch,
			Similarity: 100.0,
			IsExact:    true,
		}, nil
	}

	return checkSemanticDuplicate(content, knowledgePath, llm)
}

func hashContent(content string) string {
	h := sha256.Sum256([]byte(content))
	return fmt.Sprintf("%x", h)
}

func checkExactHash(hash string, knowledgePath string) string {
	found := ""
	filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasSuffix(path, ".md") && !strings.HasSuffix(path, "hierarchy.md") {
			content, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			if hashContent(string(content)) == hash {
				found = path
				return filepath.SkipAll
			}
		}
		return nil
	})
	return found
}

func checkSemanticDuplicate(content string, knowledgePath string, llm providers.LLMProvider) (*DuplicateResult, error) {
	allFiles, err := listAllKBFiles(knowledgePath)
	if err != nil {
		return nil, err
	}

	if len(allFiles) == 0 {
		return nil, nil
	}

	candidateFiles := filterCandidates(content, allFiles, knowledgePath)

	if len(candidateFiles) == 0 {
		return nil, nil
	}

	for _, cf := range candidateFiles {
		fileContent, err := os.ReadFile(filepath.Join(knowledgePath, cf))
		if err != nil {
			continue
		}

		isDuplicate, similarity := checkOverlap(content, string(fileContent), llm)
		if isDuplicate {
			return &DuplicateResult{
				FilePath:   cf,
				Similarity: similarity,
				IsExact:    false,
			}, nil
		}
	}

	return nil, nil
}

func filterCandidates(content string, allFiles []string, knowledgePath string) []string {
	contentLower := strings.ToLower(content)
	words := extractKeyWords(contentLower)

	type scoredFile struct {
		path  string
		score int
	}

	var scored []scoredFile
	for _, f := range allFiles {
		fileContent, err := os.ReadFile(filepath.Join(knowledgePath, f))
		if err != nil {
			continue
		}
		fileLower := strings.ToLower(string(fileContent))

		score := 0
		for _, w := range words {
			if strings.Contains(fileLower, w) {
				score++
			}
		}

		if score > 0 {
			scored = append(scored, scoredFile{path: f, score: score})
		}
	}

	topN := 5
	if len(scored) < topN {
		topN = len(scored)
	}

	for i := 0; i < topN; i++ {
		for j := i + 1; j < len(scored); j++ {
			if scored[j].score > scored[i].score {
				scored[i], scored[j] = scored[j], scored[i]
			}
		}
	}

	var result []string
	for i := 0; i < topN; i++ {
		result = append(result, scored[i].path)
	}
	return result
}

func checkOverlap(content1, content2 string, llm providers.LLMProvider) (bool, float64) {
	skillContext := BuildSystemPrompt("DEDUPLICATION")

	userPrompt := fmt.Sprintf(`Compare these two knowledge entries for semantic overlap:

Entry 1:
%s

Entry 2:
%s

What percentage do they overlap semantically? Return JSON:
{
  "overlap_percentage": 75,
  "should_merge": true,
  "reason": "brief explanation"
}`, truncate(content1, 2000), truncate(content2, 2000))

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return false, 0
	}

	type overlapResponse struct {
		OverlapPercentage float64 `json:"overlap_percentage"`
		ShouldMerge       bool    `json:"should_merge"`
	}

	result, err := ParseJSON[overlapResponse](response)
	if err != nil {
		return false, 0
	}

	return result.ShouldMerge || result.OverlapPercentage > 70, result.OverlapPercentage
}

func extractKeyWords(content string) []string {
	stopWords := map[string]bool{
		"the": true, "a": true, "an": true, "is": true, "are": true,
		"was": true, "were": true, "be": true, "been": true, "being": true,
		"have": true, "has": true, "had": true, "do": true, "does": true,
		"did": true, "will": true, "would": true, "could": true, "should": true,
		"may": true, "might": true, "must": true, "shall": true,
		"to": true, "of": true, "in": true, "for": true, "on": true,
		"with": true, "at": true, "by": true, "from": true, "as": true,
		"into": true, "through": true, "during": true, "before": true,
		"after": true, "above": true, "below": true, "between": true,
		"and": true, "but": true, "or": true, "nor": true, "not": true,
		"so": true, "yet": true, "both": true, "either": true, "neither": true,
		"each": true, "every": true, "all": true, "any": true, "few": true,
		"more": true, "most": true, "other": true, "some": true, "such": true,
		"no": true, "only": true, "own": true, "same": true, "than": true,
		"too": true, "very": true, "just": true, "because": true, "if": true,
		"when": true, "where": true, "which": true, "while": true, "who": true,
		"whom": true, "what": true, "how": true, "this": true, "that": true,
		"these": true, "those": true, "it": true, "its": true, "about": true,
	}

	words := strings.Fields(content)
	var result []string
	seen := make(map[string]bool)

	for _, w := range words {
		w = strings.Trim(w, ".,;:!?\"'()[]{}")
		w = strings.ToLower(w)
		if len(w) > 3 && !stopWords[w] && !seen[w] {
			seen[w] = true
			result = append(result, w)
		}
	}

	if len(result) > 20 {
		result = result[:20]
	}
	return result
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
