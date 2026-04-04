package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"secondmem/test/testutils"
)

func TestAuth_OpenAIProvider(t *testing.T) {
	// TC-AUTH-001: Configure OpenAI provider
	runner := testutils.NewCLIRunner(t, "../../secondmem")

	// Initialize first
	runner.Run("init")

	result, err := runner.RunWithInput("sk-test123456789\n", "auth", "--provider", "openai")

	if err != nil {
		t.Fatalf("Auth command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check config file updated
	configPath := filepath.Join(runner.GetPath(".secondmem"), "config.toml")
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	if !strings.Contains(string(content), "openai") {
		t.Errorf("Config does not contain OpenAI configuration")
	}

	if !strings.Contains(string(content), "sk-test123456789") {
		t.Errorf("API key not saved in config")
	}
}

func TestAuth_AnthropicProvider(t *testing.T) {
	// TC-AUTH-002: Configure Anthropic provider
	runner := testutils.NewCLIRunner(t, "go run ../../main.go")

	runner.Run("init")

	result, err := runner.RunWithInput("sk-ant-test123\n", "auth", "--provider", "anthropic")

	if err != nil {
		t.Fatalf("Auth command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check config
	configPath := filepath.Join(runner.GetPath(".secondmem"), "config.toml")
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	if !strings.Contains(string(content), "anthropic") {
		t.Errorf("Config does not contain Anthropic configuration")
	}
}

func TestAuth_GroqProvider(t *testing.T) {
	// TC-AUTH-003: Configure Groq provider
	runner := testutils.NewCLIRunner(t, "go run ../../main.go")

	runner.Run("init")

	result, err := runner.RunWithInput("gsk_test123\n", "auth", "--provider", "groq")

	if err != nil {
		t.Fatalf("Auth command failed: %v", err)
	}
	result.AssertSuccess(t)

	configPath := filepath.Join(runner.GetPath(".secondmem"), "config.toml")
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	if !strings.Contains(string(content), "groq") {
		t.Errorf("Config does not contain Groq configuration")
	}
}

func TestAuth_GitHubCopilotProvider(t *testing.T) {
	// TC-AUTH-004: Configure GitHub Copilot provider
	runner := testutils.NewCLIRunner(t, "go run ../../main.go")

	runner.Run("init")

	result, err := runner.RunWithInput("ghp_test123\n", "auth", "--provider", "copilot")

	if err != nil {
		t.Fatalf("Auth command failed: %v", err)
	}
	result.AssertSuccess(t)

	configPath := filepath.Join(runner.GetPath(".secondmem"), "config.toml")
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	if !strings.Contains(string(content), "copilot") {
		t.Errorf("Config does not contain Copilot configuration")
	}
}

func TestAuth_InvalidProvider(t *testing.T) {
	// TC-AUTH-005: Invalid provider handling
	runner := testutils.NewCLIRunner(t, "go run ../../main.go")

	runner.Run("init")

	result, err := runner.Run("auth", "--provider", "invalid")

	if err == nil {
		t.Errorf("Expected auth to fail with invalid provider")
	}
	result.AssertFailure(t)

	if !strings.Contains(result.Stderr, "invalid") || !strings.Contains(result.Stderr, "provider") {
		t.Errorf("Expected error about invalid provider, got: %s", result.Stderr)
	}
}

func TestAuth_NoProviderSpecified(t *testing.T) {
	// TC-AUTH-006: No provider specified
	runner := testutils.NewCLIRunner(t, "go run ../../main.go")

	runner.Run("init")

	result, err := runner.Run("auth")

	if err == nil {
		t.Errorf("Expected auth to fail without provider")
	}
	result.AssertFailure(t)

	result.AssertStderrContains(t, "provider")
}

func TestAuth_EmptyAPIKey(t *testing.T) {
	// TC-AUTH-007: Empty API key handling
	runner := testutils.NewCLIRunner(t, "go run ../../main.go")

	runner.Run("init")

	result, err := runner.RunWithInput("\n", "auth", "--provider", "openai")

	if err == nil {
		t.Errorf("Expected auth to fail with empty API key")
	}
	result.AssertFailure(t)

	result.AssertStderrContains(t, "API key")
}

func TestAuth_UpdateExistingProvider(t *testing.T) {
	// TC-AUTH-008: Update existing provider configuration
	runner := testutils.NewCLIRunner(t, "go run ../../main.go")

	runner.Run("init")

	// First auth
	runner.RunWithInput("sk-old123\n", "auth", "--provider", "openai")

	// Update
	result, err := runner.RunWithInput("sk-new456\n", "auth", "--provider", "openai")

	if err != nil {
		t.Fatalf("Auth update failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check config has new key
	configPath := filepath.Join(runner.GetPath(".secondmem"), "config.toml")
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	if !strings.Contains(string(content), "sk-new456") {
		t.Errorf("New API key not saved")
	}

	if strings.Contains(string(content), "sk-old123") {
		t.Errorf("Old API key still present")
	}
}
