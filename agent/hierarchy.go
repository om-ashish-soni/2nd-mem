package agent

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// Hierarchy represents a parsed hierarchy.md file
type Hierarchy struct {
	Name        string
	Overview    string
	Files       []HierarchyEntry
	Subfolders  []HierarchyEntry
	KeyConcepts string
	CrossRefs   []HierarchyEntry
	LastUpdated string
	RawContent  string
}

// HierarchyEntry represents a single entry in a hierarchy
type HierarchyEntry struct {
	Name        string
	Path        string
	Description string
}

// CreateHierarchyTemplate generates a valid hierarchy.md template
func CreateHierarchyTemplate(name, overview string) string {
	return fmt.Sprintf(`# %s

## Overview
%s

## Files

## Subfolders

## Key Concepts Covered

## Cross-References

## Last Updated
%s
`, name, overview, Now())
}

// ParseHierarchy parses a hierarchy.md file into a structured format
func ParseHierarchy(content string) *Hierarchy {
	h := &Hierarchy{
		RawContent: content,
	}

	if title := extractSection(content, "# "); title != "" {
		h.Name = strings.TrimSpace(title)
	}

	if overview := extractSection(content, "## Overview"); overview != "" {
		h.Overview = strings.TrimSpace(overview)
	}

	h.Files = extractEntries(content, "## Files")
	h.Subfolders = extractEntries(content, "## Subfolders")

	if concepts := extractSection(content, "## Key Concepts Covered"); concepts != "" {
		h.KeyConcepts = strings.TrimSpace(concepts)
	}

	h.CrossRefs = extractEntries(content, "## Cross-References")

	if updated := extractSection(content, "## Last Updated"); updated != "" {
		h.LastUpdated = strings.TrimSpace(updated)
	}

	return h
}

// UpdateHierarchyFile updates a hierarchy.md with new entries
func UpdateHierarchyFile(hierarchyPath string, addFile *HierarchyEntry, addSubfolder *HierarchyEntry) error {
	content, err := os.ReadFile(hierarchyPath)
	if err != nil {
		return fmt.Errorf("failed to read hierarchy: %w", err)
	}

	contentStr := string(content)

	if addFile != nil {
		entry := fmt.Sprintf("- [%s](%s) — %s", addFile.Name, addFile.Path, addFile.Description)
		if !strings.Contains(contentStr, addFile.Name) {
			contentStr = insertBeforeSection(contentStr, "## Subfolders", "## Files\n"+entry+"\n")
		}
	}

	if addSubfolder != nil {
		entry := fmt.Sprintf("- [%s](%s) — %s", addSubfolder.Name, addSubfolder.Path, addSubfolder.Description)
		if !strings.Contains(contentStr, addSubfolder.Name) {
			contentStr = insertBeforeSection(contentStr, "## Key Concepts Covered", "## Subfolders\n"+entry+"\n")
		}
	}

	contentStr = updateLastUpdated(contentStr)

	return os.WriteFile(hierarchyPath, []byte(contentStr), 0644)
}

// AddFileToHierarchy adds a file entry to the hierarchy
func AddFileToHierarchy(hierarchyPath, filename, description string) error {
	content, err := os.ReadFile(hierarchyPath)
	if err != nil {
		return err
	}

	contentStr := string(content)
	entry := fmt.Sprintf("- [%s](%s) — %s", filename, filename, description)

	if strings.Contains(contentStr, filename) {
		return nil
	}

	contentStr = insertBeforeSection(contentStr, "## Subfolders", "## Files\n"+entry+"\n")
	contentStr = updateLastUpdated(contentStr)

	return os.WriteFile(hierarchyPath, []byte(contentStr), 0644)
}

// AddSubfolderToHierarchy adds a subfolder entry to the hierarchy
func AddSubfolderToHierarchy(hierarchyPath, folderName, description string) error {
	content, err := os.ReadFile(hierarchyPath)
	if err != nil {
		return err
	}

	contentStr := string(content)
	entry := fmt.Sprintf("- [%s/](%s/) — %s", folderName, folderName, description)

	if strings.Contains(contentStr, folderName) {
		return nil
	}

	contentStr = insertBeforeSection(contentStr, "## Key Concepts Covered", "## Subfolders\n"+entry+"\n")
	contentStr = updateLastUpdated(contentStr)

	return os.WriteFile(hierarchyPath, []byte(contentStr), 0644)
}

// ValidateHierarchyLinks checks all links in a hierarchy file are valid
func ValidateHierarchyLinks(hierarchyPath, rootPath string) []string {
	var issues []string

	content, err := os.ReadFile(hierarchyPath)
	if err != nil {
		return append(issues, fmt.Sprintf("Cannot read %s: %v", hierarchyPath, err))
	}

	linkRegex := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	matches := linkRegex.FindAllStringSubmatch(string(content), -1)

	for _, match := range matches {
		link := match[2]
		dir := filepath.Dir(hierarchyPath)
		targetPath := filepath.Join(dir, link)

		if strings.HasPrefix(link, "/") {
			targetPath = filepath.Join(rootPath, link)
		}

		if _, err := os.Stat(targetPath); os.IsNotExist(err) {
			issues = append(issues, fmt.Sprintf("Broken link in %s: %s -> %s", hierarchyPath, link, targetPath))
		}
	}

	return issues
}

func extractSection(content, header string) string {
	scanner := bufio.NewScanner(strings.NewReader(content))
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	inSection := false
	var result strings.Builder

	for _, line := range lines {
		if strings.HasPrefix(line, header) && !strings.HasPrefix(line, header+"#") {
			inSection = true
			continue
		}
		if inSection {
			if strings.HasPrefix(line, "## ") || strings.HasPrefix(line, "# ") {
				break
			}
			result.WriteString(line + "\n")
		}
	}

	return result.String()
}

func extractEntries(content, section string) []HierarchyEntry {
	sectionContent := extractSection(content, section)
	if sectionContent == "" {
		return nil
	}

	var entries []HierarchyEntry
	linkRegex := regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)\s*[-—–]?\s*(.*)`)
	scanner := bufio.NewScanner(strings.NewReader(sectionContent))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "- ") {
			continue
		}

		matches := linkRegex.FindStringSubmatch(line)
		if len(matches) >= 3 {
			entries = append(entries, HierarchyEntry{
				Name:        matches[1],
				Path:        matches[2],
				Description: strings.TrimSpace(matches[3]),
			})
		}
	}

	return entries
}

func insertBeforeSection(content, section, insertion string) string {
	idx := strings.Index(content, section)
	if idx == -1 {
		return content + "\n" + insertion
	}
	return content[:idx] + insertion + "\n" + content[idx:]
}

func updateLastUpdated(content string) string {
	updated := regexp.MustCompile(`(?m)^## Last Updated\n.*$`).ReplaceAllString(content, fmt.Sprintf("## Last Updated\n%s", Now()))
	if updated == content {
		return content + fmt.Sprintf("\n## Last Updated\n%s\n", Now())
	}
	return updated
}
