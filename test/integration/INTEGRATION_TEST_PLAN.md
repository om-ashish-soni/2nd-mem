# Integration Test Plan

**Document Version:** 1.0  
**Status:** Active  
**Last Updated:** 2026-04-04  
**Owner:** QA/QE Leadership  

Integration test plan for secondmem. These tests verify interactions between components and complex workflows.

---

## 📋 Table of Contents

1. [Integration Test Scope](#integration-test-scope)
2. [Component Interactions](#component-interactions)
3. [Workflow Testing](#workflow-testing)
4. [Data Persistence Tests](#data-persistence-tests)
5. [Error Handling](#error-handling)
6. [Cross-Component Tests](#cross-component-tests)
7. [Test Implementation Guide](#test-implementation-guide)

---

## 🔍 Integration Test Scope

### Components Under Test

1. **CLI Layer** → **Config System**
2. **Config System** → **Knowledge Base**
3. **Knowledge Base** → **Agent Logic**
4. **Agent Logic** → **LLM Providers** (Mocked)
5. **Knowledge Base** → **File System**
6. **Hierarchy Navigation** → **Query Synthesis**

### What Integration Tests Cover

✅ Multi-step workflows  
✅ State persistence across commands  
✅ File system interactions  
✅ Configuration management  
✅ Error recovery  
✅ Data integrity  

---

## 🔗 Component Interactions

### 1. Init → Auth → Ingest Workflow

```
secondmem init
    ↓
Creates ~/.secondmem/
    ↓
secondmem auth openai
    ↓
Saves config.toml
    ↓
secondmem ingest file.txt
    ↓
Reads config for auth
Reads skill.md for rules
Creates knowledge base files
```

#### IT-INIT-AUTH-001: Complete initialization chain
```
Precondition: Clean system
Steps:
  1. secondmem init
  2. Verify ~/.secondmem/ created
  3. secondmem auth openai
  4. Verify config.toml has key
  5. secondmem auth status
Expected:
  - All directories created
  - Auth configured
  - Status shows openai active
  - No errors at any step
Result: PASS/FAIL
```

#### IT-INIT-AUTH-002: Auth before init
```
Precondition: No ~/.secondmem/
Steps:
  1. secondmem auth openai (without init)
Expected:
  - Graceful error
  - Suggestion to run init first
  - No corrupted state
Result: PASS/FAIL
```

---

### 2. Ingest → Hierarchy Update → Rebalance

```
secondmem ingest content.txt
    ↓
Parse content (parsers/)
    ↓
Classify via LLM (agent/ingest.go)
    ↓
Create/update .md file (knowledge/)
    ↓
Update hierarchy.md (agent/hierarchy.go)
    ↓
Add cross-references (agent/crossref.go)
    ↓
Trigger rebalance (agent/rebalance.go)
    ↓
Validate structure (agent/validate.go)
```

#### IT-INGEST-HIERARCHY-001: Ingest updates hierarchy
```
Precondition: Empty knowledge base
Steps:
  1. Ingest "AI concepts"
  2. Check /ai-ml/hierarchy.md created
  3. Check entry added for file
  4. Check root hierarchy.md updated
Expected:
  - Hierarchy accurately reflects content
  - Cross-references created
  - All hierarchies valid
Result: PASS/FAIL
```

#### IT-INGEST-REBALANCE-001: Ingest triggers rebalance
```
Precondition: None
Steps:
  1. Ingest content repeatedly until file >1116 lines
  2. Verify file split
  3. Verify hierarchies updated
  4. Verify cross-references updated
Expected:
  - File split correctly
  - No data loss
  - Structure remains valid
Result: PASS/FAIL
```

---

### 3. Query → Navigation → Synthesis

```
secondmem ask "question"
    ↓
Read root hierarchy.md
    ↓
LLM selects relevant directories
    ↓
Read directory hierarchies
    ↓
LLM selects relevant files
    ↓
Read selected .md files
    ↓
LLM synthesizes answer
    ↓
Return result with citations
```

#### IT-QUERY-NAVIGATION-001: Query navigates hierarchy correctly
```
Precondition: Multi-topic knowledge base
Steps:
  1. Ingest AI/ML content to /ai-ml/
  2. Ingest startup content to /startups/
  3. Ask about startups
  4. Ask about AI/ML
Expected:
  - Queries return appropriate answers
  - Citations from correct directories
  - No cross-contamination
Result: PASS/FAIL
```

#### IT-QUERY-SYNTHESIS-001: Query synthesizes across files
```
Precondition: Related files across multiple documents
Steps:
  1. Ingest multiple related articles
  2. Query for synthesis
Expected:
  - Answer combines multiple sources
  - Citations show multiple files
  - Synthesis is coherent
Result: PASS/FAIL
```

---

### 4. Config → Provider Selection

```
config.toml
    ↓
[model].provider = "openai"
    ↓
secondmem ingest/ask
    ↓
Load correct provider
    ↓
Use appropriate LLM
```

#### IT-CONFIG-PROVIDER-001: Provider switching affects operations
```
Precondition: Multiple providers configured
Steps:
  1. Configure OpenAI as active
  2. Ingest content
  3. Switch to Anthropic
  4. Ingest similar content
Expected:
  - Both contents ingested successfully
  - Operations use correct provider
  - Config changes persist
Result: PASS/FAIL
```

---

## 🔄 Workflow Testing

### Complete User Journeys

#### ITW-001: Fresh Start to First Query
```
User Journey:
  1. Install secondmem
  2. Run secondmem init
  3. Configure auth (openai)
  4. Ingest first article
  5. Ask question about it
  6. Check tree structure
  7. Check stats

Assertions:
  - Everything succeeds
  - Knowledge base organized
  - Query returns relevant answer
  - Stats accurate
Result: PASS/FAIL
```

#### ITW-002: Multiple Ingests and Organization
```
User Journey:
  1. Ingest 5 startup articles
  2. Ingest 3 AI/ML papers
  3. Ingest 2 engineering notes
  4. Ask cross-domain query
  5. Run rebalance
  6. Check no data loss

Assertions:
  - All content ingested
  - Properly classified
  - Cross-domain query works
  - Rebalance completes
Result: PASS/FAIL
```

#### ITW-003: Knowledge Base Growth and Scaling
```
User Journey:
  1. Ingest articles (5, 10, 20, 50 items)
  2. Monitor performance
  3. Check for splits
  4. Validate structure after each batch
  5. Run comprehensive rebalance

Assertions:
  - Performance acceptable
  - Splits occur at >1116 lines
  - Hierarchies stay valid
  - Queries still accurate
Result: PASS/FAIL
```

#### ITW-004: Error Recovery
```
User Journey:
  1. Ingest content
  2. Manually corrupt a file
  3. Run validate (shows errors)
  4. Run rebalance
  5. Validate again (should pass)

Assertions:
  - Errors detected
  - Rebalance fixes issues
  - No data loss
Result: PASS/FAIL
```

---

## 💾 Data Persistence Tests

### File System Interactions

#### IT-DATA-001: Ingest persists to disk
```
Precondition: None
Steps:
  1. secondmem ingest content.txt
  2. Kill the process (if possible)
  3. secondmem ask about content
Expected:
  - Content saved to disk
  - Query finds content
  - No lost data
Result: PASS/FAIL
```

#### IT-DATA-002: Hierarchy updates persist
```
Precondition: None
Steps:
  1. Ingest content
  2. Check hierarchy.md exists
  3. Restart system (simulate)
  4. Run secondmem tree
Expected:
  - hierarchy.md unchanged
  - Structure consistent
Result: PASS/FAIL
```

#### IT-DATA-003: Configuration persists
```
Precondition: None
Steps:
  1. secondmem auth openai
  2. Provide key
  3. Restart/rerun
  4. secondmem auth status
Expected:
  - Config file saved
  - Provider still active
  - Key unchanged
Result: PASS/FAIL
```

#### IT-DATA-004: Cross-references persist
```
Precondition: Content with cross-refs
Steps:
  1. Ingest content A
  2. Ingest related content B (creates cross-refs)
  3. Check files contain links
  4. Verify links on disk
Expected:
  - All cross-refs written to disk
  - Links valid after restart
Result: PASS/FAIL
```

---

## 🚨 Error Handling

### Failure Recovery

#### IT-ERROR-001: LLM provider failure
```
Precondition: LLM provider mock returns error
Steps:
  1. Configure invalid provider key
  2. Try to ingest
Expected:
  - Clear error message
  - No partial files created
  - Knowledge base unchanged
Result: PASS/FAIL
```

#### IT-ERROR-002: File system error recovery
```
Precondition: None
Steps:
  1. Ingest content
  2. Make knowledge directory read-only
  3. Try to update/ingest
Expected:
  - Error detected
  - Clear error message
  - Rollback attempted
  - Knowledge base not corrupted
Result: PASS/FAIL
```

#### IT-ERROR-003: Invalid input handling
```
Precondition: None
Steps:
  1. Try ingest with null/empty content
  2. Try query with special characters
  3. Try configure with invalid key
Expected:
  - All handled gracefully
  - Clear error messages
  - No crashes
Result: PASS/FAIL
```

#### IT-ERROR-004: Partial operation failure
```
Precondition: Multiple files being processed
Steps:
  1. Start large batch ingest
  2. Simulate failure mid-operation
Expected:
  - Remaining operations continue
  - Partially successful operations logged
  - Knowledge base consistent
Result: PASS/FAIL
```

---

## 🔗 Cross-Component Tests

### Component Dependency Chain

#### IT-CROSS-001: Config → Auth → Provider
```
Steps:
  1. Verify config.toml structure
  2. Set auth via CLI
  3. Verify config updated
  4. Verify provider works
Expected:
  - Config structure valid
  - Auth persisted
  - Provider responds
Result: PASS/FAIL
```

#### IT-CROSS-002: Knowledge → Hierarchy → Query
```
Steps:
  1. Create knowledge files
  2. Verify hierarchy reflects them
  3. Query for content
Expected:
  - Files tracked in hierarchy
  - Queries find content
  - Navigation correct
Result: PASS/FAIL
```

#### IT-CROSS-003: Ingest → Split → Hierarchy → Query
```
Steps:
  1. Ingest content (large)
  2. Trigger split
  3. Verify new hierarchy
  4. Query new structure
Expected:
  - Split successful
  - Hierarchy updated
  - Queries still work
Result: PASS/FAIL
```

#### IT-CROSS-004: Agent Constitution → Ingest Logic
```
Steps:
  1. Modify skill.md taxonomy
  2. Ingest content
  3. Verify content goes to correct category
Expected:
  - Agent reads skill.md
  - Ingest follows rules
  - Content classified correctly
Result: PASS/FAIL
```

---

## 🧪 Test Implementation Guide

### Test Structure

```go
func TestIngestToQueryIntegration(t *testing.T) {
    // Setup: Create isolated test environment
    tmpDir := t.TempDir()
    kb := createTestKB(tmpDir)
    
    // Execute: Run workflow
    content := "AI concepts and transformers..."
    kb.Ingest(content)
    
    // Verify: Check results
    question := "What about transformers?"
    answer, sources := kb.Ask(question)
    
    // Assert
    if !strings.Contains(answer, "transformer") {
        t.Errorf("Answer missing expected content")
    }
    if len(sources) == 0 {
        t.Errorf("No sources returned")
    }
}
```

### Test Fixtures

```
test/fixtures/integration/
├── sample-kb/           # Pre-built test KBs
│   ├── empty/
│   ├── populated/
│   └── complex/
├── test-content/        # Content for ingestion
├── expected-results/    # Expected outputs
└── mocks/               # Mock LLM responses
```

### Assertion Patterns

```go
// File existence
assert.FileExists(t, filepath.Join(tmpDir, "hierarchy.md"))

// File content
content := readFile(t, filepath.Join(tmpDir, "file.md"))
assert.Contains(t, content, "expected text")

// State validation
assert.Equal(t, "openai", config.Model.Provider)

// Multi-step workflow
err := kb.Init()
assert.NoError(t, err)
err = kb.Ingest(content)
assert.NoError(t, err)
```

---

## 📊 Test Execution Plan

### Running Integration Tests

```bash
# All integration tests
go test -tags integration ./...

# Specific integration test
go test -run IT-INGEST-HIERARCHY -tags integration ./...

# With race detection
go test -race -tags integration ./...

# Coverage
go test -cover -tags integration ./...
```

### Continuous Integration

```yaml
name: Integration Tests
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v2
      - uses: actions/setup-go@v2
        with:
          go-version: 1.21
      - run: go test -tags integration -cover ./...
      - run: go test -race -tags integration ./...
```

---

## ✅ Pass/Fail Criteria

### Integration Test Pass
- ✅ All workflow steps succeed
- ✅ Data persisted correctly
- ✅ Components communicate properly
- ✅ State remains consistent
- ✅ No partial failures

### Integration Test Fail
- ❌ Any workflow step fails
- ❌ Data loss or corruption
- ❌ Inconsistent state
- ❌ Component communication breaks
- ❌ Flaky results

### Critical Requirements
- 100% of init-auth-ingest chain tests pass
- 100% of data persistence tests pass
- 100% of error recovery tests pass
- 100% of cross-component tests pass

---

## 📈 Metrics

| Metric | Target |
|--------|--------|
| **Pass Rate** | 100% |
| **Execution Time** | <30s per test |
| **Code Coverage** | >90% for integration scenarios |
| **Flakiness** | 0% |

---

*Integration tests verify that secondmem components work together correctly. Update these tests when adding new features or modifying component interactions.*