# secondmem CLI Testing Strategy

**Document Version:** 1.0  
**Status:** Active  
**Last Updated:** 2026-04-04  
**Owner:** QA/QE Leadership  

This document defines the comprehensive testing strategy for secondmem, a production-grade CLI tool. The strategy aligns with industry best practices for CLI testing, knowledge base validation, and LLM integration testing.

---

## 📋 Table of Contents

1. [Testing Philosophy](#testing-philosophy)
2. [Test Pyramid](#test-pyramid)
3. [Testing Scope](#testing-scope)
4. [Quality Goals](#quality-goals)
5. [Test Types](#test-types)
6. [Test Automation Strategy](#test-automation-strategy)
7. [Test Environment](#test-environment)
8. [Quality Metrics & KPIs](#quality-metrics--kpis)
9. [Risk Assessment](#risk-assessment)
10. [Test Execution](#test-execution)
11. [Issue Management](#issue-management)

---

## 🎯 Testing Philosophy

### Principles

1. **Deterministic**: Tests produce consistent results, not flaky
2. **Reproducible**: Any engineer can run tests and get same results
3. **Isolated**: Tests don't depend on each other or external systems
4. **Fast**: Feedback loops are quick (unit tests < 1s, integration < 30s)
5. **Comprehensive**: Cover happy path, edge cases, and failure scenarios
6. **Observable**: Clear logs and artifacts for debugging

### Why This Matters for secondmem

secondmem is an **agent-driven knowledge management system**:
- **Agent behavior** must be deterministic and consistent
- **Knowledge base** state must be reproducible across runs
- **LLM integration** needs careful testing despite non-determinism
- **File operations** must be safe and validated
- **Cross-platform** compatibility (Linux, macOS) critical

---

## 🔺 Test Pyramid

### Recommended Distribution

```
                    △
                   /E2E\        (Manual & Exploratory)
                  /     \       1-2% of tests, <1% automated
                 /-------\
                /Integration\  (Integration + API)
               /            \  15-20% of tests, automated
              /              \
             /------------------\
            /   Unit Tests        \  75-80% of tests, fully automated
           /                      \
          /________________________\
```

### By Test Type

| Test Type | % of Suite | Execution Time | Automation | Frequency |
|-----------|-----------|----------------|-----------|-----------|
| **Unit** | 75-80% | <1s per test | 100% | Every commit |
| **Integration** | 15-20% | 2-10s per test | 100% | Every commit |
| **E2E/Functional** | 2-5% | 10-60s per test | 50-80% | Pre-release |
| **Exploratory/Manual** | 1-2% | 30+ min | 0% | Per release cycle |

---

## 🔍 Testing Scope

### What We Test

#### ✅ In Scope
- **CLI Command Execution**: All commands and subcommands
- **Knowledge Base Operations**: Ingest, ask, rebalance, tree, stats, validate
- **File Operations**: Reading, writing, organizing markdown files
- **Cross-references**: Link creation, validation, and updates
- **Rebalance Logic**: Splits, merges, hierarchy updates
- **Error Handling**: Invalid inputs, auth failures, file errors
- **Data Integrity**: No data loss, consistency after operations
- **Provider Abstraction**: OpenAI, Anthropic, Groq integrations
- **Configuration**: Auth setup, provider switching
- **Help & Documentation**: Help text, command documentation

#### ⚠️ Partial Scope (Mocked LLM)
- **LLM Behavior**: Mock responses, ensure prompts are correct
- **Content Classification**: Test classification logic, not LLM accuracy
- **Synthesis**: Test response formatting, not factual accuracy

#### ❌ Out of Scope
- **LLM Accuracy**: Don't test if GPT-4o is smart (external system)
- **Performance**: Load testing, stress testing (separate performance testing)
- **UI**: No GUI testing (CLI only)
- **Platform-specific Edge Cases**: Windows issues (coming Phase 2)

---

## 🎯 Quality Goals

### Exit Criteria

| Metric | Target | Measurement |
|--------|--------|-------------|
| **Code Coverage** | >85% | Go tooling (`go test -cover`) |
| **Critical Path Coverage** | 100% | All core commands tested |
| **Test Pass Rate** | 100% | Zero flaky tests |
| **Issue Escape Rate** | <1% | Issues found in prod < 1% |
| **Test Execution Time** | <5 min | Full suite in CI |
| **Documentation Coverage** | 100% | All commands have tests |

### Quality Targets Per Release

- **Alpha**: >70% coverage, all commands have basic tests
- **Beta**: >80% coverage, happy path + major edge cases
- **GA**: >85% coverage, comprehensive edge cases and error paths

---

## 🧪 Test Types

### 1. Unit Tests

**What**: Test individual functions in isolation

**Examples**:
- File naming validation
- Kebab-case checking
- Hierarchy parsing
- JSON unmarshalling
- Configuration parsing

**Tools**: Go's built-in `testing` package

**Characteristics**:
- No file system access (mock where needed)
- No LLM calls (mocked)
- Fast (<100ms per test)
- 75-80% of test suite

### 2. Integration Tests

**What**: Test interactions between components

**Examples**:
- Ingest flow: parse → classify → write → hierarchy update
- Query flow: navigate → select → synthesize
- Rebalance: split oversized files, detect merges
- Auth: configure provider, update config file
- Hierarchy: read and regenerate structure

**Characteristics**:
- Real file system operations (isolated temp directory)
- Mocked LLM (controlled responses)
- 2-10 seconds per test
- 15-20% of test suite

### 3. Functional Tests

**What**: Test user-facing features end-to-end

**Examples**:
- Full ingest workflow with real content
- Query with multiple files
- Rebalance with file splitting
- Auth configuration and switching
- Tree visualization
- Validation and stats

**Characteristics**:
- Isolated test knowledge bases
- Real file operations
- Mocked external services (LLM)
- 10-60 seconds per test
- 2-5% of test suite

### 4. Exploratory/Manual Tests

**What**: Creative testing to find unexpected issues

**Scope**:
- Unusual input combinations
- Performance under stress
- Real LLM behavior (not mocked)
- Cross-platform compatibility
- User experience validation

**Frequency**: Per release cycle

---

## 🤖 Test Automation Strategy

### Automation Pyramid

```
100% Test Code Coverage
        ↑
        │ All tests automated in CI
        │
        ├─ Unit Tests (automated)
        │
        ├─ Integration Tests (automated)
        │
        ├─ Functional Tests (80% automated, 20% manual)
        │
        ├─ E2E Tests (50% automated, 50% manual)
        │
        └─ Exploratory (0% automated, 100% manual)
```

### What Gets Automated

| Category | Automated | Reason |
|----------|-----------|--------|
| **Happy Path** | 100% | Deterministic, repeatable |
| **Error Cases** | 100% | Critical for reliability |
| **Edge Cases** | 90% | Most are deterministic |
| **Performance** | 20% | Variance in CI/CD |
| **UX/Usability** | 10% | Requires human judgment |

### Automation Tools

- **Unit Testing**: Go `testing` package
- **Integration**: Custom test harness + Go tests
- **CLI Testing**: bats-core (Bash testing framework) or Go subprocess calls
- **Mocking**: Mock LLM responses via interfaces
- **File System**: Temporary directories with `t.TempDir()`
- **CI/CD**: GitHub Actions (pre-configured)

---

## 🏗️ Test Environment

### Local Development

```bash
# Run all tests
go test ./...

# Run with coverage
go test -cover ./...

# Run specific test
go test -run TestName ./...

# Verbose output
go test -v ./...
```

### Test Isolation

- **Temporary Directories**: Each test uses `t.TempDir()` for file ops
- **Fresh Config**: Config reset per test
- **No Shared State**: Tests don't affect each other
- **Cleanup**: Automatic via test framework

### Mocked External Services

```go
// Mock LLM Provider
type MockLLMProvider struct {
    responses map[string]string
}

func (m *MockLLMProvider) Complete(sys, user string) (string, error) {
    return m.responses[user], nil
}
```

### Test Data

- **Fixtures**: Pre-built test content in `test/fixtures/`
- **Factories**: Functions to generate test data
- **Seeds**: Reproducible data generation
- **Real Examples**: From `docs/` directory

---

## 📊 Quality Metrics & KPIs

### Primary Metrics

| Metric | Target | Frequency | Owner |
|--------|--------|-----------|-------|
| **Code Coverage** | >85% | Every commit | Engineering |
| **Test Pass Rate** | 100% | Every commit | QA/QE |
| **Test Execution Time** | <5 min | Every commit | DevOps |
| **Critical Bug Escape Rate** | <0.5% | Per release | QA Lead |
| **Issue Resolution Time** | <48h | Per issue | Engineering |

### Secondary Metrics

| Metric | Measurement | Target |
|--------|-------------|--------|
| **Test Stability (Flakiness)** | Failures per 100 runs | <1 |
| **Test Maintenance Cost** | Days/month updating tests | <2 |
| **Documentation Quality** | Coverage of test scenarios | 100% |
| **Regression Detection** | Issues found by regression tests | >90% |

### Tracking & Reporting

- **CI/CD Dashboard**: GitHub Actions summary
- **Coverage Reports**: Generated per commit
- **Test Reports**: HTML artifacts in CI
- **Metrics Dashboard**: Weekly QA metrics review
- **Retrospectives**: Post-release quality reviews

---

## ⚠️ Risk Assessment

### High-Risk Areas (Require Extra Testing)

| Risk | Impact | Mitigation |
|------|--------|-----------|
| **Agent Behavior** | Content misclassification | Mock LLM, test classification logic |
| **File Corruption** | Data loss | Atomic operations, backup tests |
| **Cross-references** | Broken links | Validation tests, rebalance coverage |
| **LLM Provider Failures** | Ingest/query failures | Fallback testing, provider mock tests |
| **Knowledge Base Scaling** | Performance degradation | Split/merge logic tests, large KB scenarios |

### Medium-Risk Areas

| Risk | Mitigation |
|------|-----------|
| **Configuration Issues** | Config validation, provider switching tests |
| **Cross-platform Issues** | CI/CD on multiple OS, path handling tests |
| **Hierarchy Corruption** | Hierarchy regeneration tests, validation |

### Low-Risk Areas

| Risk | Mitigation |
|------|-----------|
| **Help Text Display** | Documentation snapshot tests |
| **CLI Argument Parsing** | Cobra framework handles (tested by Cobra) |

---

## 🚀 Test Execution

### Local Development Workflow

```bash
# Before committing
go test -cover ./...              # All tests with coverage
go test -v ./...                  # Verbose for debugging
secondmem --help                  # Smoke test

# Specific test suites
go test ./cmd/...                 # CLI command tests
go test ./agent/...               # Business logic tests
go test ./providers/...           # LLM provider tests
```

### CI/CD Pipeline

```yaml
On: push to main or PR
├── Lint (golangci-lint)
├── Unit Tests (go test)
├── Integration Tests (go test -tags integration)
├── Coverage Check (>85%)
├── Build Artifact
└── Deployment (if all pass)
```

### Pre-Release Checklist

- [ ] Code coverage >85%
- [ ] All tests pass locally and in CI
- [ ] Integration tests pass
- [ ] E2E tests pass (manual + automated)
- [ ] Documentation updated
- [ ] Release notes prepared
- [ ] Regression test suite passed

---

## 🐛 Issue Management

### Bug Severity Levels

| Severity | Impact | Response | Resolution SLA |
|----------|--------|----------|-----------------|
| **P0 Critical** | Complete functionality loss | Fix immediately | <4 hours |
| **P1 High** | Major feature broken | Fix this sprint | <48 hours |
| **P2 Medium** | Feature degraded | Fix next sprint | <1 week |
| **P3 Low** | Minor issue | Backlog | As time permits |

### Test-Driven Bug Fixing

1. **Reproduce**: Write test case that reproduces bug
2. **Verify**: Test fails (proves bug exists)
3. **Fix**: Implement fix
4. **Verify**: Test passes (proves fix works)
5. **Regression**: Add test to prevent recurrence

### Issue Tracking

- **Format**: GitHub Issues
- **Labels**: `bug`, `type:test-failure`, `priority:P0-P3`
- **Triage**: Weekly QA review
- **Communication**: Slack notifications for P0/P1

---

## 📈 Continuous Improvement

### Monthly Review

- Coverage trends
- Flaky test analysis
- Test maintenance burden
- Automation ROI

### Quarterly Goals

- Increase coverage to 90%
- Reduce flaky tests to 0
- Implement new test categories
- Reduce test execution time by 20%

### Learning & Development

- QA training on CLI testing patterns
- Automation skill development
- Tool evaluation and adoption
- Knowledge sharing sessions

---

## 📚 References & Resources

### Industry Standards
- [Go Testing Best Practices](https://golang.org/doc/effective_go#testing)
- [CLI Testing Practices](https://bats-core.readthedocs.io/)
- [Test Pyramid Concept](https://martinfowler.com/bliki/TestPyramid.html)

### Internal References
- [docs/](../../docs/) - Product documentation
- [CONTRIBUTING.md](../../CONTRIBUTING.md) - Developer guide
- Test fixtures: `test/fixtures/`

---

## 🔐 Approval & Sign-Off

- **Product Manager**: _______________  Date: _______
- **QA/QE Lead**: _______________  Date: _______
- **Engineering Lead**: _______________  Date: _______

---

*This is a living document. Update regularly as the project evolves. Last reviewed: 2026-04-04*