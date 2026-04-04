package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"secondmem/config"
)

// Rebalance performs maintenance on the knowledge base
func Rebalance(dryRun bool) ([]string, error) {
	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

	knowledgePath := strings.Replace(cfg.Knowledge.Path, "~", os.Getenv("HOME"), 1)

	var results []string

	// Check 1: File Size
	results = append(results, "Checking file sizes...")
	err = filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.HasSuffix(path, ".md") && !strings.Contains(path, "hierarchy.md") {
			lines := countLines(path)
			if lines > cfg.Knowledge.MaxFileLines {
				msg := fmt.Sprintf("File %s has %d lines (> %d) - needs split", path, lines, cfg.Knowledge.MaxFileLines)
				results = append(results, msg)
				if !dryRun {
					if err := Split(path); err != nil {
						results = append(results, fmt.Sprintf("Split failed: %v", err))
					} else {
						results = append(results, fmt.Sprintf("Split completed for %s", path))
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		return results, err
	}

	// Check 3: Dead Links in hierarchy.md
	results = append(results, "Checking dead links in hierarchy.md...")
	err = filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.HasSuffix(path, "hierarchy.md") {
			issues := validateHierarchyFile(path, knowledgePath)
			results = append(results, issues...)
		}
		return nil
	})

	// Check 4: Cross-Reference Integrity
	results = append(results, "Checking cross-references...")
	err = filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if strings.HasSuffix(path, ".md") && !strings.Contains(path, "hierarchy.md") {
			content, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			issues := validateCrossRefs(string(content), path, knowledgePath)
			results = append(results, issues...)
		}
		return nil
	})

	// Check 6: Merge Candidates
	results = append(results, "Checking merge candidates...")
	// Simple: check pairs in same dir
	dirs := make(map[string][]string)
	filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if strings.HasSuffix(path, ".md") && !strings.Contains(path, "hierarchy.md") {
			dir := filepath.Dir(path)
			dirs[dir] = append(dirs[dir], path)
		}
		return nil
	})

	for _, files := range dirs {
		if len(files) >= 2 {
			for i := 0; i < len(files)-1; i++ {
				for j := i + 1; j < len(files); j++ {
					// Simple check: if names similar
					name1 := filepath.Base(files[i])
					name2 := filepath.Base(files[j])
					if strings.Contains(name1, name2) || strings.Contains(name2, name1) {
						msg := fmt.Sprintf("Potential merge: %s and %s", files[i], files[j])
						results = append(results, msg)
						if !dryRun {
							if err := Merge(files[i], files[j]); err != nil {
								results = append(results, fmt.Sprintf("Merge failed: %v", err))
							} else {
								results = append(results, fmt.Sprintf("Merged %s and %s", name1, name2))
							}
						}
					}
				}
			}
		}
	}

	results = append(results, "Rebalance scan completed.")
	return results, nil
}

func validateCrossRefs(content, filePath, rootPath string) []string {
	var issues []string

	linkRegex := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	matches := linkRegex.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		link := match[2]
		// Resolve relative link
		dir := filepath.Dir(filePath)
		targetPath := filepath.Join(dir, link)

		// Normalize path
		if strings.HasPrefix(link, "/") {
			targetPath = filepath.Join(rootPath, link)
		}

		if _, err := os.Stat(targetPath); os.IsNotExist(err) {
			issues = append(issues, fmt.Sprintf("Broken cross-ref in %s: %s -> %s", filePath, link, targetPath))
		}
	}

	return issues
}
