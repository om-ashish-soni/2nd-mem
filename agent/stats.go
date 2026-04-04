package agent

import (
	"os"
	"path/filepath"
	"strings"

	"secondmem/config"
)

// KBStats represents knowledge base statistics
type KBStats struct {
	TotalTopics    int
	TotalFiles     int
	TotalLines     int
	LastIngested   string
	LastRebalanced string
	TopicBreakdown map[string]int
}

// Stats generates statistics for the knowledge base
func Stats() (*KBStats, error) {
	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return nil, err
	}

	knowledgePath := strings.Replace(cfg.Knowledge.Path, "~", os.Getenv("HOME"), 1)

	stats := &KBStats{
		TopicBreakdown: make(map[string]int),
	}

	err = filepath.Walk(knowledgePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, _ := filepath.Rel(knowledgePath, path)
		parts := strings.Split(relPath, string(filepath.Separator))

		if info.IsDir() && len(parts) == 1 && parts[0] != "." {
			stats.TotalTopics++
		}

		if strings.HasSuffix(path, ".md") && !strings.Contains(path, "hierarchy.md") {
			stats.TotalFiles++
			lines := countLines(path)
			stats.TotalLines += lines

			// Topic from directory
			dir := filepath.Dir(path)
			relDir, _ := filepath.Rel(knowledgePath, dir)
			if relDir != "." {
				topic := strings.Split(relDir, string(filepath.Separator))[0]
				stats.TopicBreakdown[topic]++
			}
		}

		return nil
	})

	// Read last dates from root hierarchy.md
	rootHierarchy := filepath.Join(knowledgePath, "hierarchy.md")
	if content, err := os.ReadFile(rootHierarchy); err == nil {
		lines := strings.Split(string(content), "\n")
		for _, line := range lines {
			if strings.Contains(line, "Last ingested:") {
				stats.LastIngested = strings.TrimSpace(strings.Split(line, ":")[1])
			}
			if strings.Contains(line, "Last rebalanced:") {
				stats.LastRebalanced = strings.TrimSpace(strings.Split(line, ":")[1])
			}
		}
	}

	return stats, err
}

func countLines(filename string) int {
	data, err := os.ReadFile(filename)
	if err != nil {
		return 0
	}
	return strings.Count(string(data), "\n") + 1
}
