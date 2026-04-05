package agent

import (
	"fmt"

	"secondmem/config"
	"secondmem/providers"
)

func getLLMProvider(cfg *config.Config) (providers.LLMProvider, error) {
	return GetLLMProvider(cfg)
}

func GetLLMProvider(cfg *config.Config) (providers.LLMProvider, error) {
	switch cfg.Model.Provider {
	case "openai":
		if cfg.OpenAI.APIKey == "" {
			return nil, fmt.Errorf("OpenAI API key not set")
		}
		return providers.NewOpenAIProvider(cfg.OpenAI.APIKey, cfg.OpenAI.Model), nil
	case "groq":
		if cfg.Groq.APIKey == "" {
			return nil, fmt.Errorf("Groq API key not set")
		}
		return providers.NewGroqProvider(cfg.Groq.APIKey, cfg.Groq.Model), nil
	case "anthropic":
		if cfg.Anthropic.APIKey == "" {
			return nil, fmt.Errorf("Anthropic API key not set")
		}
		return providers.NewAnthropicProvider(cfg.Anthropic.APIKey, cfg.Anthropic.Model), nil
	case "copilot":
		if cfg.Copilot.GitHubToken == "" {
			return nil, fmt.Errorf("GitHub Copilot token not set")
		}
		return providers.NewCopilotProvider(cfg.Copilot.GitHubToken, cfg.Copilot.Model)
	case "mock":
		// Mock provider for testing - no authentication required
		return providers.NewMockProvider(), nil
	default:
		return nil, fmt.Errorf("unsupported provider: %s", cfg.Model.Provider)
	}
}
