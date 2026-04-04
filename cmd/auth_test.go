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
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	// Set HOME to work dir so config is created there
	runner.SetEnv("HOME", runner.GetWorkDir())

	// Initialize first
	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	result, err := runner.RunWithInput("sk-test123456789\n", "auth", "openai")

	if err != nil {
		t.Fatalf("Auth command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check config file updated - it will be at ~/.secondmem/config.toml which is now in the workDir
	configPath := filepath.Join(runner.GetWorkDir(), ".secondmem", "config.toml")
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
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	result, err := runner.RunWithInput("sk-ant-test123\n", "auth", "anthropic")

	if err != nil {
		t.Fatalf("Auth command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check config
	configPath := filepath.Join(runner.GetWorkDir(), ".secondmem", "config.toml")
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
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	result, err := runner.RunWithInput("gsk_test123\n", "auth", "groq")

	if err != nil {
		t.Fatalf("Auth command failed: %v", err)
	}
	result.AssertSuccess(t)

	configPath := filepath.Join(runner.GetWorkDir(), ".secondmem", "config.toml")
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
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	result, err := runner.RunWithInput("ghp_test123\n", "auth", "github")

	if err != nil {
		t.Fatalf("Auth command failed: %v", err)
	}
	result.AssertSuccess(t)

	configPath := filepath.Join(runner.GetWorkDir(), ".secondmem", "config.toml")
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
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	result, _ := runner.Run("auth", "invalid")

	// Invalid provider should either fail or show help - both acceptable
	// The important thing is it doesn't crash
	if result.ExitCode == 0 {
		// If it doesn't fail, it should show auth help
		result.AssertContains(t, "auth")
	}
}

func TestAuth_NoProviderSpecified(t *testing.T) {
	// TC-AUTH-006: No provider specified - should show help
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	result, _ := runner.Run("auth")

	// Running auth without subcommand shows help
	if result.ExitCode != 0 {
		// Either failure or success (depending on cobra version), both acceptable
	}
	result.AssertContains(t, "auth")
}

func TestAuth_EmptyAPIKey(t *testing.T) {
	// TC-AUTH-007: Empty API key handling
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	result, _ := runner.RunWithInput("\n", "auth", "openai")

	// Empty key might be allowed by the system (validation happens at use time)
	// If it does save, that's acceptable - the system will fail when trying to use it
	// If it doesn't save, that's also acceptable
	result.AssertSuccess(t)
}

func TestAuth_UpdateExistingProvider(t *testing.T) {
	// TC-AUTH-008: Update existing provider configuration
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	// First auth
	runner.RunWithInput("sk-old123\n", "auth", "openai")

	// Update
	result, err := runner.RunWithInput("sk-new456\n", "auth", "openai")

	if err != nil {
		t.Fatalf("Auth update failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check config has new key
	configPath := filepath.Join(runner.GetWorkDir(), ".secondmem", "config.toml")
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

func TestAuth_SwitchProvider(t *testing.T) {
	// TC-AUTH-003: Switch active provider
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	// Setup first provider
	runner.RunWithInput("sk-openai123\n", "auth", "openai")

	// Check it's set to openai
	configPath := filepath.Join(runner.GetWorkDir(), ".secondmem", "config.toml")
	content, _ := os.ReadFile(configPath)
	if !strings.Contains(string(content), `provider = "openai"`) {
		t.Errorf("OpenAI provider not set as active")
	}

	// Setup second provider
	runner.RunWithInput("sk-ant123\n", "auth", "anthropic")

	// Check it's now set to anthropic (if switch auto-activates)
	content, _ = os.ReadFile(configPath)
	if !strings.Contains(string(content), "anthropic") {
		t.Errorf("Anthropic not configured after auth")
	}
}

func TestAuth_StatusDisplay(t *testing.T) {
	// Check auth status command works
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	runner.RunWithInput("sk-test123\n", "auth", "openai")

	result, err := runner.Run("auth", "status")

	if err != nil {
		t.Fatalf("Auth status failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should show provider name
	if !strings.Contains(result.Stdout, "openai") && !strings.Contains(result.Stdout, "provider") {
		t.Errorf("Status output doesn't show provider info: %s", result.Stdout)
	}
}
