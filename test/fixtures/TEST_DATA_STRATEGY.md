# Test Data & Fixtures Strategy

**Document Version:** 1.0  
**Status:** Active  
**Last Updated:** 2026-04-04  
**Owner:** QA/QE Leadership  

Strategy for managing test data, fixtures, and test environments.

---

## 📋 Table of Contents

1. [Test Data Philosophy](#test-data-philosophy)
2. [Fixture Organization](#fixture-organization)
3. [Data Generation](#data-generation)
4. [Test Environment Setup](#test-environment-setup)
5. [Mock Strategy](#mock-strategy)

---

## 🎯 Test Data Philosophy

### Principles

1. **Reproducible**: Same test data produces same results
2. **Isolated**: Test data doesn't affect other tests
3. **Minimal**: Only necessary data to exercise feature
4. **Realistic**: Representative of real use cases
5. **Diverse**: Cover different scenarios and edge cases
6. **Documented**: Clear purpose and usage of each fixture

---

## 📁 Fixture Organization

### Directory Structure

```
test/fixtures/
├── README.md                    # Fixture documentation
├── sample-content/              # Real example content
│   ├── pmf-article.txt
│   ├── startup-tweets.txt
│   ├── ml-research.txt
│   └── meeting-summary.txt
├── edge-cases/                  # Boundary conditions
│   ├── empty.txt
│   ├── very-long.txt           # > 1116 lines
│   ├── unicode.txt             # Special characters
│   ├── ambiguous.txt           # Hard to classify
│   └── contradictory.txt       # Conflicting info
├── corrupted/                   # Intentionally broken
│   ├── invalid-utf8.txt
│   ├── truncated.txt
│   └── malformed.txt
├── knowledge-bases/             # Pre-built test KBs
│   ├── empty/
│   │   └── hierarchy.md
│   ├── populated/
│   │   ├── hierarchy.md
│   │   ├── ai-ml/
│   │   │   ├── hierarchy.md
│   │   │   └── transformers.md
│   │   └── startups/
│   │       ├── hierarchy.md
│   │       └── pmf.md
│   ├── complex/
│   │   └── [large KB with nesting]
│   └── dirty/                  # Needs rebalancing
│       └── [KB with issues]
├── mock-responses/              # Mock LLM responses
│   ├── classification.json
│   ├── synthesis.json
│   └── provider-errors.json
└── config/                      # Test configurations
    ├── valid-config.toml
    ├── invalid-config.toml
    └── provider-configs.toml
```

---

## 📊 Sample Content Fixtures

### Real Example Content

#### `pmf-article.txt`
```
Purpose: Test content classification for business/startup topic
Source: Marc Andreessen blog
Length: ~300 lines
Quality: High (real insight)
Format: Article summary with key points
```

#### `startup-tweets.txt`
```
Purpose: Test tweet ingestion and people-insights classification
Source: Real Twitter threads
Length: ~150 lines
Quality: Real tweets with insights
Format: Multiple tweets with timestamps
```

#### `ml-research.txt`
```
Purpose: Test AI/ML content classification and synthesis
Source: Academic paper summaries
Length: ~400 lines
Quality: Technical accuracy important
Format: Paper summary with key claims
```

#### `meeting-summary.txt`
```
Purpose: Test business/engineering content
Source: Meeting notes
Length: ~200 lines
Quality: Real meeting format
Format: Structured notes with decisions
```

---

## 🧪 Edge Case Fixtures

### Boundary Conditions

#### `empty.txt`
```
Purpose: Test handling of empty input
Expected Behavior: Graceful error or skip
Classification: Should fail or warn
```

#### `very-long.txt`
```
Purpose: Test content > 1116 lines
Expected Behavior: Should split during ingest
Classification: Force file split scenario
```

#### `unicode.txt`
```
Purpose: Test UTF-8 and special characters
Content: Emoji, accents, multiple languages
Expected Behavior: Handle gracefully
```

#### `ambiguous.txt`
```
Purpose: Test content that fits multiple categories
Example: "Distributed systems for startup growth"
Expected Behavior: Classify to best fit + cross-ref
```

---

## 🔧 Data Generation Factories

### Test Data Builders

Functions to generate consistent test data:

```
func CreateEmptyKB(t *testing.T) *TestKB
  └─ Returns isolated knowledge base
     - Fresh directories
     - Valid hierarchy.md
     - Empty config

func CreatePopulatedKB(t *testing.T) *TestKB
  └─ Returns KB with sample data
     - 5 AI/ML files
     - 5 startup files
     - 5 engineering files
     - Valid hierarchies
     - Cross-references

func CreateDirtyKB(t *testing.T) *TestKB
  └─ Returns KB needing rebalancing
     - File exceeding limits
     - Broken cross-references
     - Missing hierarchy entries
     - Orphaned files

func CreateCorruptedKB(t *testing.T) *TestKB
  └─ Returns KB with intentional errors
     - Missing hierarchy.md
     - Invalid cross-references
     - Truncated files
     - Wrong file names
```

### Builder Pattern Example

```go
type TestKBBuilder struct {
    path string
    topics []string
    fileCount int
    hasErrors bool
}

kb := NewTestKBBuilder().
    WithPath(tmpDir).
    WithTopic("ai-ml").
    WithTopic("startups").
    WithFileCount(10).
    WithErrors(false).
    Build()
```

---

## 🏗️ Test Environment Setup

### Local Development

```bash
# Reset to clean state
rm -rf ~/.secondmem
mkdir -p ~/.secondmem

# Run tests with clean environment
go test ./...
```

### Isolated Test Execution

Each test gets isolated environment:

```go
func TestExample(t *testing.T) {
    // Create isolated temp directory
    tmpDir := t.TempDir()
    defer os.RemoveAll(tmpDir)
    
    // Set knowledge base to isolated path
    os.Setenv("SECONDMEM_PATH", tmpDir)
    
    // Run test in isolation
    // Changes don't affect system
}
```

### Test Database Reset

```go
func setupTestDB(t *testing.T) string {
    tmpDir := t.TempDir()
    
    // Create fresh KB structure
    os.Mkdir(filepath.Join(tmpDir, "knowledge"), 0755)
    os.Mkdir(filepath.Join(tmpDir, "logs"), 0755)
    
    // Create default files
    createDefaultFiles(tmpDir)
    
    return tmpDir
}
```

---

## 🤖 Mock Strategy

### LLM Provider Mocking

#### Mock Classification Responses

```go
type MockClassifier struct {
    responses map[string]string
}

func (m *MockClassifier) Classify(content string) string {
    // Deterministic responses for testing
    if strings.Contains(content, "AI") {
        return "ai-ml"
    }
    if strings.Contains(content, "startup") {
        return "startups"
    }
    return "personal"
}
```

#### Mock Synthesis Responses

```go
type MockSynthesizer struct {
    responses map[string]string
}

func (m *MockSynthesizer) Synthesize(query string, docs []string) string {
    // Return predictable synthesis for testing
    return fmt.Sprintf("Synthesis of %d documents: %s", 
        len(docs), strings.Join(docs, ", "))
}
```

### Provider Interface Mocking

```go
type MockLLMProvider struct {
    t *testing.T
    expectedCalls []Call
    callCount int
}

type Call struct {
    systemPrompt string
    userPrompt string
    response string
}

func (m *MockLLMProvider) Complete(sys, user string) (string, error) {
    if m.callCount >= len(m.expectedCalls) {
        m.t.Fatalf("Unexpected call to Complete")
    }
    
    call := m.expectedCalls[m.callCount]
    m.callCount++
    
    // Verify prompts if needed
    if m.systemPrompt != call.systemPrompt {
        m.t.Logf("System prompt mismatch")
    }
    
    return call.response, nil
}
```

### Error Scenario Mocks

```go
// Mock provider failures
type FailingLLMProvider struct{}

func (f *FailingLLMProvider) Complete(sys, user string) (string, error) {
    return "", fmt.Errorf("API rate limited")
}

// Mock timeouts
type SlowLLMProvider struct {
    delay time.Duration
}

func (s *SlowLLMProvider) Complete(sys, user string) (string, error) {
    time.Sleep(s.delay)
    return "response", nil
}
```

---

## 📋 Fixture Documentation

Each fixture should have documentation:

```markdown
# pmf-article.txt

## Purpose
Test content classification for business/startup topics

## Source
Marc Andreessen blog post on product-market fit

## Size
~300 lines

## Expected Classification
Directory: /startups/
File: pmf-frameworks.md

## Key Content Areas
- PMF definition
- How to identify PMF
- Common mistakes

## Related Fixtures
- startup-tweets.txt (related topic)
- meeting-summary.txt (mixed business content)

## Usage Example
```go
content := loadFixture("sample-content/pmf-article.txt")
kb.Ingest(content)
```

## Notes
- Well-structured content
- Good for happy path testing
- Contains business terminology
```

---

## 🔄 Test Data Lifecycle

### Creation Phase
```
Document → Fixture File → Test Code → CI/CD
```

### Maintenance Phase
- Review fixtures quarterly
- Update with new content types
- Remove obsolete fixtures
- Keep documentation current

### Retirement Phase
- Archive old fixtures
- Document why deprecated
- Ensure tests still pass

---

## 📊 Fixture Inventory

### By Type

| Type | Count | Location | Status |
|------|-------|----------|--------|
| Sample Content | 4 | `sample-content/` | Active |
| Edge Cases | 5 | `edge-cases/` | Active |
| Corrupted Data | 3 | `corrupted/` | Active |
| Pre-built KBs | 4 | `knowledge-bases/` | Active |
| Mock Responses | 3 | `mock-responses/` | Active |

### By Purpose

| Purpose | Fixture Count | Update Frequency |
|---------|--------------|------------------|
| Happy Path Testing | 8 | Quarterly |
| Error Handling | 5 | Monthly |
| Performance | 3 | Per release |
| Regression | 4 | Per issue fix |

---

## 🚀 Quick Reference

### Using Fixtures in Tests

```go
// Load sample content
content := loadFixture(t, "sample-content/pmf-article.txt")

// Use pre-built KB
kb := createFixtureKB(t, "knowledge-bases/populated")

// Use mock provider
provider := &MockLLMProvider{
    expectedCalls: []Call{
        {response: "ai-ml"},
    },
}

// Use temporary directory
tmpDir := t.TempDir()
```

### Fixture Loading Helper

```go
func loadFixture(t *testing.T, path string) string {
    content, err := os.ReadFile(filepath.Join("test/fixtures", path))
    if err != nil {
        t.Fatalf("Failed to load fixture: %v", err)
    }
    return string(content)
}
```

---

## 📈 Best Practices

1. **Keep fixtures small**: Easier to debug
2. **Name clearly**: Purpose obvious from name
3. **Document well**: Future self will thank you
4. **Version control**: Fixtures in git for reproducibility
5. **Isolate tests**: Each test independent
6. **Mock externals**: Only test your code
7. **Realistic data**: Representative scenarios
8. **Clean up**: Don't accumulate test files

---

*Maintain fixtures as living documentation of system behavior and expected outcomes.*