package config

import (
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
	Path         string `toml:"path"`
	MaxFileLines int    `toml:"max_file_lines"`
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
