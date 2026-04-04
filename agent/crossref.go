package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"secondmem/providers"
)

// RelatedFile represents a cross-reference target
type RelatedFile struct {
	Path        string `json:"path"`
	Description string `json:"description"`
}

// IdentifyRelatedFiles uses LLM to find semantically related files in the KB
func IdentifyRelatedFiles(content string, knowledgePath string, llm providers.LLMProvider) ([]RelatedFile, error) {
	skillContext := BuildSystemPrompt("CROSS-REFERENCE")

	allFiles, err := listAllKBFiles(knowledgePath)
	if err != nil {
		return nil, fmt.Errorf("failed to list KB files: %w", err)
	}

	if len(allFiles) == 0 {
		return []RelatedFile{}, nil
	}

	fileList := strings.Join(allFiles, "\n")

	userPrompt := fmt.Sprintf(`New content being ingested:
%s

Existing files in knowledge base:
%s

Identify up to 5 most semantically related files. Return JSON:
{
  "related_files": [
    {"path": "relative/path.md", "description": "why related"}
  ]
}`, content[:min(len(content), 3000)], fileList)

	response, err := llm.Complete(skillContext, userPrompt)
	if err != nil {
		return nil, fmt.Errorf("LLM cross-reference identification failed: %w", err)
	}

	type relatedResponse struct {
		RelatedFiles []RelatedFile `json:"related_files"`
	}

	result, err := ParseJSON[relatedResponse](response)
	if err != nil {
		return []RelatedFile{}, nil
	}

	return result.RelatedFiles, nil
}

// AddCrossReferences adds bidirectional cross-references to files
func AddCrossReferences(filePath string, relatedFiles []RelatedFile, knowledgePath string) error {
	if len(relatedFiles) == 0 {
		return nil
	}

	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	contentStr := string(content)

	if !strings.Contains(contentStr, "## Related") {
		contentStr += "\n\n## Related\n"
	}

	relatedSection := "\n## Related\n"
	for _, rf := range relatedFiles {
		relPath, err := filepath.Rel(filepath.Dir(filePath), filepath.Join(knowledgePath, rf.Path))
		if err != nil {
			relPath = rf.Path
		}
		relatedSection += fmt.Sprintf("- [%s](%s) — %s\n", filepath.Base(rf.Path), relPath, rf.Description)
	}

	contentStr = regexp.MustCompile(`(?s)## Related\n.*`).ReplaceAllString(contentStr, relatedSection)

	if err := os.WriteFile(filePath, []byte(contentStr), 0644); err != nil {
		return fmt.Errorf("failed to write cross-references: %w", err)
	}

	for _, rf := range relatedFiles {
		targetPath := filepath.Join(knowledgePath, rf.Path)
		if _, err := os.Stat(targetPath); err != nil {
			continue
		}

		targetContent, err := os.ReadFile(targetPath)
		if err != nil {
			continue
		}

		targetStr := string(targetContent)
		if !strings.Contains(targetStr, "## Related") {
			targetStr += "\n\n## Related\n"
		}

		relPath, err := filepath.Rel(filepath.Dir(targetPath), filePath)
		if err != nil {
			relPath = filePath
		}

		backRef := fmt.Sprintf("- [%s](%s) — Cross-reference\n", filepath.Base(filePath), relPath)

		if !strings.Contains(targetStr, filepath.Base(filePath)) {
			targetStr = regexp.MustCompile(`(?s)## Related\n.*`).ReplaceAllString(targetStr, "\n## Related\n"+backRef)
			if err := os.WriteFile(targetPath, []byte(targetStr), 0644); err != nil {
				continue
			}
		}
	}

	return nil
}

// UpdateCrossReferences finds all files referencing oldPath and updates them to newPath
func UpdateCrossReferences(oldPath, newPath, knowledgePath string) error {
	var filesToUpdate []string

	err := filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasSuffix(path, ".md") {
			content, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			if strings.Contains(string(content), oldPath) || strings.Contains(string(content), filepath.Base(oldPath)) {
				filesToUpdate = append(filesToUpdate, path)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}

	for _, file := range filesToUpdate {
		content, err := os.ReadFile(file)
		if err != nil {
			continue
		}

		contentStr := string(content)
		contentStr = strings.ReplaceAll(contentStr, oldPath, newPath)
		contentStr = strings.ReplaceAll(contentStr, filepath.Base(oldPath), filepath.Base(newPath))

		if err := os.WriteFile(file, []byte(contentStr), 0644); err != nil {
			continue
		}
	}

	return nil
}

func listAllKBFiles(knowledgePath string) ([]string, error) {
	var files []string
	err := filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasSuffix(path, ".md") && !strings.HasSuffix(path, "hierarchy.md") {
			rel, err := filepath.Rel(knowledgePath, path)
			if err == nil {
				files = append(files, rel)
			}
		}
		return nil
	})
	return files, err
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
