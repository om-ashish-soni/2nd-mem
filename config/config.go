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
	Graph     GraphConfig     `toml:"graph"`
	PDF       PDFConfig       `toml:"pdf"`
}

// PDFConfig controls the PDF ingestion pipeline routing and chunking behaviour.
type PDFConfig struct {
	// TinyMaxPages: PDFs with <= this many pages use the flat pipeline (existing behaviour).
	TinyMaxPages int `toml:"tiny_max_pages"`
	// MediumMaxPages: PDFs with <= this many pages use structure-aware ingestion without a
	// top-level document record. PDFs above this threshold get a document record first.
	MediumMaxPages int `toml:"medium_max_pages"`
	// PagesPerChunk: fallback chunk size when no headings are detected (Strategy C).
	PagesPerChunk int `toml:"pages_per_chunk"`
	// SectionWordLimit: sections larger than this word count are still passed through the
	// existing word-count chunker (agent.ingestChunked) rather than a single LLM call.
	SectionWordLimit int `toml:"section_word_limit"`
}

type ModelConfig struct {
	Provider string `toml:"provider"`
}

type CopilotConfig struct {
	Mode           string `toml:"mode"`            // "pat" or "device"
	GitHubToken    string `toml:"github_token"`    // long-lived PAT (ghp_) or OAuth token (ghu_)
	SessionToken   string `toml:"session_token"`   // short-lived, filled at runtime (not persisted)
	SessionExpires string `toml:"session_expires"` // unix timestamp of session expiry (not persisted)
	Model          string `toml:"model"`           // selected model (gpt-4o, claude-sonnet-4-5, etc.)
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

type GraphConfig struct {
	Enabled bool   `toml:"enabled"`
	DBPath  string `toml:"db_path"`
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
	if cfg.Copilot.Model == "" {
		cfg.Copilot.Model = "claude-sonnet-4-5"
	}
	if cfg.Model.Provider == "" {
		cfg.Model.Provider = "openai"
	}

	// PDF defaults
	if cfg.PDF.TinyMaxPages == 0 {
		cfg.PDF.TinyMaxPages = 30
	}
	if cfg.PDF.MediumMaxPages == 0 {
		cfg.PDF.MediumMaxPages = 150
	}
	if cfg.PDF.PagesPerChunk == 0 {
		cfg.PDF.PagesPerChunk = 20
	}
	if cfg.PDF.SectionWordLimit == 0 {
		cfg.PDF.SectionWordLimit = 5000
	}
	if !cfg.Graph.Enabled {
		cfg.Graph.Enabled = true
	}
	if cfg.Graph.DBPath == "" {
		home, _ := os.UserHomeDir()
		cfg.Graph.DBPath = filepath.Join(home, ".secondmem", "graph.db")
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
		if cfg.Copilot.GitHubToken == "" {
			warnings = append(warnings, "Copilot provider selected but GitHub token is not set")
		}
		if cfg.Copilot.Mode == "" {
			warnings = append(warnings, "Copilot mode is not set (should be 'pat' or 'device')")
		}
	default:
		warnings = append(warnings, fmt.Sprintf("Unknown provider: %s", cfg.Model.Provider))
	}

	if cfg.Knowledge.MaxFileLines < 100 {
		warnings = append(warnings, "max_file_lines is unusually low (< 100)")
	}

	return warnings
}
