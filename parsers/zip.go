package parsers

import (
	"archive/zip"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// ParseZIP extracts text from .txt files in a ZIP archive
func ParseZIP(filePath string) ([]string, error) {
	reader, err := zip.OpenReader(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open ZIP: %w", err)
	}
	defer reader.Close()

	var texts []string
	for _, file := range reader.File {
		if strings.HasSuffix(strings.ToLower(file.Name), ".txt") {
			rc, err := file.Open()
			if err != nil {
				continue
			}

			content, err := io.ReadAll(rc)
			rc.Close()
			if err != nil {
				continue
			}

			texts = append(texts, string(content))
		}
	}

	return texts, nil
}

// IngestZIP ingests all .txt files from ZIP
func IngestZIP(filePath string, ingestFunc func(string, string) error) error {
	texts, err := ParseZIP(filePath)
	if err != nil {
		return err
	}

	baseName := strings.TrimSuffix(filepath.Base(filePath), ".zip")
	for i, text := range texts {
		sourceType := fmt.Sprintf("zip:%s:%d", baseName, i+1)
		if err := ingestFunc(text, sourceType); err != nil {
			return err
		}
	}

	return nil
}
