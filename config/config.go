package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/pelletier/go-toml/v2"
)

// Config represents the secondmem configuration
type Config struct {
	Model     ModelConfig     `toml:"model"`
	Copilot   CopilotConfig   `toml:"copilot"`
	OpenAI    OpenAIConfig    `toml:"openai"`
	Anthropic AnthropicConfig `toml:"anthropic"`
	Groq      GroqConfig      `toml:"groq"`
	Knowledge KnowledgeConfig `toml:"knowledge"`
	Git       GitConfig       `toml:"git"`
}

type ModelConfig struct {
	Provider string `toml:"provider"`
}

type CopilotConfig struct {
	Token string `toml:"token"`
}

type OpenAIConfig struct {
	APIKey string `toml:"api_key"`
	Model  string `toml:"model"`
}

type AnthropicConfig struct {
	APIKey string `toml:"api_key"`
	Model  string `toml:"model"`
}

type GroqConfig struct {
	APIKey string `toml:"api_key"`
	Model  string `toml:"model"`
}

type KnowledgeConfig struct {
	Path          string `toml:"path"`
	MaxFileLines  int    `toml:"max_file_lines"`
	AutoRebalance bool   `toml:"auto_rebalance"`
}

type GitConfig struct {
	AutoCommit bool `toml:"auto_commit"`
}

// LoadConfig loads configuration from the specified path
func LoadConfig(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// Apply defaults
	if cfg.Knowledge.MaxFileLines == 0 {
		cfg.Knowledge.MaxFileLines = 1116
	}
	if cfg.Knowledge.Path == "" {
		home, _ := os.UserHomeDir()
		cfg.Knowledge.Path = filepath.Join(home, ".secondmem", "knowledge")
	}
	if cfg.OpenAI.Model == "" {
		cfg.OpenAI.Model = "gpt-4o"
	}
	if cfg.Anthropic.Model == "" {
		cfg.Anthropic.Model = "claude-sonnet-4-20250514"
	}
	if cfg.Groq.Model == "" {
		cfg.Groq.Model = "llama-3.3-70b-versatile"
	}
	if cfg.Model.Provider == "" {
		cfg.Model.Provider = "openai"
	}

	return &cfg, nil
}

// SaveConfig saves configuration to the specified path
func SaveConfig(configPath string, cfg *Config) error {
	data, err := toml.Marshal(cfg)
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(configPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

// GetConfigPath returns the default config path
func GetConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".secondmem", "config.toml")
}

// ValidateConfig checks configuration for common issues
func ValidateConfig(cfg *Config) []string {
	var warnings []string

	switch cfg.Model.Provider {
	case "openai":
		if cfg.OpenAI.APIKey == "" {
			warnings = append(warnings, "OpenAI provider selected but API key is not set")
		} else if len(cfg.OpenAI.APIKey) < 20 {
			warnings = append(warnings, "OpenAI API key appears invalid (too short)")
		}
	case "anthropic":
		if cfg.Anthropic.APIKey == "" {
			warnings = append(warnings, "Anthropic provider selected but API key is not set")
		} else if len(cfg.Anthropic.APIKey) < 20 {
			warnings = append(warnings, "Anthropic API key appears invalid (too short)")
		}
	case "groq":
		if cfg.Groq.APIKey == "" {
			warnings = append(warnings, "Groq provider selected but API key is not set")
		} else if len(cfg.Groq.APIKey) < 20 {
			warnings = append(warnings, "Groq API key appears invalid (too short)")
		}
	case "copilot":
		if cfg.Copilot.Token == "" {
			warnings = append(warnings, "Copilot provider selected but token is not set")
		}
	default:
		warnings = append(warnings, fmt.Sprintf("Unknown provider: %s", cfg.Model.Provider))
	}

	if cfg.Knowledge.MaxFileLines < 100 {
		warnings = append(warnings, "max_file_lines is unusually low (< 100)")
	}

	return warnings
}
