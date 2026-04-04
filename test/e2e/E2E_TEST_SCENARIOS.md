# End-to-End Test Scenarios

**Document Version:** 1.0  
**Status:** Active  
**Last Updated:** 2026-04-04  
**Owner:** QA/QE Leadership  

End-to-end test scenarios for secondmem. These represent real user workflows from start to finish.

---

## 📋 Table of Contents

1. [E2E Test Philosophy](#e2e-test-philosophy)
2. [Real User Workflows](#real-user-workflows)
3. [Success Metrics](#success-metrics)
4. [Test Execution](#test-execution)

---

## 🎯 E2E Test Philosophy

E2E tests validate complete user journeys:
- **User perspective**: What matters to the user
- **Happy path + exceptions**: Normal use + error cases
- **Real conditions**: As close to production as possible
- **Complete workflows**: Start to finish

---

## 👥 Real User Workflows

### E2E-001: Researcher Building ML Knowledge Base

**User Profile**: ML researcher collecting papers and insights

**Scenario**:
```
Goal: Build comprehensive ML knowledge base for later synthesis

Steps:
  1. Initialize secondmem
  2. Configure OpenAI auth
  3. Ingest 10 ML research summaries
  4. Ask "What are the key neural network architectures?"
  5. Check tree structure
  6. Ask "Compare attention mechanisms"
  7. Export/view knowledge structure
  8. Validate everything persisted

Expected Outcomes:
  ✅ All content organized under /ai-ml/
  ✅ Cross-references created between related papers
  ✅ Queries return accurate synthesis
  ✅ Files properly split if any exceed limits
  ✅ Knowledge base searchable
```

**Test Data**:
- 10 ML research paper summaries
- Mix of vision, NLP, reinforcement learning
- Some overlapping concepts

**Assertions**:
- All files in correct directory
- Proper cross-references
- Query accuracy >80%
- No data loss
- Performance acceptable (query <5s)

---

### E2E-002: Startup Advisor Building Framework Library

**User Profile**: Early-stage startup advisor building frameworks

**Scenario**:
```
Goal: Organize startup advice, frameworks, and case studies for consulting

Steps:
  1. Initialize and configure
  2. Ingest 20 startup articles
    - PMF frameworks (3 files)
    - Fundraising playbooks (4 files)
    - Growth strategies (5 files)
    - People/Culture (3 files)
    - Metrics and KPIs (5 files)
  3. Trigger rebalancing
  4. Explore structure with tree
  5. Query: "What's my advice on hiring?"
  6. Query: "Compare seed vs Series A?"
  7. Ask for citations
  8. Run validation
  9. Generate stats

Expected Outcomes:
  ✅ Content organized by topic
  ✅ Subtopics created if any exceed limits
  ✅ Cross-references between related frameworks
  ✅ Complex queries synthesize correctly
  ✅ All data persists after rebalance
```

**Test Data**:
- 20 startup-focused articles
- Mix of frameworks, case studies, principles
- Some contradictory advice

**Assertions**:
- Files in /startups/ with subtopic organization
- Rebalance handles growth smoothly
- Queries find relevant content
- Citations accurate
- Validation passes 100%

---

### E2E-003: Engineer Building System Design Knowledge

**User Profile**: Senior engineer building system design reference

**Scenario**:
```
Goal: Build searchable reference for system design patterns

Steps:
  1. Setup secondmem
  2. Configure Anthropic (different provider)
  3. Ingest 15 system design notes
    - Database patterns (5 files)
    - API design (4 files)
    - Scalability patterns (3 files)
    - Security considerations (3 files)
  4. Ask: "How do I design for high availability?"
  5. Ask: "Compare SQL vs NoSQL trade-offs"
  6. Query with citations
  7. Add 5 more articles
  8. Rebalance
  9. Re-query to verify nothing broke

Expected Outcomes:
  ✅ Knowledge organized under /engineering/
  ✅ Clear answers with examples
  ✅ Citations point to relevant files
  ✅ Rebalance successful with no data loss
  ✅ New content integrated smoothly
```

**Test Data**:
- 20 engineering-focused articles total
- Real architectural patterns
- Some specialized domains (databases, security)

**Assertions**:
- All files in correct category
- Queries return design patterns
- Rebalance maintains integrity
- Query performance acceptable
- No file corruption

---

### E2E-004: Personal Knowledge Management

**User Profile**: Individual managing personal learning

**Scenario**:
```
Goal: Capture learning from books, articles, and experiences

Steps:
  1. Initialize knowledge base
  2. Configure auth (Groq - free tier)
  3. Ingest from diverse sources:
    - Book summaries (5)
    - Podcast notes (3)
    - Twitter insights (5)
    - Personal experiences (3)
    - Blog posts (4)
  4. Query: "What have I learned about productivity?"
  5. Query: "Summarize AI insights"
  6. Query: "What's my philosophy on work?"
  7. Export knowledge structure
  8. Switch providers (to OpenAI)
  9. Re-query to verify change works

Expected Outcomes:
  ✅ Content classified correctly across topics
  ✅ Cross-domain queries work
  ✅ Personal insights captured accurately
  ✅ Provider switch seamless
  ✅ All content findable
```

**Test Data**:
- 20 diverse content items
- Mix of sources and formats
- Personal reflections

**Assertions**:
- Content organized into appropriate topics
- Cross-topic queries possible
- Provider switch maintains functionality
- No data loss during provider change
- All content indexed and queryable

---

### E2E-005: Large Knowledge Base Stress

**User Profile**: Power user with large accumulated knowledge base

**Scenario**:
```
Goal: Verify system handles scale

Steps:
  1. Create knowledge base with 100+ files
  2. Trigger multiple rebalances
  3. Verify file splits occur at 1116 lines
  4. Query across large KB
  5. Run validation
  6. Check stats
  7. Measure performance

Expected Outcomes:
  ✅ No performance degradation
  ✅ Splits happen automatically
  ✅ Cross-topic queries still accurate
  ✅ Validation completes without errors
  ✅ Stats accurate
  ✅ Query time <10s
```

**Test Data**:
- 150+ files across all topics
- Mix of small and large files
- Deep nesting (up to 4 levels)

**Assertions**:
- Tree displays correctly
- Splits happen properly
- Queries remain accurate
- Validation passes
- No memory leaks
- Performance acceptable

---

### E2E-006: Error Recovery & Corruption

**User Profile**: User encountering issues

**Scenario**:
```
Goal: Verify system recovers from errors gracefully

Steps:
  1. Build knowledge base with content
  2. Simulate errors:
    - Delete a hierarchy.md
    - Break a cross-reference
    - Create invalid file
    - Manual file corruption
  3. Run validate
  4. Run rebalance
  5. Verify recovery
  6. Query to ensure functionality

Expected Outcomes:
  ✅ Validation detects all errors
  ✅ Rebalance fixes issues
  ✅ No data loss
  ✅ Functionality restored
  ✅ Clear recovery path shown to user
```

**Test Data**:
- Healthy knowledge base
- Manually corrupted

**Assertions**:
- Validation catches issues
- Rebalance fixes issues
- No permanent data loss
- System remains functional
- Clear error messages

---

### E2E-007: Multi-Provider Migration

**User Profile**: User switching LLM providers

**Scenario**:
```
Goal: Verify seamless provider switching

Steps:
  1. Initialize with OpenAI
  2. Ingest 20 files
  3. Query and note results
  4. Switch to Anthropic
  5. Query same questions
  6. Switch to Groq
  7. Query again
  8. Switch back to OpenAI

Expected Outcomes:
  ✅ All providers work
  ✅ Knowledge base unchanged
  ✅ Query results similar (may vary)
  ✅ No data loss
  ✅ Seamless switching
```

**Test Data**:
- Mix of content types
- 20 files across topics

**Assertions**:
- Auth changes persist
- Knowledge base unchanged
- All providers functional
- Queries return results
- No data corruption

---

## 📊 Success Metrics

### Per-Workflow Metrics

| Metric | Target |
|--------|--------|
| **Pass Rate** | 100% |
| **Data Integrity** | 100% (no loss) |
| **Query Accuracy** | >80% |
| **Performance** | <10s per operation |
| **Error Recovery** | 100% |
| **Flakiness** | <1% |

### Overall E2E Metrics

| Category | Target |
|----------|--------|
| **Happy Path Success** | 100% |
| **Error Recovery** | 100% |
| **Data Persistence** | 100% |
| **Cross-Feature Integration** | 100% |

---

## 🚀 Test Execution

### Running E2E Tests

```bash
# All E2E tests
go test -tags e2e ./...

# Specific E2E scenario
go test -run E2E-001 -tags e2e ./...

# With real LLM (not mocked)
go test -tags e2e,integration ./... -real-llm

# Performance profiling
go test -tags e2e -cpuprofile=cpu.prof ./...
```

### E2E Test Setup

```bash
# With fixture data
SECONDMEM_TEST_DATA=examples go test -tags e2e ./...

# With multiple providers
SECONDMEM_TEST_PROVIDERS="openai,anthropic,groq" go test -tags e2e ./...

# Verbose with logging
go test -tags e2e -v -log-level=debug ./...
```

### Manual E2E Testing

For aspects best tested manually:

```bash
# Real LLM interaction
SECONDMEM_USE_REAL_LLM=true go test -tags e2e ./...

# Interactive testing
secondmem init
secondmem auth openai
# Manually ingest various content types
# Manually query and verify responses
# Manually test provider switching
```

---

## 📋 Checklist for E2E Test Pass

### Pre-Test
- [ ] Clean system state
- [ ] Valid auth credentials available
- [ ] Test data prepared
- [ ] Performance baselines set

### During Test
- [ ] All steps execute without error
- [ ] Data persists between steps
- [ ] Queries return relevant results
- [ ] No crashes or hangs

### Post-Test
- [ ] Knowledge base in consistent state
- [ ] Validation passes
- [ ] Performance acceptable
- [ ] Cleanup completed
- [ ] Logs reviewed for issues

---

## 🔄 Continuous E2E Testing

### CI/CD Integration

```yaml
name: E2E Tests
on:
  schedule:
    - cron: '0 2 * * *'  # Nightly
  workflow_dispatch:     # Manual trigger

jobs:
  e2e:
    runs-on: ubuntu-latest
    strategy:
      matrix:
        provider: [openai, anthropic, groq]
    steps:
      - uses: actions/checkout@v2
      - uses: actions/setup-go@v2
      - run: go test -tags e2e -env PROVIDER=${{ matrix.provider }} ./...
      - uses: actions/upload-artifact@v2
        if: failure()
        with:
          name: e2e-logs-${{ matrix.provider }}
          path: ~/.secondmem/logs/
```

### Performance Regression Tests

```bash
# Compare performance against baseline
go test -tags e2e -bench -benchmem ./... | \
  compare -base=baseline.txt
```

---

## 📝 Test Execution Report Template

```markdown
# E2E Test Execution Report

**Date**: YYYY-MM-DD  
**Environment**: Linux/macOS, Go 1.21  
**Executed By**: [Name]  

## Results Summary
- Total Scenarios: 7
- Passed: [X/7]
- Failed: [Y/7]
- Skipped: [Z/7]

## Scenario Results
- [ ] E2E-001: Researcher ML KB - PASS/FAIL
- [ ] E2E-002: Startup Advisor - PASS/FAIL
- [ ] E2E-003: Engineer Design KB - PASS/FAIL
- [ ] E2E-004: Personal Learning - PASS/FAIL
- [ ] E2E-005: Large KB Stress - PASS/FAIL
- [ ] E2E-006: Error Recovery - PASS/FAIL
- [ ] E2E-007: Multi-Provider - PASS/FAIL

## Performance Metrics
- Avg Query Time: [Xs]
- Avg Ingest Time: [Xs]
- Rebalance Time: [Xs]

## Issues Found
- [List any issues]

## Sign-Off
QA Lead: ________________  Date: _______
```

---

*E2E tests validate real user workflows. Run these before every major release to ensure user satisfaction.*