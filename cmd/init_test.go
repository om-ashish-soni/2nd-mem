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
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	customPath := runner.GetPath("custom-kb")
	os.RemoveAll(customPath)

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
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	kbPath := runner.GetPath("existing-kb")
	os.MkdirAll(filepath.Join(kbPath, "knowledge"), 0755) // Make it look initialized
	os.WriteFile(filepath.Join(kbPath, "existing.txt"), []byte("existing"), 0644)

	result, err := runner.Run("init", "--path", kbPath)

	// May fail if already initialized
	if err != nil {
		// That's acceptable
		result.AssertFailure(t)
	} else {
		result.AssertSuccess(t)
		// Check that existing file is still there
		if _, err := os.Stat(filepath.Join(kbPath, "existing.txt")); os.IsNotExist(err) {
			t.Errorf("Existing file was removed during init")
		}
	}
}

func TestInit_InvalidPath(t *testing.T) {
	// TC-INIT-004: Invalid path handling
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	tempFile := runner.GetPath("not-a-dir")
	os.WriteFile(tempFile, []byte("file"), 0644)

	result, err := runner.Run("init", "--path", tempFile)

	// Should fail
	if err == nil {
		t.Errorf("Expected init to fail with invalid path")
	}
	result.AssertFailure(t)

	// Check error message
	if !strings.Contains(result.Stdout, "not a directory") && !strings.Contains(result.Stdout, "exists") && !strings.Contains(result.Stdout, "cannot") {
		t.Errorf("Expected error message about invalid path, got stdout: %s, stderr: %s", result.Stdout, result.Stderr)
	}
}

func TestInit_ReadOnlyPath(t *testing.T) {
	// TC-INIT-005: Read-only path handling
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	readOnlyDir := runner.GetPath("readonly")
	os.MkdirAll(readOnlyDir, 0444)

	result, err := runner.Run("init", "--path", readOnlyDir)

	// Should fail
	if err == nil {
		t.Errorf("Expected init to fail in read-only directory")
	}
	result.AssertFailure(t)
}
