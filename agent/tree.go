package agent

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"secondmem/config"
)

// Tree generates an ASCII tree representation of the knowledge base
func Tree(maxDepth int) (string, error) {
	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return "", fmt.Errorf("failed to load config: %w", err)
	}

	knowledgePath := strings.Replace(cfg.Knowledge.Path, "~", os.Getenv("HOME"), 1)

	var result strings.Builder
	result.WriteString("secondmem Knowledge Base\n")

	err = buildTree(&result, knowledgePath, "", 0, maxDepth)
	return result.String(), err
}

func buildTree(result *strings.Builder, path, prefix string, depth, maxDepth int) error {
	if maxDepth > 0 && depth >= maxDepth {
		return nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		return err
	}

	for i, entry := range entries {
		isLast := i == len(entries)-1
		connector := "├── "
		nextPrefix := prefix + "│   "
		if isLast {
			connector = "└── "
			nextPrefix = prefix + "    "
		}

		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}

		result.WriteString(fmt.Sprintf("%s%s%s\n", prefix, connector, name))

		if entry.IsDir() {
			fullPath := filepath.Join(path, entry.Name())
			buildTree(result, fullPath, nextPrefix, depth+1, maxDepth)
		}
	}

	return nil
}
