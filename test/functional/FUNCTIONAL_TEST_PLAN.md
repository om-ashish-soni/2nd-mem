# Functional Test Plan

**Document Version:** 1.0  
**Status:** Active  
**Last Updated:** 2026-04-04  
**Owner:** QA/QE Leadership  

Functional test plan for secondmem CLI commands and features. These tests verify that the application behaves correctly from a user's perspective.

---

## 📋 Table of Contents

1. [Test Scope](#test-scope)
2. [Test Coverage](#test-coverage)
3. [Test Cases by Feature](#test-cases-by-feature)
4. [Test Data & Fixtures](#test-data--fixtures)
5. [Test Execution](#test-execution)
6. [Pass/Fail Criteria](#passfail-criteria)

---

## 🔍 Test Scope

### Features Tested

- ✅ `secondmem init` - Knowledge base initialization
- ✅ `secondmem auth` - Authentication and provider configuration
- ✅ `secondmem ingest` - Content ingestion
- ✅ `secondmem ask` - Knowledge base querying
- ✅ `secondmem rebalance` - Knowledge base maintenance
- ✅ `secondmem tree` - Hierarchy visualization
- ✅ `secondmem stats` - Statistics reporting
- ✅ `secondmem validate` - Integrity checking

### User Workflows Tested

- Complete fresh start (init → auth → ingest → ask)
- Content ingestion from different sources
- Query and synthesis
- Knowledge base organization
- Error recovery and handling

---

## 📊 Test Coverage Matrix

### Command Coverage

| Command | Happy Path | Error Cases | Edge Cases | Automation |
|---------|-----------|------------|-----------|-----------|
| `init` | ✅ | ✅ | ✅ | Automated |
| `auth` | ✅ | ✅ | ✅ | Automated |
| `ingest` | ✅ | ✅ | ✅ | Automated |
| `ask` | ✅ | ✅ | ⚠️ | 80% Auto |
| `rebalance` | ✅ | ✅ | ✅ | Automated |
| `tree` | ✅ | ✅ | ✅ | Automated |
| `stats` | ✅ | ✅ | ✅ | Automated |
| `validate` | ✅ | ✅ | ✅ | Automated |

---

## 🧪 Test Cases by Feature

### 1. `secondmem init` - Initialization

#### TC-INIT-001: Fresh initialization with defaults
```
Precondition: No ~/.secondmem directory exists
Steps:
  1. Run: secondmem init
Expected:
  - ~/.secondmem/ directory created
  - skill.md file created with valid content
  - config.toml file created with defaults
  - knowledge/ directory created
  - knowledge/hierarchy.md created
  - logs/ directory created
Result: PASS/FAIL
```

#### TC-INIT-002: Initialize with custom path
```
Precondition: Custom directory path does not exist
Steps:
  1. Run: secondmem init --path /tmp/custom-kb
Expected:
  - /tmp/custom-kb/ directory created
  - All required files created at custom path
  - skill.md content correct
Result: PASS/FAIL
```

#### TC-INIT-003: Initialize when directory already exists
```
Precondition: ~/.secondmem/ already initialized
Steps:
  1. Run: secondmem init
Expected:
  - Success message or overwrite confirmation
  - Existing files preserved or backed up
  - No data loss
Result: PASS/FAIL
```

#### TC-INIT-004: Initialize with invalid path
```
Precondition: None
Steps:
  1. Run: secondmem init --path /root/protected/path
Expected:
  - Graceful error message
  - Error code returned
  - Knowledge base not created
Result: PASS/FAIL
```

#### TC-INIT-005: Verify skill.md content
```
Precondition: Fresh initialization
Steps:
  1. Initialize secondmem
  2. Read ~/.secondmem/skill.md
Expected:
  - Contains all required sections (Identity, Taxonomy, Rules)
  - Markdown properly formatted
  - No truncation or corruption
Result: PASS/FAIL
```

---

### 2. `secondmem auth` - Authentication

#### TC-AUTH-001: Configure OpenAI provider
```
Precondition: secondmem initialized, valid OpenAI key available
Steps:
  1. Run: secondmem auth openai
  2. Provide valid API key when prompted
  3. Run: secondmem auth status
Expected:
  - API key saved to config.toml
  - Status shows "openai" as active provider
  - Masked key displayed
Result: PASS/FAIL
```

#### TC-AUTH-002: Configure Anthropic provider
```
Precondition: secondmem initialized, valid Anthropic key available
Steps:
  1. Run: secondmem auth anthropic
  2. Provide valid API key
  3. Run: secondmem auth status
Expected:
  - Provider configured correctly
  - Config file updated
  - Status command reflects change
Result: PASS/FAIL
```

#### TC-AUTH-003: Switch active provider
```
Precondition: Multiple providers configured
Steps:
  1. Run: secondmem auth switch
  2. Select new provider from menu
Expected:
  - Active provider changed
  - Config.toml [model].provider updated
  - Confirmed in auth status
Result: PASS/FAIL
```

#### TC-AUTH-004: Invalid API key rejection
```
Precondition: secondmem initialized
Steps:
  1. Run: secondmem auth openai
  2. Provide invalid/malformed API key
Expected:
  - Error message on save attempt
  - Key not saved to config
  - User prompted to try again
Result: PASS/FAIL
```

#### TC-AUTH-005: GitHub Copilot OAuth flow
```
Precondition: GitHub account accessible
Steps:
  1. Run: secondmem auth github
  2. Complete device flow authorization
  3. Run: secondmem auth status
Expected:
  - Browser opens for authorization
  - Token obtained and saved
  - Copilot provider configured
Result: PASS/FAIL
```

---

### 3. `secondmem ingest` - Content Ingestion

#### TC-INGEST-001: Ingest plain text file
```
Precondition: 
  - secondmem initialized
  - Auth configured
  - sample.txt file created with content
Steps:
  1. Run: secondmem ingest sample.txt
Expected:
  - Content parsed successfully
  - Classification to appropriate directory
  - File created in ~/.secondmem/knowledge/[topic]/
  - hierarchy.md updated
  - No errors or warnings
Result: PASS/FAIL
```

#### TC-INGEST-002: Ingest direct string
```
Precondition: secondmem initialized and auth configured
Steps:
  1. Run: secondmem ingest "Airbnb found PMF by focusing on design"
Expected:
  - Content classified correctly
  - File created in knowledge base
  - Metadata added (source: direct, date, etc)
Result: PASS/FAIL
```

#### TC-INGEST-003: Duplicate content detection
```
Precondition: Content already ingested
Steps:
  1. Ingest same content again
Expected:
  - System detects duplicate
  - No duplicate file created
  - User informed about existing knowledge
  - Log indicates "DUPLICATE SKIPPED"
Result: PASS/FAIL
```

#### TC-INGEST-004: Ingest with automatic rebalance
```
Precondition: Multiple ingests will trigger split
Steps:
  1. Ingest multiple large content items
  2. Watch for file size exceeding 1116 lines
Expected:
  - File automatically splits into subdirectory
  - Themes identified correctly
  - New files created
  - hierarchy.md updated
  - Cross-references added
Result: PASS/FAIL
```

#### TC-INGEST-005: Invalid file handling
```
Precondition: None
Steps:
  1. Run: secondmem ingest /nonexistent/file.txt
Expected:
  - Error message: file not found
  - No knowledge base changes
  - Graceful failure
Result: PASS/FAIL
```

#### TC-INGEST-006: Empty file handling
```
Precondition: Empty file exists
Steps:
  1. Run: secondmem ingest empty.txt
Expected:
  - Graceful handling or warning
  - No corrupted files created
  - Clear error message
Result: PASS/FAIL
```

#### TC-INGEST-007: Large file ingestion
```
Precondition: File with >5000 lines exists
Steps:
  1. Run: secondmem ingest large-file.txt
Expected:
  - Content distilled/summarized
  - No single file exceeds 1116 lines
  - Split into multiple files
  - All content preserved
Result: PASS/FAIL
```

#### TC-INGEST-008: Topic classification accuracy
```
Precondition: Various content types available
Steps:
  1. Ingest AI/ML content
  2. Ingest startup content
  3. Ingest engineering content
  4. Check file locations
Expected:
  - AI/ML content → /ai-ml/ directory
  - Startup content → /startups/ directory
  - Engineering content → /engineering/ directory
Result: PASS/FAIL
```

---

### 4. `secondmem ask` - Query

#### TC-ASK-001: Basic query
```
Precondition: 
  - Knowledge base initialized
  - Multiple files ingested
Steps:
  1. Run: secondmem ask "What do I know about product-market fit?"
Expected:
  - Relevant information returned
  - Answer synthesized from knowledge base
  - Clear, readable response
Result: PASS/FAIL
```

#### TC-ASK-002: Query with citations
```
Precondition: Knowledge base with content
Steps:
  1. Run: secondmem ask --cite "What are startup strategies?"
Expected:
  - Answer provided
  - Sources cited with file paths
  - Sources are actual files with content
Result: PASS/FAIL
```

#### TC-ASK-003: Query with no matching knowledge
```
Precondition: Knowledge base without specific topic
Steps:
  1. Run: secondmem ask "What about quantum computing?"
Expected:
  - "Not found" message
  - Suggestion to ingest content
  - Related knowledge shown if available
Result: PASS/FAIL
```

#### TC-ASK-004: Complex synthesis query
```
Precondition: Multiple related documents ingested
Steps:
  1. Run: secondmem ask "Compare different startup frameworks"
Expected:
  - Information from multiple sources
  - Synthesis of different perspectives
  - Coherent response
Result: PASS/FAIL
```

#### TC-ASK-005: Empty query handling
```
Precondition: None
Steps:
  1. Run: secondmem ask ""
Expected:
  - Clear error message
  - No hallucination
  - Graceful failure
Result: PASS/FAIL
```

#### TC-ASK-006: Very long query
```
Precondition: None
Steps:
  1. Run: secondmem ask "Very long question with many clauses about various topics..."
Expected:
  - Query parsed correctly
  - Relevant answer despite length
  - No truncation
Result: PASS/FAIL
```

---

### 5. `secondmem rebalance` - Maintenance

#### TC-REBALANCE-001: Rebalance after large ingest
```
Precondition: File exceeds 1116 lines after ingest
Steps:
  1. Ingest large content
  2. Run: secondmem rebalance
Expected:
  - File identified as oversized
  - Split into subdirectory
  - New files created by theme
  - hierarchy.md regenerated
Result: PASS/FAIL
```

#### TC-REBALANCE-002: Dry-run mode
```
Precondition: Knowledge base needs rebalancing
Steps:
  1. Run: secondmem rebalance --dry-run
Expected:
  - Shows what changes would be made
  - No actual changes applied
  - Report of splits/merges identified
Result: PASS/FAIL
```

#### TC-REBALANCE-003: Cross-reference validation
```
Precondition: Knowledge base with cross-references
Steps:
  1. Manually delete a referenced file
  2. Run: secondmem rebalance
Expected:
  - Broken reference detected
  - Reference removed or updated
  - All remaining references valid
Result: PASS/FAIL
```

#### TC-REBALANCE-004: Hierarchy sync
```
Precondition: Manual file additions to knowledge base
Steps:
  1. Manually add files to directory
  2. Run: secondmem rebalance
Expected:
  - New files detected
  - hierarchy.md updated
  - Files now tracked
Result: PASS/FAIL
```

---

### 6. `secondmem tree` - Visualization

#### TC-TREE-001: Display full hierarchy
```
Precondition: Initialized knowledge base with content
Steps:
  1. Run: secondmem tree
Expected:
  - ASCII tree displayed
  - All directories shown
  - All files shown
  - Proper indentation
Result: PASS/FAIL
```

#### TC-TREE-002: Limited depth display
```
Precondition: Knowledge base with nested structure
Steps:
  1. Run: secondmem tree --depth 2
Expected:
  - Tree limited to 2 levels deep
  - Deeper levels not shown
  - Root and first level visible
Result: PASS/FAIL
```

#### TC-TREE-003: Empty knowledge base
```
Precondition: Fresh init, no content ingested
Steps:
  1. Run: secondmem tree
Expected:
  - Minimal tree showing only root
  - No errors
  - Clear empty state message
Result: PASS/FAIL
```

---

### 7. `secondmem stats` - Statistics

#### TC-STATS-001: Statistics reporting
```
Precondition: Knowledge base with content
Steps:
  1. Run: secondmem stats
Expected:
  - Total topics count
  - Total files count
  - Total lines count
  - Per-topic breakdown
  - Last ingested date
  - Last rebalanced date
Result: PASS/FAIL
```

#### TC-STATS-002: Stats for empty knowledge base
```
Precondition: Fresh initialization
Steps:
  1. Run: secondmem stats
Expected:
  - Zero counts for topics/files/lines
  - Graceful empty state
  - No errors
Result: PASS/FAIL
```

#### TC-STATS-003: Stats after rebalance
```
Precondition: Knowledge base with content
Steps:
  1. Note stats before rebalance
  2. Run: secondmem rebalance
  3. Run: secondmem stats again
Expected:
  - Statistics accurate after changes
  - File counts reflect splits/merges
  - Dates updated
Result: PASS/FAIL
```

---

### 8. `secondmem validate` - Integrity

#### TC-VALIDATE-001: Valid knowledge base
```
Precondition: Properly initialized knowledge base
Steps:
  1. Run: secondmem validate
Expected:
  - No errors reported
  - All checks pass
  - Clear success message
Result: PASS/FAIL
```

#### TC-VALIDATE-002: Detect missing hierarchy.md
```
Precondition: Delete hierarchy.md from subdirectory
Steps:
  1. Run: secondmem validate
Expected:
  - Missing hierarchy.md detected
  - Error message clear
  - Location indicated
Result: PASS/FAIL
```

#### TC-VALIDATE-003: Detect broken links
```
Precondition: Manual edit creating broken reference
Steps:
  1. Run: secondmem validate
Expected:
  - Broken links identified
  - Locations reported
  - Severity indicated
Result: PASS/FAIL
```

---

## 📦 Test Data & Fixtures

### Sample Content Files

Location: `test/fixtures/`

```
test/fixtures/
├── sample-content/
│   ├── pmf-article.txt
│   ├── startup-tweets.txt
│   ├── ml-research.txt
│   └── meeting-notes.txt
├── edge-cases/
│   ├── empty.txt
│   ├── very-long.txt
│   └── ambiguous.txt
└── corrupted/
    ├── invalid-utf8.txt
    └── truncated.txt
```

### Test Knowledge Base Factories

Functions to create consistent test environments:

```
- CreateEmptyKB() - Fresh knowledge base
- CreatePopulatedKB() - Pre-populated with samples
- CreateDirtyKB() - Requires rebalancing
- CreateCorruptedKB() - For error case testing
```

---

## 🚀 Test Execution

### Running Functional Tests

```bash
# All functional tests
go test -tags functional ./...

# Specific test
go test -run TC-INIT-001 -tags functional ./...

# With verbose output
go test -v -tags functional ./...

# Coverage report
go test -cover -tags functional ./...
```

### Test Environment Setup

```bash
# Create isolated test KB
export SECONDMEM_PATH=$(mktemp -d)
export SECONDMEM_PROVIDER=openai

# Run tests
go test -tags functional ./...

# Cleanup
rm -rf $SECONDMEM_PATH
```

---

## ✅ Pass/Fail Criteria

### Test Pass Criteria

- ✅ All expected outputs present
- ✅ No unexpected errors
- ✅ Files created/modified as expected
- ✅ Content integrity maintained
- ✅ Command exit code 0

### Test Fail Criteria

- ❌ Missing expected output
- ❌ Unexpected error messages
- ❌ File corruption or data loss
- ❌ Command exit code non-zero
- ❌ Non-deterministic results (flaky)

### Critical Pass Requirements

- 100% of TC-INIT-* tests pass
- 100% of TC-AUTH-* tests pass (for active providers)
- 100% of TC-INGEST-* tests pass
- 100% of TC-VALIDATE-* tests pass
- At least 90% of TC-ASK-* tests pass

---

## 📈 Test Metrics

| Metric | Target | Tracking |
|--------|--------|----------|
| **Test Pass Rate** | 100% | CI/CD logs |
| **Test Coverage** | >85% | Coverage reports |
| **Execution Time** | <5 min | CI/CD metrics |
| **Flaky Test Rate** | 0% | Test retries |

---

*This is a living document. Tests updated with each feature release.*