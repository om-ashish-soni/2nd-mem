package agent

import (
	"os"
	"path/filepath"
	"sync"

	"secondmem/config"
)

var (
	skillContentCache string
	skillOnce         sync.Once
)

// LoadSkillContext loads the skill.md content with caching
// Returns the full content of skill.md for use as system prompt
func LoadSkillContext() string {
	skillOnce.Do(func() {
		skillPath := filepath.Join(filepath.Dir(config.GetConfigPath()), "skill.md")
		data, err := os.ReadFile(skillPath)
		if err != nil {
			skillContentCache = ""
			return
		}
		skillContentCache = string(data)
	})
	return skillContentCache
}

// ResetSkillContext clears the cache (useful for testing)
func ResetSkillContext() {
	skillOnce = sync.Once{}
	skillContentCache = ""
}

// BuildSystemPrompt creates a system prompt with skill context prefix
func BuildSystemPrompt(mode string) string {
	skill := LoadSkillContext()
	if skill == "" {
		return "You are a knowledge management agent. Follow the instructions carefully."
	}
	return skill + "\n\nYou are in " + mode + " mode. Follow the rules exactly. Respond with valid JSON when requested."
}

// GetKnowledgePath returns the expanded knowledge base path
func GetKnowledgePath() (string, error) {
	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return "", err
	}
	path := cfg.Knowledge.Path
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, ".secondmem", "knowledge")
	}
	// Expand ~ to home directory
	if len(path) > 0 && path[0] == '~' {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		path = filepath.Join(home, path[1:])
	}
	return path, nil
}

// GetRootHierarchyPath returns the path to root hierarchy.md
func GetRootHierarchyPath() (string, error) {
	kbPath, err := GetKnowledgePath()
	if err != nil {
		return "", err
	}
	return filepath.Join(kbPath, "hierarchy.md"), nil
}

// GetLogsPath returns the path to the logs directory
func GetLogsPath() (string, error) {
	baseDir := filepath.Dir(config.GetConfigPath())
	return filepath.Join(baseDir, "logs"), nil
}
