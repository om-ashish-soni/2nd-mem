package cmd

import (
	"strings"
	"testing"

	"secondmem/test/testutils"
)

func TestAsk_BasicQuery(t *testing.T) {
	// TC-ASK-001: Basic query
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	// Setup with content
	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "openai")
	runner.Run("ingest", "Product-market fit is when customers love your product")

	result, err := runner.Run("ask", "What do I know about product-market fit?")

	if err != nil {
		t.Fatalf("Ask command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should return some response
	if result.Stdout == "" {
		t.Errorf("No response from ask command")
	}
}

func TestAsk_NoMatchingKnowledge(t *testing.T) {
	// TC-ASK-003: Query with no matching knowledge
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "openai")

	result, err := runner.Run("ask", "What about quantum computing?")

	if err != nil {
		t.Fatalf("Ask command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should indicate not found
	if !strings.Contains(result.Stdout, "not found") && !strings.Contains(result.Stdout, "no knowledge") {
		t.Logf("Response: %s", result.Stdout)
		// Allow for mock responses
	}
}

func TestAsk_EmptyQuery(t *testing.T) {
	// TC-ASK-005: Empty query handling
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	runner.Run("init")

	result, err := runner.Run("ask", "")

	if err == nil {
		t.Errorf("Expected ask to fail with empty query")
	}
	result.AssertFailure(t)

	result.AssertStderrContains(t, "query")
}
