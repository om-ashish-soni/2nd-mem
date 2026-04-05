package graph

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// RebuildStats holds statistics from a graph rebuild operation
type RebuildStats struct {
	Nodes        int
	Edges        int
	Directories  int
	FilesScanned int
}

// RebuildFromMetadata rebuilds the graph from pre-extracted metadata.
// This is the data-layer rebuild — the caller is responsible for metadata extraction.
func RebuildFromMetadata(graphPath string, knowledgePath string, metadata map[string]*NodeMetadata) (*RebuildStats, error) {
	Remove(graphPath)

	g, err := Open(graphPath)
	if err != nil {
		return nil, fmt.Errorf("open new graph.db: %w", err)
	}
	defer g.Close()

	stats := &RebuildStats{}
	stats.FilesScanned = len(metadata)

	var errs []error // Collect all errors

	for relPath, meta := range metadata {
		lineCount := 0
		fullPath := filepath.Join(knowledgePath, relPath)
		if content, err := os.ReadFile(fullPath); err == nil {
			lineCount = len(strings.Split(string(content), "\n"))
		}

		sourceType := detectSourceType(relPath)

		if err := g.UpsertNode(meta, relPath, sourceType, lineCount); err != nil {
			errs = append(errs, fmt.Errorf("upsert %s: %w", relPath, err))
			continue
		}
		stats.Nodes++

		dir := filepath.Dir(relPath)
		if dir != "." {
			if err := g.EnsureDirectory(dir); err != nil {
				errs = append(errs, fmt.Errorf("ensure directory %s: %w", dir, err))
				continue
			}
			if err := g.CreateParentEdge(relPath, dir); err != nil {
				errs = append(errs, fmt.Errorf("create parent edge %s -> %s: %w", relPath, dir, err))
				continue
			}
		}

		if err := g.DetectAndCreateEdges(relPath, meta.Keywords); err != nil {
			errs = append(errs, fmt.Errorf("detect edges %s: %w", relPath, err))
			continue
		}

		if err := g.BubbleUpDirectoryUpdate(relPath); err != nil {
			errs = append(errs, fmt.Errorf("bubble up directory %s: %w", relPath, err))
			continue
		}
	}

	g.db.QueryRow(`SELECT COUNT(*) FROM edges`).Scan(&stats.Edges)
	g.db.QueryRow(`SELECT COUNT(*) FROM directories`).Scan(&stats.Directories)

	// Return error if ANY operation failed
	if len(errs) > 0 {
		return stats, fmt.Errorf("rebuild encountered %d errors (first: %v)", len(errs), errs[0])
	}

	return stats, nil
}

// ListMDFiles returns all .md knowledge files (excluding hierarchy.md) as relative paths
func ListMDFiles(knowledgePath string) ([]string, error) {
	var files []string
	err := filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if !info.IsDir() && strings.HasSuffix(path, ".md") {
			rel, _ := filepath.Rel(knowledgePath, path)
			if !strings.HasSuffix(rel, "hierarchy.md") {
				files = append(files, rel)
			}
		}
		return nil
	})
	return files, err
}

// detectSourceType infers the source type from the file path
func detectSourceType(filePath string) string {
	name := strings.ToLower(filepath.Base(filePath))
	switch {
	case strings.Contains(name, "tweet"):
		return "tweet"
	case strings.Contains(name, "blog") || strings.Contains(name, "article"):
		return "blog"
	case strings.Contains(name, "note") || strings.Contains(name, "summary"):
		return "note"
	case strings.Contains(name, "repo") || strings.Contains(name, "code"):
		return "repo"
	default:
		return "direct"
	}
}
