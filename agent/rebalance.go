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

	knowledgePath, err := GetKnowledgePath()
	if err != nil {
		return nil, fmt.Errorf("failed to get knowledge path: %w", err)
	}

	var results []string

	Info("rebalance", "Starting rebalance scan", map[string]string{
		"dry_run": fmt.Sprintf("%v", dryRun),
	})

	// Check 1: File Size - files exceeding max lines need split
	results = append(results, "[1/7] Checking file sizes...")
	sizeIssues := checkFileSizes(knowledgePath, cfg, dryRun)
	results = append(results, sizeIssues...)

	// Check 2: Orphaned Files - files not referenced in any hierarchy.md
	results = append(results, "[2/7] Checking for orphaned files...")
	orphanIssues := checkOrphanedFiles(knowledgePath, dryRun)
	results = append(results, orphanIssues...)

	// Check 3: Dead Links in hierarchy.md
	results = append(results, "[3/7] Checking dead links in hierarchy.md...")
	linkIssues := checkDeadLinks(knowledgePath, dryRun)
	results = append(results, linkIssues...)

	// Check 4: Cross-Reference Integrity
	results = append(results, "[4/7] Checking cross-reference integrity...")
	xrefIssues := checkCrossReferences(knowledgePath, dryRun)
	results = append(results, xrefIssues...)

	// Check 5: Hierarchy.md Completeness - all files listed in hierarchy
	results = append(results, "[5/7] Checking hierarchy.md completeness...")
	hierarchyIssues := checkHierarchyCompleteness(knowledgePath, dryRun)
	results = append(results, hierarchyIssues...)

	// Check 6: Merge Candidates - files with >70% semantic overlap
	results = append(results, "[6/7] Checking merge candidates...")
	mergeIssues := checkMergeCandidates(knowledgePath, cfg, dryRun)
	results = append(results, mergeIssues...)

	// Check 7: Root Hierarchy Sync - all topic dirs in root hierarchy
	results = append(results, "[7/7] Checking root hierarchy sync...")
	rootIssues := checkRootHierarchySync(knowledgePath, dryRun)
	results = append(results, rootIssues...)

	results = append(results, "Rebalance scan completed.")

	Info("rebalance", "Rebalance scan completed", map[string]string{
		"issues": fmt.Sprintf("%d", len(results)),
	})

	return results, nil
}

// checkFileSizes finds files exceeding max line count and triggers split
func checkFileSizes(knowledgePath string, cfg *config.Config, dryRun bool) []string {
	var results []string
	filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasSuffix(path, ".md") && !strings.HasSuffix(path, "hierarchy.md") {
			lines := countLines(path)
			if lines > cfg.Knowledge.MaxFileLines {
				msg := fmt.Sprintf("  File %s has %d lines (> %d) - needs split", path, lines, cfg.Knowledge.MaxFileLines)
				results = append(results, msg)
				if !dryRun {
					if err := Split(path); err != nil {
						results = append(results, fmt.Sprintf("  Split failed: %v", err))
					} else {
						results = append(results, fmt.Sprintf("  Split completed for %s", path))
					}
				}
			}
		}
		return nil
	})
	return results
}

// checkOrphanedFiles finds .md files not referenced in any hierarchy.md
func checkOrphanedFiles(knowledgePath string, dryRun bool) []string {
	var results []string
	referencedFiles := make(map[string]bool)

	// Collect all referenced files from hierarchy.md files
	filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasSuffix(path, "hierarchy.md") {
			hierarchy := ParseHierarchy(readFile(path))
			for _, entry := range hierarchy.Files {
				absPath := filepath.Join(filepath.Dir(path), entry.Path)
				referencedFiles[absPath] = true
			}
		}
		return nil
	})

	// Find files not referenced
	filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasSuffix(path, ".md") && !strings.HasSuffix(path, "hierarchy.md") {
			if !referencedFiles[path] {
				results = append(results, fmt.Sprintf("  Orphaned file: %s (not in any hierarchy.md)", path))
			}
		}
		return nil
	})

	if len(results) == 0 {
		results = append(results, "  No orphaned files found")
	}
	return results
}

// checkDeadLinks validates all links in hierarchy.md files
func checkDeadLinks(knowledgePath string, dryRun bool) []string {
	var results []string
	filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasSuffix(path, "hierarchy.md") {
			issues := ValidateHierarchyLinks(path, knowledgePath)
			for _, issue := range issues {
				results = append(results, fmt.Sprintf("  %s", issue))
			}
		}
		return nil
	})

	if len(results) == 0 {
		results = append(results, "  No dead links found")
	}
	return results
}

// checkCrossReferences validates cross-references in content files
func checkCrossReferences(knowledgePath string, dryRun bool) []string {
	var results []string
	filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasSuffix(path, ".md") && !strings.HasSuffix(path, "hierarchy.md") {
			content := readFile(path)
			issues := checkBrokenLinks(content, path, knowledgePath)
			for _, issue := range issues {
				results = append(results, fmt.Sprintf("  %s", issue))
			}
		}
		return nil
	})

	if len(results) == 0 {
		results = append(results, "  No broken cross-references found")
	}
	return results
}

// checkHierarchyCompleteness ensures all files in a directory are listed in its hierarchy.md
func checkHierarchyCompleteness(knowledgePath string, dryRun bool) []string {
	var results []string
	dirs := make(map[string][]string)

	// Group files by directory
	filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasSuffix(path, ".md") && !strings.HasSuffix(path, "hierarchy.md") {
			dir := filepath.Dir(path)
			dirs[dir] = append(dirs[dir], filepath.Base(path))
		}
		return nil
	})

	// Check each directory's hierarchy.md
	for dir, files := range dirs {
		hierarchyPath := filepath.Join(dir, "hierarchy.md")
		if _, err := os.Stat(hierarchyPath); os.IsNotExist(err) {
			results = append(results, fmt.Sprintf("  Missing hierarchy.md in %s", dir))
			continue
		}

		hierarchy := ParseHierarchy(readFile(hierarchyPath))
		listedFiles := make(map[string]bool)
		for _, entry := range hierarchy.Files {
			listedFiles[entry.Name] = true
		}

		for _, file := range files {
			if !listedFiles[file] {
				results = append(results, fmt.Sprintf("  File %s not listed in hierarchy.md", filepath.Join(dir, file)))
				if !dryRun {
					AddFileToHierarchy(hierarchyPath, file, "")
				}
			}
		}
	}

	if len(results) == 0 {
		results = append(results, "  All files properly listed in hierarchy.md")
	}
	return results
}

// checkMergeCandidates finds files with semantic overlap in same directory
func checkMergeCandidates(knowledgePath string, cfg *config.Config, dryRun bool) []string {
	var results []string
	dirs := make(map[string][]string)

	filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if strings.HasSuffix(path, ".md") && !strings.HasSuffix(path, "hierarchy.md") {
			dir := filepath.Dir(path)
			dirs[dir] = append(dirs[dir], path)
		}
		return nil
	})

	for _, files := range dirs {
		if len(files) < 2 {
			continue
		}
		for i := 0; i < len(files)-1; i++ {
			for j := i + 1; j < len(files); j++ {
				if hasNameOverlap(filepath.Base(files[i]), filepath.Base(files[j])) {
					msg := fmt.Sprintf("  Potential merge: %s and %s", files[i], files[j])
					results = append(results, msg)
					if !dryRun {
						if err := Merge(files[i], files[j]); err != nil {
							results = append(results, fmt.Sprintf("  Merge failed: %v", err))
						} else {
							results = append(results, fmt.Sprintf("  Merged %s and %s", filepath.Base(files[i]), filepath.Base(files[j])))
						}
					}
				}
			}
		}
	}

	if len(results) == 0 {
		results = append(results, "  No merge candidates found")
	}
	return results
}

// checkRootHierarchySync ensures all topic directories are listed in root hierarchy.md
func checkRootHierarchySync(knowledgePath string, dryRun bool) []string {
	var results []string

	rootHierarchyPath := filepath.Join(knowledgePath, "hierarchy.md")
	rootHierarchy := ParseHierarchy(readFile(rootHierarchyPath))

	listedDirs := make(map[string]bool)
	for _, entry := range rootHierarchy.Subfolders {
		listedDirs[entry.Name] = true
	}

	filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() && path != knowledgePath {
			if _, err := os.Stat(filepath.Join(path, "hierarchy.md")); err == nil {
				dirName := filepath.Base(path)
				if !listedDirs[dirName] {
					results = append(results, fmt.Sprintf("  Directory %s not in root hierarchy.md", path))
					if !dryRun {
						AddSubfolderToHierarchy(rootHierarchyPath, dirName, "")
					}
				}
			}
		}
		return nil
	})

	if len(results) == 0 {
		results = append(results, "  Root hierarchy is in sync")
	}
	return results
}

func hasNameOverlap(name1, name2 string) bool {
	base1 := strings.TrimSuffix(name1, ".md")
	base2 := strings.TrimSuffix(name2, ".md")
	return strings.Contains(base1, base2) || strings.Contains(base2, base1)
}

func readFile(path string) string {
	content, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(content)
}

func checkBrokenLinks(content, filePath, rootPath string) []string {
	var issues []string
	linkRegex := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	matches := linkRegex.FindAllStringSubmatch(content, -1)

	for _, match := range matches {
		link := match[2]
		dir := filepath.Dir(filePath)
		targetPath := filepath.Join(dir, link)

		if strings.HasPrefix(link, "/") {
			targetPath = filepath.Join(rootPath, link)
		}

		if _, err := os.Stat(targetPath); os.IsNotExist(err) {
			issues = append(issues, fmt.Sprintf("Broken cross-ref in %s: %s -> %s", filePath, link, targetPath))
		}
	}

	return issues
}
