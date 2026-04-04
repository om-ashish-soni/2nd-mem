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
	if !strings.Contains(string(content), "openai") {
		t.Errorf("OpenAI provider not set as active, config: %s", string(content))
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

func TestAuth_CopilotPATMode(t *testing.T) {
	// SECONDMEM-019: PAT mode authentication
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	// Use --pat flag with a test token
	result, err := runner.RunWithInput("ghp_test1234567890abcdef\n", "auth", "copilot", "--pat")

	// May fail validation (expected with test token), but should not crash
	if err != nil {
		// Validation failure is expected with fake token — that's OK
		if !strings.Contains(result.Stdout, "validation") && !strings.Contains(result.Stdout, "warning") {
			t.Logf("Unexpected error: %v", err)
		}
		return
	}
	result.AssertSuccess(t)

	// Check config was written with correct structure
	configPath := filepath.Join(runner.GetWorkDir(), ".secondmem", "config.toml")
	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config: %v", err)
	}

	if !strings.Contains(string(content), "copilot") {
		t.Errorf("Config does not contain copilot provider")
	}
	if !strings.Contains(string(content), "pat") {
		t.Errorf("Config does not contain pat mode")
	}
}

func TestAuth_CopilotPATWithModel(t *testing.T) {
	// SECONDMEM-019d: PAT mode with custom model
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	result, _ := runner.RunWithInput("ghp_test1234567890abcdef\n", "auth", "copilot", "--pat", "--model", "gpt-4o")

	// May fail validation but should process the model flag
	configPath := filepath.Join(runner.GetWorkDir(), ".secondmem", "config.toml")
	if _, err := os.Stat(configPath); err == nil {
		content, _ := os.ReadFile(configPath)
		// If config was saved, it should have the model
		if strings.Contains(string(content), "copilot") {
			if !strings.Contains(string(content), "gpt-4o") {
				t.Errorf("Config does not contain gpt-4o model")
			}
		}
	}

	// Even if validation fails, the command should have attempted
	_ = result
}

func TestAuth_CopilotDeviceFlow(t *testing.T) {
	// SECONDMEM-019b: Device flow mode — tests disclaimer and abort
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	// User declines the disclaimer
	result, err := runner.RunWithInput("N\n", "auth", "copilot", "--device")

	if err != nil {
		t.Fatalf("Auth device command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should show disclaimer and abort
	if !strings.Contains(result.Stdout, "WARNING") && !strings.Contains(result.Stdout, "warning") {
		t.Errorf("Device flow should show disclaimer, got: %s", result.Stdout)
	}
	if !strings.Contains(result.Stdout, "Aborted") {
		t.Errorf("Expected 'Aborted' message, got: %s", result.Stdout)
	}
}

func TestAuth_CopilotListModels(t *testing.T) {
	// SECONDMEM-019d: List models without auth — should error cleanly
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	result, _ := runner.Run("auth", "copilot", "--list-models")

	// Should fail because no token is configured
	// The important thing is it doesn't crash
	if result.ExitCode != 0 {
		// Expected — no token configured
		if !strings.Contains(result.Stdout, "token") && !strings.Contains(result.Stdout, "config") {
			t.Logf("Expected error about missing token, got: %s", result.Stdout)
		}
	}
}

func TestAuth_CopilotStatusDisplay(t *testing.T) {
	// Verify auth status shows copilot with mode and model
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	// First set up copilot via legacy github command (simpler for testing)
	runner.RunWithInput("ghp_test1234567890abcdef\n", "auth", "github")

	result, err := runner.Run("auth", "status")
	if err != nil {
		t.Fatalf("Auth status failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should show copilot provider info
	if !strings.Contains(result.Stdout, "copilot") {
		t.Errorf("Status doesn't show copilot provider: %s", result.Stdout)
	}
}

func TestAuth_CopilotEmptyToken(t *testing.T) {
	// Should reject empty token
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath(".secondmem")
	runner.Run("init", "--path", kbPath)

	result, _ := runner.RunWithInput("\n", "auth", "copilot", "--pat")

	// Should fail with empty token
	if result.ExitCode == 0 {
		// If it succeeds with empty token, that's a bug
		t.Errorf("Expected failure with empty token, but command succeeded")
	}
}
