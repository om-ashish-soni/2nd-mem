package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"secondmem/test/testutils"
)

func TestInit_FreshInitialization(t *testing.T) {
	// TC-INIT-001: Fresh initialization with defaults
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	kbPath := runner.GetPath(".secondmem")
	os.RemoveAll(kbPath)

	result, err := runner.Run("init", "--path", kbPath)

	// Debug output
	t.Logf("Exit code: %d", result.ExitCode)
	t.Logf("Stdout: %s", result.Stdout)
	t.Logf("Stderr: %s", result.Stderr)

	// Should succeed
	if err != nil {
		t.Fatalf("Init command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check directories and files created
	expectedFiles := []string{
		"skill.md",
		"config.toml",
		"knowledge/hierarchy.md",
		"logs/",
	}

	for _, file := range expectedFiles {
		path := filepath.Join(kbPath, file)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("Expected file/directory not found: %s", path)
		}
	}

	// Check skill.md content
	skillPath := filepath.Join(kbPath, "skill.md")
	content, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatalf("Failed to read skill.md: %v", err)
	}

	if !strings.Contains(string(content), "# secondmem Agent Constitution") {
		t.Errorf("skill.md does not contain expected content")
	}
}

func TestInit_CustomPath(t *testing.T) {
	// TC-INIT-002: Initialize with custom path
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")

	customPath := runner.GetPath("custom-kb")

	result, err := runner.Run("init", "--path", customPath)

	if err != nil {
		t.Fatalf("Init command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check files created at custom path
	expectedFiles := []string{
		"skill.md",
		"config.toml",
		"knowledge/hierarchy.md",
		"logs/",
	}

	for _, file := range expectedFiles {
		path := filepath.Join(customPath, file)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("Expected file/directory not found: %s", path)
		}
	}
}

func TestInit_ExistingDirectory(t *testing.T) {
	// TC-INIT-003: Initialize when directory already exists
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")

	// Create existing directory with some content
	homeDir, _ := os.UserHomeDir()
	kbDir := filepath.Join(homeDir, ".secondmem")
	os.MkdirAll(kbDir, 0755)
	os.WriteFile(filepath.Join(kbDir, "existing.txt"), []byte("existing"), 0644)

	result, err := runner.Run("init")

	// Should handle existing directory gracefully
	if err != nil {
		t.Fatalf("Init command failed on existing directory: %v", err)
	}
	result.AssertSuccess(t)

	// Check that existing file is still there
	if _, err := os.Stat(filepath.Join(kbDir, "existing.txt")); os.IsNotExist(err) {
		t.Errorf("Existing file was removed during init")
	}

	// Check required files are still created
	requiredFiles := []string{"skill.md", "config.toml"}
	for _, file := range requiredFiles {
		path := filepath.Join(kbDir, file)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("Required file not found: %s", path)
		}
	}
}

func TestInit_InvalidPath(t *testing.T) {
	// TC-INIT-004: Invalid path handling
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")

	// Try to init in a file (should fail)
	tempFile := runner.GetPath("not-a-dir")
	os.WriteFile(tempFile, []byte("file"), 0644)

	result, err := runner.Run("init", "--path", tempFile)

	// Should fail
	if err == nil {
		t.Errorf("Expected init to fail with invalid path")
	}
	result.AssertFailure(t)

	// Check error message
	if !strings.Contains(result.Stderr, "invalid") && !strings.Contains(result.Stderr, "path") {
		t.Errorf("Expected error message about invalid path, got: %s", result.Stderr)
	}
}

func TestInit_ReadOnlyPath(t *testing.T) {
	// TC-INIT-005: Read-only path handling
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")

	readOnlyDir := runner.GetPath("readonly")
	os.MkdirAll(readOnlyDir, 0444) // Read-only

	result, err := runner.Run("init", "--path", readOnlyDir)

	// Should fail
	if err == nil {
		t.Errorf("Expected init to fail in read-only directory")
	}
	result.AssertFailure(t)
}
