package testutils

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// CLIRunner provides utilities for running CLI commands in tests
type CLIRunner struct {
	binaryPath string
	workDir    string
	env        map[string]string
}

// NewCLIRunner creates a new CLI runner for the secondmem binary
func NewCLIRunner(t *testing.T, binaryPath string) *CLIRunner {
	return &CLIRunner{
		binaryPath: binaryPath,
		workDir:    t.TempDir(),
		env:        make(map[string]string),
	}
}

// Run executes a CLI command and returns output
func (c *CLIRunner) Run(args ...string) (*CLIResult, error) {
	cmd := exec.Command(c.binaryPath, args...)
	cmd.Dir = c.workDir

	env := os.Environ()
	for k, v := range c.env {
		env = append(env, k+"="+v)
	}
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	return &CLIResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: cmd.ProcessState.ExitCode(),
		Error:    err,
	}, err
}

// RunWithInput executes a CLI command with stdin input
func (c *CLIRunner) RunWithInput(input string, args ...string) (*CLIResult, error) {
	cmd := exec.Command(c.binaryPath, args...)
	cmd.Dir = c.workDir

	env := os.Environ()
	for k, v := range c.env {
		env = append(env, k+"="+v)
	}
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}

	if err := cmd.Start(); err != nil {
		return nil, err
	}

	io.WriteString(stdin, input)
	stdin.Close()

	err = cmd.Wait()
	return &CLIResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		ExitCode: cmd.ProcessState.ExitCode(),
		Error:    err,
	}, err
}

// SetWorkDir sets the working directory for commands
func (c *CLIRunner) SetWorkDir(dir string) {
	c.workDir = dir
}

// SetEnv sets an environment variable for commands
func (c *CLIRunner) SetEnv(key, value string) {
	c.env[key] = value
}

// GetWorkDir returns the current working directory
func (c *CLIRunner) GetWorkDir() string {
	return c.workDir
}

// GetPath returns the full path for a file relative to work dir
func (c *CLIRunner) GetPath(name string) string {
	return filepath.Join(c.workDir, name)
}

type CLIResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Error    error
}

// AssertSuccess asserts that the command succeeded
func (r *CLIResult) AssertSuccess(t *testing.T) {
	t.Helper()
	if r == nil {
		t.Fatal("CLIResult is nil")
	}
	if r.ExitCode != 0 {
		t.Errorf("Command failed with exit code %d. Stdout: %s, Stderr: %s", r.ExitCode, r.Stdout, r.Stderr)
	}
}

// AssertFailure asserts that the command failed
func (r *CLIResult) AssertFailure(t *testing.T) {
	t.Helper()
	if r == nil {
		t.Fatal("CLIResult is nil")
	}
	if r.ExitCode == 0 {
		t.Errorf("Expected command to fail, but it succeeded. Stdout: %s", r.Stdout)
	}
}

// AssertContains asserts that stdout contains the given substring
func (r *CLIResult) AssertContains(t *testing.T, substr string) {
	t.Helper()
	if !strings.Contains(r.Stdout, substr) {
		t.Errorf("Expected stdout to contain '%s', but got: %s", substr, r.Stdout)
	}
}

// AssertStderrContains asserts that stderr contains the given substring
func (r *CLIResult) AssertStderrContains(t *testing.T, substr string) {
	t.Helper()
	if !strings.Contains(r.Stderr, substr) {
		t.Errorf("Expected stderr to contain '%s', but got: %s", substr, r.Stderr)
	}
}

// TestDataHelper provides utilities for managing test data
type TestDataHelper struct {
	baseDir string
}

// NewTestDataHelper creates a test data helper
func NewTestDataHelper(t *testing.T) *TestDataHelper {
	return &TestDataHelper{
		baseDir: t.TempDir(),
	}
}

// CreateFile creates a file with the given content
func (h *TestDataHelper) CreateFile(name, content string) error {
	path := filepath.Join(h.baseDir, name)
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0644)
}

// ReadFile reads a file
func (h *TestDataHelper) ReadFile(name string) (string, error) {
	path := filepath.Join(h.baseDir, name)
	data, err := os.ReadFile(path)
	return string(data), err
}

// GetPath returns the full path for a file
func (h *TestDataHelper) GetPath(name string) string {
	return filepath.Join(h.baseDir, name)
}

// CreateKnowledgeBase creates a sample knowledge base for testing
func (h *TestDataHelper) CreateKnowledgeBase() error {
	files := map[string]string{
		"research_paper.md": "# Research Paper\n\nThis is a sample research paper about AI.\n\n## Abstract\n\nArtificial intelligence is transforming our world.",
		"meeting_notes.md":  "# Team Meeting\n\n## Attendees\n- Alice\n- Bob\n- Charlie\n\n## Discussion\n\nDiscussed the new project timeline.",
		"tweet.md":          "# Tweet\n\nJust discovered an amazing new tool for knowledge management! #AI #Productivity",
	}

	for name, content := range files {
		if err := h.CreateFile(name, content); err != nil {
			return err
		}
	}
	return nil
}

// MockProvider represents a mock LLM provider for testing
type MockProvider struct {
	responses map[string]string
	callCount int
}

// NewMockProvider creates a mock provider
func NewMockProvider() *MockProvider {
	return &MockProvider{
		responses: make(map[string]string),
	}
}

// AddResponse adds a mock response for a given prompt
func (m *MockProvider) AddResponse(prompt, response string) {
	m.responses[prompt] = response
}

// GetResponse returns the mock response for a prompt
func (m *MockProvider) GetResponse(prompt string) string {
	m.callCount++
	if resp, ok := m.responses[prompt]; ok {
		return resp
	}
	return fmt.Sprintf("Mock response for: %s", prompt)
}

// GetCallCount returns how many times responses were requested
func (m *MockProvider) GetCallCount() int {
	return m.callCount
}

// Reset resets the mock provider state
func (m *MockProvider) Reset() {
	m.callCount = 0
	m.responses = make(map[string]string)
}
