package cmd

import (
	"strings"
	"testing"

	"secondmem/test/testutils"
)

func TestStats_WithContent(t *testing.T) {
	// TC-STATS-001: Statistics reporting
	runner := testutils.NewCLIRunner(t, "go run ../../main.go")

	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "--provider", "openai")
	runner.Run("ingest", "Some content")
	runner.Run("ingest", "More content")

	result, err := runner.Run("stats")

	if err != nil {
		t.Fatalf("Stats command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should show statistics
	expected := []string{"topics", "files", "lines"}
	for _, exp := range expected {
		if !strings.Contains(result.Stdout, exp) {
			t.Errorf("Stats output missing: %s", exp)
		}
	}
}

func TestStats_EmptyKnowledgeBase(t *testing.T) {
	// TC-STATS-002: Stats for empty knowledge base
	runner := testutils.NewCLIRunner(t, "go run ../../main.go")

	runner.Run("init")

	result, err := runner.Run("stats")

	if err != nil {
		t.Fatalf("Stats command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should show zero counts
	if !strings.Contains(result.Stdout, "0") {
		t.Errorf("Empty stats should show zeros")
	}
}
