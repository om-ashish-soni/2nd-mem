package integration

import (
	"os"
	"strings"
	"testing"

	"secondmem/test/testutils"
)

func TestInitAuthIngestChain(t *testing.T) {
	// IT-INIT-AUTH-001: Complete initialization chain
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")

	// Set HOME so config is created in work dir
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath("kb")
	os.RemoveAll(kbPath)

	// 1. Init
	result, err := runner.Run("init", "--path", kbPath)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}
	result.AssertSuccess(t)

	// 2. Auth
	result, err = runner.RunWithInput("sk-test\n", "auth", "openai")
	if err != nil {
		t.Fatalf("Auth failed: %v", err)
	}
	result.AssertSuccess(t)

	// 3. Ingest
	testFile := runner.GetPath("content.txt")
	os.WriteFile(testFile, []byte("This is test content for integration testing."), 0644)
	result, err = runner.Run("ingest", testFile)
	if err != nil {
		t.Fatalf("Ingest failed: %v", err)
	}
	result.AssertSuccess(t)

	// 4. Verify
	result, err = runner.Run("stats")
	if err != nil {
		t.Fatalf("Stats failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should show some files
	if !strings.Contains(result.Stdout, "1") {
		t.Errorf("Expected to find 1 file, got: %s", result.Stdout)
	}
}

func TestIngestRebalanceWorkflow(t *testing.T) {
	// IT-INGEST-REBALANCE-001: Large ingest triggering rebalance
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")

	// Set HOME so config is created in work dir
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath("kb2")
	os.RemoveAll(kbPath)

	// Setup
	runner.Run("init", "--path", kbPath)
	runner.RunWithInput("sk-test\n", "auth", "openai")

	// Ingest large content multiple times
	for i := 0; i < 5; i++ {
		largeContent := strings.Repeat("Line of content. ", 1000)
		runner.Run("ingest", largeContent)
	}

	// Rebalance
	result, err := runner.Run("rebalance")
	if err != nil {
		t.Fatalf("Rebalance failed: %v", err)
	}
	result.AssertSuccess(t)

	// Check tree
	result, err = runner.Run("tree")
	if err != nil {
		t.Fatalf("Tree failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should show hierarchical structure
	if result.Stdout == "" {
		t.Errorf("Tree output empty")
	}
}

func TestAskQueryIntegration(t *testing.T) {
	// IT-ASK-QUERY-001: End-to-end query workflow
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")

	// Set HOME so config is created in work dir
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath("kb3")
	os.RemoveAll(kbPath)

	// Setup with content
	runner.Run("init", "--path", kbPath)
	runner.RunWithInput("sk-test\n", "auth", "openai")
	runner.Run("ingest", "Product-market fit is crucial for startup success.")

	// Query
	result, err := runner.Run("ask", "What is important for startups?")
	if err != nil {
		t.Fatalf("Ask failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should return some answer
	if result.Stdout == "" {
		t.Errorf("No answer from ask")
	}
}

func TestValidateIntegrityChecks(t *testing.T) {
	// IT-VALIDATE-INTEGRITY-001: Full integrity validation
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")

	// Set HOME so config is created in work dir
	runner.SetEnv("HOME", runner.GetWorkDir())

	kbPath := runner.GetPath("kb4")
	os.RemoveAll(kbPath)

	// Setup
	runner.Run("init", "--path", kbPath)
	runner.RunWithInput("sk-test\n", "auth", "openai")
	runner.Run("ingest", "Test content")

	// Validate
	result, err := runner.Run("validate")
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should report no errors
	if strings.Contains(result.Stdout, "error") || strings.Contains(result.Stderr, "error") {
		t.Errorf("Validation found errors: %s", result.Stdout)
	}
}
