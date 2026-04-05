package graph

import (
	"encoding/json"
	"fmt"
	"strings"

	"secondmem/providers"
)

// NodeMetadata holds extracted metadata for a knowledge file
type NodeMetadata struct {
	Title    string   `json:"title"`
	Summary  string   `json:"summary"`
	Keywords []string `json:"keywords"`
	Tags     []string `json:"tags"`
}

// ExtractMetadata calls the LLM to extract structured metadata from content
func ExtractMetadata(provider providers.LLMProvider, content string) (*NodeMetadata, error) {
	const maxRetries = 3

	systemPrompt := `You extract metadata from knowledge documents for a search index.
Return ONLY a JSON object with exactly these fields, nothing else.
No markdown, no explanation, just raw JSON.`

	userPrompt := fmt.Sprintf(`Extract metadata from this knowledge document.

Rules:
- title: 5 words max, describes the content precisely
- summary: 2-3 sentences capturing the main insight or content
- keywords: 10-15 specific terms, names, concepts, technologies (be specific — "cursor", "vscode", "ai-ide" not just "tool")
- tags: 3-5 broad category tags matching a taxonomy like: startups, engineering, ai-ml, productivity, research

Document:
%s`, truncateForMetadata(content, 4000))

	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		resp, err := provider.Complete(systemPrompt, userPrompt)
		if err != nil {
			lastErr = fmt.Errorf("LLM call failed: %w", err)
			continue
		}

		meta, err := parseMetadataJSON(resp)
		if err != nil {
			lastErr = fmt.Errorf("parse failed (attempt %d/%d): %w", attempt+1, maxRetries, err)
			continue
		}

		if err := validateMetadata(meta); err != nil {
			lastErr = fmt.Errorf("validation failed (attempt %d/%d): %w", attempt+1, maxRetries, err)
			continue
		}

		return meta, nil
	}

	return nil, fmt.Errorf("metadata extraction failed after %d retries: %w", maxRetries, lastErr)
}

func parseMetadataJSON(resp string) (*NodeMetadata, error) {
	cleaned := extractJSONBlock(resp)
	if cleaned == "" {
		return nil, fmt.Errorf("no JSON found in response")
	}

	var meta NodeMetadata
	if err := json.Unmarshal([]byte(cleaned), &meta); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}
	return &meta, nil
}

// extractJSONBlock strips markdown code fences and extracts the JSON object
func extractJSONBlock(response string) string {
	response = strings.TrimSpace(response)

	if idx := strings.Index(response, "```"); idx != -1 {
		startIdx := idx + 3
		if newlineIdx := strings.Index(response[startIdx:], "\n"); newlineIdx != -1 {
			startIdx = startIdx + newlineIdx + 1
		}
		endIdx := strings.Index(response[startIdx:], "```")
		if endIdx != -1 {
			return strings.TrimSpace(response[startIdx : startIdx+endIdx])
		}
	}

	if idx := strings.Index(response, "{"); idx != -1 {
		depth := 0
		for i := idx; i < len(response); i++ {
			switch response[i] {
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					return response[idx : i+1]
				}
			}
		}
	}

	return response
}

func validateMetadata(meta *NodeMetadata) error {
	var missing []string

	if strings.TrimSpace(meta.Title) == "" {
		missing = append(missing, "title")
	}
	if strings.TrimSpace(meta.Summary) == "" {
		missing = append(missing, "summary")
	}
	if len(meta.Keywords) == 0 {
		missing = append(missing, "keywords")
	}
	if len(meta.Tags) == 0 {
		missing = append(missing, "tags")
	}

	if len(missing) > 0 {
		return fmt.Errorf("missing required fields: %s", strings.Join(missing, ", "))
	}

	if len(strings.Fields(meta.Title)) > 5 {
		return fmt.Errorf("title exceeds 5 words: %q", meta.Title)
	}

	return nil
}

// truncateForMetadata truncates content to maxWords while preserving meaning
func truncateForMetadata(content string, maxWords int) string {
	words := strings.Fields(content)
	if len(words) <= maxWords {
		return content
	}
	truncated := strings.Join(words[:maxWords], " ")
	return truncated + "\n... (truncated)"
}

// KeywordsJSON serializes keywords to a JSON string for SQLite storage
func KeywordsJSON(keywords []string) (string, error) {
	b, err := json.Marshal(keywords)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// TagsJSON serializes tags to a JSON string for SQLite storage
func TagsJSON(tags []string) (string, error) {
	b, err := json.Marshal(tags)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
