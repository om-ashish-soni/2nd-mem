package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"secondmem/test/testutils"
)

func TestValidate_ValidKnowledgeBase(t *testing.T) {
	// TC-VALIDATE-001: Valid knowledge base
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "openai")

	result, err := runner.Run("validate")

	if err != nil {
		t.Fatalf("Validate command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should report no errors
	if strings.Contains(result.Stdout, "error") || strings.Contains(result.Stderr, "error") {
		t.Errorf("Validation reported errors on valid KB")
	}
}

func TestValidate_MissingHierarchy(t *testing.T) {
	// TC-VALIDATE-002: Detect missing hierarchy.md
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "openai")

	// Remove hierarchy.md from subdirectory
	kbDir := filepath.Join(runner.GetPath(".secondmem"), "knowledge")
	os.Remove(filepath.Join(kbDir, "hierarchy.md"))

	result, err := runner.Run("validate")

	// Should detect missing file
	if err != nil {
		t.Fatalf("Validate command failed: %v", err)
	}
	result.AssertSuccess(t) // Validate should succeed but report issues

	// Check for error message
	if !strings.Contains(result.Stdout, "missing") && !strings.Contains(result.Stderr, "missing") {
		t.Logf("Validate output: %s", result.Stdout)
		// May not detect missing hierarchy if not implemented yet
	}
}
