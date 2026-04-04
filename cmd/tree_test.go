package cmd

import (
	"strings"
	"testing"

	"secondmem/test/testutils"
)

func TestTree_FullHierarchy(t *testing.T) {
	// TC-TREE-001: Display full hierarchy
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	runner.Run("init")
	runner.RunWithInput("sk-test\n", "auth", "openai")
	runner.Run("ingest", "Some content")

	result, err := runner.Run("tree")

	if err != nil {
		t.Fatalf("Tree command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should show tree structure
	if !strings.Contains(result.Stdout, "knowledge") {
		t.Errorf("Tree does not show knowledge directory")
	}
}

func TestTree_EmptyKnowledgeBase(t *testing.T) {
	// TC-TREE-003: Empty knowledge base
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetEnv("HOME", runner.GetWorkDir())

	runner.Run("init")

	result, err := runner.Run("tree")

	if err != nil {
		t.Fatalf("Tree command failed: %v", err)
	}
	result.AssertSuccess(t)

	// Should show minimal tree
	if result.Stdout == "" {
		t.Errorf("Empty tree output")
	}
}
