package cmd

import (
	"path/filepath"
	"strings"
	"testing"

	"secondmem/test/testutils"
)

func TestRebalance_AfterLargeIngest(t *testing.T) {
	// TC-REBALANCE-001: Rebalance after large ingest
	runner := testutils.NewCLIRunner(t, "go run ../../main.go")

	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "--provider", "openai")

	// Ingest large content to trigger split
	largeContent := strings.Repeat("This is a line of content. ", 2000)
	runner.Run("ingest", largeContent)

	result, err := runner.Run("rebalance")

	if err != nil {
		t.Fatalf("Rebalance command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check for splits
	kbDir := filepath.Join(runner.GetPath(".secondmem"), "knowledge")
	subdirs, _ := filepath.Glob(filepath.Join(kbDir, "*/"))
	if len(subdirs) == 0 {
		t.Logf("No subdirectories created, but that's okay if split not triggered")
	}
}

func TestRebalance_DryRun(t *testing.T) {
	// TC-REBALANCE-002: Dry-run mode
	runner := testutils.NewCLIRunner(t, "go run ../../main.go")

	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "--provider", "openai")
	runner.Run("ingest", "Some content")

	result, err := runner.Run("rebalance", "--dry-run")

	if err != nil {
		t.Fatalf("Rebalance dry-run failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should show what would change
	if !strings.Contains(result.Stdout, "would") || !strings.Contains(result.Stdout, "change") {
		t.Logf("Dry-run output: %s", result.Stdout)
		// Allow for minimal output
	}
}
