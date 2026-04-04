package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"secondmem/test/testutils"
)

func TestIngest_PlainTextFile(t *testing.T) {
	// TC-INGEST-001: Ingest plain text file
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	// Setup
	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "openai")

	// Create test file
	testFile := runner.GetPath("sample.txt")
	os.WriteFile(testFile, []byte("This is a sample document about artificial intelligence and machine learning."), 0644)

	result, err := runner.Run("ingest", testFile)

	if err != nil {
		t.Fatalf("Ingest command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check knowledge base updated
	kbDir := filepath.Join(runner.GetPath(".secondmem"), "knowledge")
	files, _ := filepath.Glob(filepath.Join(kbDir, "**/*.md"))
	if len(files) == 0 {
		t.Errorf("No files created in knowledge base")
	}

	// Check hierarchy updated
	hierarchyPath := filepath.Join(kbDir, "hierarchy.md")
	if _, err := os.Stat(hierarchyPath); os.IsNotExist(err) {
		t.Errorf("hierarchy.md not updated")
	}
}

func TestIngest_DirectString(t *testing.T) {
	// TC-INGEST-002: Ingest direct string
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "openai")

	result, err := runner.Run("ingest", "Airbnb found PMF by focusing on design")

	if err != nil {
		t.Fatalf("Ingest command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check file created
	kbDir := filepath.Join(runner.GetPath(".secondmem"), "knowledge")
	files, _ := filepath.Glob(filepath.Join(kbDir, "**/*.md"))
	found := false
	for _, file := range files {
		content, _ := os.ReadFile(file)
		if strings.Contains(string(content), "Airbnb") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("Direct string not ingested")
	}
}

func TestIngest_DuplicateContent(t *testing.T) {
	// TC-INGEST-003: Duplicate content detection
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "openai")

	// Ingest first time
	runner.Run("ingest", "This is duplicate content")

	// Ingest again
	result, err := runner.Run("ingest", "This is duplicate content")

	if err != nil {
		t.Fatalf("Ingest command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check for duplicate message
	if !strings.Contains(result.Stdout, "duplicate") && !strings.Contains(result.Stdout, "existing") {
		t.Errorf("No duplicate detection message")
	}
}

func TestIngest_InvalidFile(t *testing.T) {
	// TC-INGEST-005: Invalid file handling
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	runner.Run("init")

	result, err := runner.Run("ingest", "/nonexistent/file.txt")

	if err == nil {
		t.Errorf("Expected ingest to fail with nonexistent file")
	}
	result.AssertFailure(t)

	result.AssertStderrContains(t, "not found")
}

func TestIngest_EmptyFile(t *testing.T) {
	// TC-INGEST-006: Empty file handling
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "openai")

	// Create empty file
	emptyFile := runner.GetPath("empty.txt")
	os.WriteFile(emptyFile, []byte(""), 0644)

	result, err := runner.Run("ingest", emptyFile)

	// Should handle gracefully
	if err != nil {
		t.Fatalf("Ingest command failed on empty file: %v", err)
	}
	result.AssertSuccess(t)

	// Or expect warning/error
	if !strings.Contains(result.Stdout, "empty") && !strings.Contains(result.Stderr, "empty") {
		// If no warning, that's also fine as long as no crash
	}
}

func TestIngest_TopicClassification(t *testing.T) {
	// TC-INGEST-008: Topic classification accuracy
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "openai")

	// Ingest AI/ML content
	runner.Run("ingest", "Deep learning neural networks are revolutionizing computer vision")

	// Ingest startup content
	runner.Run("ingest", "Series A funding requires strong unit economics")

	// Check file locations
	kbDir := filepath.Join(runner.GetPath(".secondmem"), "knowledge")

	aiFiles, _ := filepath.Glob(filepath.Join(kbDir, "**/ai*.md"))
	mlFiles, _ := filepath.Glob(filepath.Join(kbDir, "**/ml*.md"))
	startupFiles, _ := filepath.Glob(filepath.Join(kbDir, "**/startup*.md"))

	aiContent := false
	for _, file := range append(aiFiles, mlFiles...) {
		content, _ := os.ReadFile(file)
		if strings.Contains(string(content), "neural networks") {
			aiContent = true
			break
		}
	}

	startupContent := false
	for _, file := range startupFiles {
		content, _ := os.ReadFile(file)
		if strings.Contains(string(content), "Series A") {
			startupContent = true
			break
		}
	}

	if !aiContent {
		t.Errorf("AI content not classified to AI directory")
	}
	if !startupContent {
		t.Errorf("Startup content not classified to startup directory")
	}
}
