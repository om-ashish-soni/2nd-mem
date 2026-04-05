package graph

import (
	"bytes"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RegenerateHierarchy generates a hierarchy.md file for the given directory from SQLite data
func (g *Graph) RegenerateHierarchy(dirPath string, knowledgeRoot string) error {
	content, err := g.renderHierarchy(dirPath)
	if err != nil {
		return fmt.Errorf("render hierarchy: %w", err)
	}

	hierarchyPath := hierarchyMDPath(dirPath, knowledgeRoot)
	dir := filepath.Dir(hierarchyPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create directory %s: %w", dir, err)
	}

	return os.WriteFile(hierarchyPath, []byte(content), 0644)
}

// RegenerateAllHierarchies regenerates hierarchy.md for all directories in the knowledge base
func (g *Graph) RegenerateAllHierarchies(knowledgeRoot string) error {
	dirs, err := g.AllDirectories()
	if err != nil {
		return fmt.Errorf("list directories: %w", err)
	}

	// Always regenerate root
	if err := g.RegenerateHierarchy("", knowledgeRoot); err != nil {
		return fmt.Errorf("regenerate root hierarchy: %w", err)
	}

	for _, dir := range dirs {
		if err := g.RegenerateHierarchy(dir, knowledgeRoot); err != nil {
			return fmt.Errorf("regenerate %s hierarchy: %w", dir, err)
		}
	}

	return nil
}

// AllDirectories returns all directory IDs from the directories table
func (g *Graph) AllDirectories() ([]string, error) {
	rows, err := g.db.Query(`SELECT id FROM directories ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dirs []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan directory: %w", err)
		}
		dirs = append(dirs, id)
	}
	return dirs, nil
}

// renderHierarchy builds the markdown content for a hierarchy.md file
func (g *Graph) renderHierarchy(dirPath string) (string, error) {
	var buf bytes.Buffer

	// Directory info
	dirName := "Root"
	dirSummary := ""
	keyConcepts := []string{}
	var updatedAt sql.NullString
	var fileCount int

	if dirPath != "" {
		var kcJSON sql.NullString
		err := g.db.QueryRow(`
			SELECT name, summary, key_concepts, file_count, updated_at
			FROM directories WHERE id = ?
		`, dirPath).Scan(&dirName, &dirSummary, &kcJSON, &fileCount, &updatedAt)
		if err != nil {
			dirName = filepath.Base(dirPath)
		}
		if kcJSON.Valid {
			parseJSONString(kcJSON.String, &keyConcepts)
		}
	} else {
		var kcJSON sql.NullString
		err := g.db.QueryRow(`
			SELECT name, summary, key_concepts, file_count, updated_at
			FROM directories WHERE id = ''
		`).Scan(&dirName, &dirSummary, &kcJSON, &fileCount, &updatedAt)
		if err != nil {
			dirName = "Root"
		}
		if kcJSON.Valid {
			parseJSONString(kcJSON.String, &keyConcepts)
		}
	}

	// Header
	buf.WriteString(fmt.Sprintf("# Hierarchy: %s\n\n", dirName))
	buf.WriteString("> Auto-generated from knowledge graph. Do not edit manually.\n")
	if updatedAt.Valid && updatedAt.String != "" {
		buf.WriteString(fmt.Sprintf("> Last updated: %s\n\n", updatedAt.String))
	} else {
		buf.WriteString("\n")
	}

	// Overview
	if dirSummary != "" {
		buf.WriteString(fmt.Sprintf("## Overview\n%s\n\n", dirSummary))
	}

	// Key Concepts
	if len(keyConcepts) > 0 {
		display := keyConcepts
		if len(display) > 10 {
			display = display[:10]
		}
		buf.WriteString(fmt.Sprintf("## Key Concepts\n%s\n\n", strings.Join(display, ", ")))
	}

	// Direct child files
	files, err := g.directChildFiles(dirPath)
	if err != nil {
		return "", fmt.Errorf("get child files: %w", err)
	}

	buf.WriteString(fmt.Sprintf("## Files (%d)\n", len(files)))
	if len(files) == 0 {
		buf.WriteString("\n")
	} else {
		for _, f := range files {
			summary := truncateSummary(f.Summary, 120)
			buf.WriteString(fmt.Sprintf("- [%s](%s) — %s\n", f.Title, filepath.Base(f.FilePath), summary))
		}
		buf.WriteString("\n")
	}

	// Child subdirectories
	subdirs, err := g.childDirectories(dirPath)
	if err != nil {
		return "", fmt.Errorf("get child directories: %w", err)
	}

	buf.WriteString(fmt.Sprintf("## Subdirectories (%d)\n", len(subdirs)))
	if len(subdirs) == 0 {
		buf.WriteString("\n")
	} else {
		for _, sd := range subdirs {
			buf.WriteString(fmt.Sprintf("- [%s/](%s/hierarchy.md) — %s\n", sd.Name, sd.Name, truncateSummary(sd.Summary, 100)))
			if len(sd.KeyConcepts) > 0 {
				display := sd.KeyConcepts
				if len(display) > 5 {
					display = display[:5]
				}
				buf.WriteString(fmt.Sprintf("  Key concepts: %s\n", strings.Join(display, ", ")))
			}
		}
		buf.WriteString("\n")
	}

	// Cross-references
	crossRefs, err := g.crossReferences(dirPath)
	if err != nil {
		return "", fmt.Errorf("get cross references: %w", err)
	}

	if len(crossRefs) > 0 {
		buf.WriteString("## Cross-References\n")
		for _, ref := range crossRefs {
			buf.WriteString(fmt.Sprintf("- [see also: %s](../%s)\n", ref.Title, ref.FilePath))
		}
		buf.WriteString("\n")
	}

	// Stats
	buf.WriteString(fmt.Sprintf("## Stats\nFiles: %d | Last updated: %s\n", fileCount, updatedAt.String))

	return buf.String(), nil
}

type fileInfo struct {
	FilePath string
	Title    string
	Summary  string
}

type dirInfo struct {
	Name        string
	Summary     string
	KeyConcepts []string
}

// directChildFiles returns files directly in the given directory (not recursive)
func (g *Graph) directChildFiles(dirPath string) ([]fileInfo, error) {
	var pattern string
	if dirPath == "" {
		// Root: files with no "/" in their path
		pattern = "%.md"
	} else {
		pattern = dirPath + "/%.md"
	}

	rows, err := g.db.Query(`
		SELECT id, title, summary
		FROM nodes
		WHERE id LIKE ? AND node_type = 'file'
		AND id NOT LIKE '%/%/%' OR id LIKE ?
		ORDER BY title
	`, pattern, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []fileInfo
	for rows.Next() {
		var f fileInfo
		if err := rows.Scan(&f.FilePath, &f.Title, &f.Summary); err != nil {
			return nil, fmt.Errorf("scan file: %w", err)
		}
		// For root, only include files with no directory
		if dirPath == "" && strings.Contains(f.FilePath, "/") {
			continue
		}
		files = append(files, f)
	}
	return files, nil
}

// childDirectories returns direct subdirectories of the given directory
func (g *Graph) childDirectories(dirPath string) ([]dirInfo, error) {
	var rows *sql.Rows
	var err error

	if dirPath == "" {
		rows, err = g.db.Query(`
			SELECT id, name, summary, key_concepts
			FROM directories
			WHERE parent_id = '' OR parent_id IS NULL
			ORDER BY name
		`)
	} else {
		rows, err = g.db.Query(`
			SELECT id, name, summary, key_concepts
			FROM directories
			WHERE parent_id = ?
			ORDER BY name
		`, dirPath)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var dirs []dirInfo
	for rows.Next() {
		var d dirInfo
		var id string
		var summary, kcJSON sql.NullString
		if err := rows.Scan(&id, &d.Name, &summary, &kcJSON); err != nil {
			return nil, fmt.Errorf("scan dir: %w", err)
		}
		if summary.Valid {
			d.Summary = summary.String
		}
		if kcJSON.Valid {
			parseJSONString(kcJSON.String, &d.KeyConcepts)
		}
		dirs = append(dirs, d)
	}

	return dirs, nil
}

// crossReferences returns files in this directory that have edges to files in other directories
func (g *Graph) crossReferences(dirPath string) ([]fileInfo, error) {
	pattern := dirPath + "/%"
	if dirPath == "" {
		// For root, get cross-refs from top-level topic directories
		return nil, nil
	}

	rows, err := g.db.Query(`
		SELECT DISTINCT n2.id, n2.title, n2.summary
		FROM edges e
		JOIN nodes n1 ON e.source_id = n1.id
		JOIN nodes n2 ON e.target_id = n2.id
		WHERE n1.id LIKE ?
		AND n1.node_type = 'file'
		AND n2.node_type = 'file'
		AND n2.id NOT LIKE ?
		LIMIT 10
	`, pattern, pattern)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var refs []fileInfo
	for rows.Next() {
		var f fileInfo
		if err := rows.Scan(&f.FilePath, &f.Title, &f.Summary); err != nil {
			return nil, fmt.Errorf("scan cross-ref: %w", err)
		}
		refs = append(refs, f)
	}
	return refs, nil
}

func parseJSONString(s string, dst *[]string) error {
	if s == "" || s == "null" {
		return nil
	}
	// Simple JSON array parsing without importing encoding/json in this function
	// Strip brackets and split
	s = strings.TrimSpace(s)
	if len(s) < 2 {
		return nil
	}
	s = strings.TrimPrefix(s, "[")
	s = strings.TrimSuffix(s, "]")
	if s == "" {
		return nil
	}

	// Split by comma, handling quoted strings
	var items []string
	var current strings.Builder
	inQuotes := false
	for _, ch := range s {
		switch ch {
		case '"':
			inQuotes = !inQuotes
		case ',':
			if !inQuotes {
				val := strings.TrimSpace(current.String())
				val = strings.Trim(val, `"`)
				if val != "" {
					items = append(items, val)
				}
				current.Reset()
				continue
			}
			current.WriteRune(ch)
		default:
			current.WriteRune(ch)
		}
	}
	// Last item
	val := strings.TrimSpace(current.String())
	val = strings.Trim(val, `"`)
	if val != "" {
		items = append(items, val)
	}

	*dst = items
	return nil
}

func truncateSummary(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

func hierarchyMDPath(dirPath, knowledgeRoot string) string {
	if dirPath == "" {
		return filepath.Join(knowledgeRoot, "hierarchy.md")
	}
	return filepath.Join(knowledgeRoot, dirPath, "hierarchy.md")
}
