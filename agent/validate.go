package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"secondmem/config"
)

// Validate checks the integrity of the knowledge base
func Validate() ([]string, error) {
	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	knowledgePath := strings.Replace(cfg.Knowledge.Path, "~", os.Getenv("HOME"), 1)

	var issues []string

	// Find all hierarchy.md files
	err = filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.HasSuffix(path, "hierarchy.md") {
			issues = append(issues, validateHierarchyFile(path, knowledgePath)...)
		}
		return nil
	})

	return issues, err
}

func validateHierarchyFile(hierarchyPath, rootPath string) []string {
	var issues []string

	content, err := os.ReadFile(hierarchyPath)
	if err != nil {
		issues = append(issues, fmt.Sprintf("Cannot read %s: %v", hierarchyPath, err))
		return issues
	}

	// Regex to find markdown links: [text](link)
	linkRegex := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	matches := linkRegex.FindAllStringSubmatch(string(content), -1)

	for _, match := range matches {
		link := match[2]
		// Resolve relative link
		dir := filepath.Dir(hierarchyPath)
		targetPath := filepath.Join(dir, link)

		// Normalize path
		if strings.HasPrefix(link, "/") {
			targetPath = filepath.Join(rootPath, link)
		}

		if _, err := os.Stat(targetPath); os.IsNotExist(err) {
			issues = append(issues, fmt.Sprintf("Broken link in %s: %s -> %s", hierarchyPath, link, targetPath))
		}
	}

	return issues
}
