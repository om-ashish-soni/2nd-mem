# Testing Quick Reference

**One-page guide for running tests and checking quality.**

## 🚀 Quick Commands

### Run All Tests
```bash
go test ./...
```

### Run with Coverage
```bash
go test -cover ./...
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Run by Type
```bash
go test -short ./...              # Unit tests (fast)
go test -tags integration ./...   # Integration tests
go test -tags e2e ./...           # End-to-end tests
```

### Run Specific Test
```bash
go test -run TestName ./...
go test -run TC-INIT-001 ./...
```

### Check for Race Conditions
```bash
go test -race ./...
```

### Verbose Output
```bash
go test -v ./...
```

## ✅ Quality Checklist

Before Committing:
- [ ] `go test ./...` passes
- [ ] Coverage >85% (`go test -cover`)
- [ ] `go fmt` applied
- [ ] `go vet` passes

Before PR:
- [ ] All tests pass in CI
- [ ] Coverage report green
- [ ] Documentation updated
- [ ] No flaky test history

Before Release:
- [ ] Coverage >85%
- [ ] All tests: 100% pass
- [ ] E2E: 7/7 scenarios pass
- [ ] Manual testing: done
- [ ] Zero critical bugs

## 📊 Key Metrics

| Metric | Target | Check |
|--------|--------|-------|
| Coverage | >85% | `go test -cover` |
| Pass Rate | 100% | `go test -v` |
| Build Time | <5m | CI logs |
| Flaky Tests | <1% | CI history |

## 🔍 Debugging

### Test Fails Locally?
```bash
go test -v -run TestName ./...
# Add -race flag for race conditions
# Check test fixtures in test/fixtures/
```

### Coverage Low?
```bash
go test -cover ./... | grep coverage
# Find uncovered packages
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Tests Timeout?
```bash
go test -timeout 10s ./...
# Adjust timeout or profile slow tests
```

## 📁 Test Files

- Unit tests: `*_test.go` (in respective packages)
- Integration: `integration/` tag
- E2E: `e2e/` tag
- Fixtures: `test/fixtures/`

## 📚 Full Documentation

- [TESTING_STRATEGY.md](TESTING_STRATEGY.md) - Complete strategy
- [functional/FUNCTIONAL_TEST_PLAN.md](functional/FUNCTIONAL_TEST_PLAN.md) - Test cases
- [CI_CD_AUTOMATION_STRATEGY.md](CI_CD_AUTOMATION_STRATEGY.md) - CI/CD setup
- [QUALITY_METRICS_KPI.md](QUALITY_METRICS_KPI.md) - Metrics tracking

## 🆘 Help

Coverage unclear? Check: `go test -coverprofile=coverage.out` then `go tool cover -html=coverage.out`
Test failing? Run: `go test -v -run TestName ./...` for details
Need setup? See: `test/fixtures/TEST_DATA_STRATEGY.md`

---
*Quick reference only - see full docs for complete information*
