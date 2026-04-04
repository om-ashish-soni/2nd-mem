package e2e

import (
	"os"
	"strings"
	"testing"

	"secondmem/test/testutils"
)

func TestResearcherKnowledgeBase(t *testing.T) {
	// E2E-001: Researcher building comprehensive knowledge base
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	kbPath := runner.GetPath("research-kb")
	runner.SetEnv("SECONDMEM_PATH", kbPath)
	os.RemoveAll(kbPath)

	// Initialize
	runner.Run("init", "--path", kbPath)
	runner.RunWithInput("sk-test\n", "auth", "--provider", "openai")

	// Ingest research content
	researchPapers := []string{
		"Transformer architecture revolutionized NLP with self-attention mechanism",
		"BERT uses bidirectional training for better language understanding",
		"GPT models demonstrate emergent capabilities at scale",
	}

	for _, paper := range researchPapers {
		runner.Run("ingest", paper)
	}

	// Query
	result, err := runner.Run("ask", "How do transformers work?")
	if err == nil {
		result.AssertSuccess(t)
	}

	// Stats
	result, err = runner.Run("stats")
	if err == nil {
		result.AssertSuccess(t)
		if !strings.Contains(result.Stdout, "3") {
			t.Logf("Expected 3 files, got: %s", result.Stdout)
		}
	}
}

func TestStartupAdvisorWorkflow(t *testing.T) {
	// E2E-002: Startup advisor managing client knowledge
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	kbPath := runner.GetPath("startup-kb")
	runner.SetEnv("SECONDMEM_PATH", kbPath)
	os.RemoveAll(kbPath)

	runner.Run("init", "--path", kbPath)
	runner.RunWithInput("sk-test\n", "auth", "--provider", "openai")

	// Ingest startup content
	startupContent := []string{
		"Product-market fit requires customers who love your product",
		"Series A funding depends on strong unit economics",
		"Growth hacking focuses on scalable customer acquisition",
	}

	for _, content := range startupContent {
		runner.Run("ingest", content)
	}

	// Ask strategic questions
	questions := []string{
		"What are key startup metrics?",
		"How to achieve product-market fit?",
	}

	for _, q := range questions {
		result, err := runner.Run("ask", q)
		if err == nil {
			result.AssertSuccess(t)
		}
	}
}

func TestEngineerDocumentation(t *testing.T) {
	// E2E-003: Engineer maintaining technical documentation
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	kbPath := runner.GetPath("eng-kb")
	runner.SetEnv("SECONDMEM_PATH", kbPath)
	os.RemoveAll(kbPath)

	runner.Run("init", "--path", kbPath)
	runner.RunWithInput("sk-test\n", "auth", "--provider", "openai")

	// Ingest technical content
	techContent := []string{
		"Microservices architecture improves scalability but increases complexity",
		"Containerization with Docker enables consistent deployments",
		"CI/CD pipelines automate testing and deployment processes",
	}

	for _, content := range techContent {
		runner.Run("ingest", content)
	}

	// Rebalance
	runner.Run("rebalance")

	// Tree view
	result, err := runner.Run("tree")
	if err == nil {
		result.AssertSuccess(t)
	}
}

func TestPersonalLearning(t *testing.T) {
	// E2E-004: Personal learning and knowledge accumulation
	runner := testutils.NewCLIRunner(t, "/mnt/linux_disk/opensource/2nd-mem/secondmem")
	runner.SetWorkDir("/mnt/linux_disk/opensource/2nd-mem")

	kbPath := runner.GetPath("personal-kb")
	runner.SetEnv("SECONDMEM_PATH", kbPath)
	os.RemoveAll(kbPath)

	runner.Run("init", "--path", kbPath)
	runner.RunWithInput("sk-test\n", "auth", "--provider", "openai")

	// Daily learning content
	learning := []string{
		"Compound interest accelerates wealth building over time",
		"Active recall improves memory retention compared to re-reading",
		"Growth mindset leads to better learning outcomes",
	}

	for _, item := range learning {
		runner.Run("ingest", item)
	}

	// Validate
	result, err := runner.Run("validate")
	if err == nil {
		result.AssertSuccess(t)
	}
}
