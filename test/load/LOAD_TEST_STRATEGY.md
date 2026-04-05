# secondmem Load & Stress Test Strategy

**Version:** 1.0  
**Date:** 2026-04-05  
**Owner:** Tech Lead  
**Branch:** feature/hybrid-knowledge-graph  
**Status:** Ready for AI Agent Implementation

---

## Table of Contents

1. [Why Load Testing secondmem is Unique](#why-load-testing-secondmem-is-unique)
2. [Best Datasets in the World for This Tool](#best-datasets-in-the-world-for-this-tool)
3. [Corpus Structure](#corpus-structure)
4. [Test Phases](#test-phases)
5. [Knowledge Structure Analysis Protocol](#knowledge-structure-analysis-protocol)
6. [Best Practices for Every Load Test Run](#best-practices-for-every-load-test-run)
7. [Graph Integrity Validation Checklist](#graph-integrity-validation-checklist)
8. [Metrics to Collect](#metrics-to-collect)
9. [Step-by-Step Implementation Guide for AI Agent](#step-by-step-implementation-guide-for-ai-agent)
10. [Pass / Fail Criteria](#pass--fail-criteria)
11. [Known Critical Risks to Stress-Test](#known-critical-risks-to-stress-test)
12. [Feedback and Enhancement Loop](#feedback-and-enhancement-loop)

---

## Why Load Testing secondmem is Unique

secondmem is not a typical CRUD API. It is an **agent-driven knowledge accumulation system** where:

- Every `ingest` call triggers LLM classification, file writes, hierarchy updates, cross-reference linking, and optionally a file split
- The **knowledge graph (SQLite FTS5)** must stay consistent with the filesystem at all times
- **Auto-rebalance** rewrites files, merges, and splits based on accumulated load
- **Query quality degrades** if cross-references are missing or hierarchy.md is stale
- A known critical bug (from code review, April 2026) drops 15-50% of nodes during graph rebuild under load

Load testing here means: **verify correctness under volume, not just performance under throughput.**

---

## Best Datasets in the World for This Tool

The secondmem knowledge system has 9 canonical domains:
`/ai-ml/`, `/startups/`, `/engineering/`, `/productivity/`, `/mental-models/`, `/people-insights/`, `/research/`, `/business/`, `/personal/`

The ideal dataset maximizes: domain coverage, content-length diversity, cross-domain overlap, and duplicate/conflict density.

### Tier 1 — Primary Dataset (Best Overall)

#### Wikipedia Featured Articles Subset (CC-BY-SA 4.0)
- **Why best**: 60M+ articles, every domain covered, structured prose, well-sourced, real cross-references
- **Coverage**: All 9 domains in one source
- **Size range**: 500–15,000 words per article (tests both normal ingest and auto-split at 1116 lines)
- **How to get**: Use the `wikitextparser` or download pre-extracted JSON from:
  - https://huggingface.co/datasets/wikimedia/wikipedia (HuggingFace, CC-BY-SA)
  - Mirror: https://dumps.wikimedia.org/enwiki/latest/ (raw XML)
- **Recommended subset** (200 articles):
  - 25 articles × 8 domains + 25 cross-domain articles
  - See `corpus/wikipedia-article-list.txt` for curated list

### Tier 2 — Domain-Specific Champions

#### AI/ML Domain: arXiv CS Abstracts
- **Dataset**: Cornell University arXiv Dataset (Kaggle)
  - URL: https://www.kaggle.com/datasets/Cornell-University/arxiv
  - License: CC0 (public domain)
- **Why**: 2.1M paper abstracts in cs.LG, cs.AI, cs.DS — dense technical, real citations
- **Use**: 50 abstracts from cs.LG (2023–2025), 50 from cs.AI
- **Content length**: 150–350 words (short-form ingest path)
- **Key stress**: Cross-references between ML papers that cite the same foundational work

#### Startups/Business Domain: Paul Graham Essays
- **Source**: http://www.paulgraham.com/articles.html (public, no commercial restriction for research)
- **Why**: The canonical startup wisdom corpus. 200+ essays, 500–15,000 words, heavy cross-references between ideas
- **Use**: 30 essays covering PMF, distribution, hiring, fundraising, cities, hackers
- **Key stress**: Multiple essays on the same topic (e.g., "startups" appears in 50+ essays) → tests dedup and merge logic

#### Engineering Domain: The Architecture of Open Source Applications
- **Source**: https://aosabook.org/en/ (CC-BY, free to use)
- **Why**: Long-form engineering chapters (5,000–20,000 words) → guaranteed to trigger file split
- **Use**: 10 chapters from Vol 1 and Vol 2
- **Key stress**: Forces the 1116-line split path, tests split-then-query consistency

#### Mental Models / People Insights: Farnam Street Blog
- **Source**: https://fs.blog/articles/ (public posts)
- **Why**: Mental models, decision-making frameworks, cognitive biases — dense cross-references to psychology and business
- **Use**: 30 articles on first-principles, inversion, second-order effects
- **Key stress**: Content that should classify into BOTH `/mental-models/` and `/people-insights/` — tests boundary classification

#### Research Domain: PubMed Abstracts (NCBI)
- **Source**: https://pubmed.ncbi.nlm.nih.gov/download/ (public domain)
  - Programmatic: https://eutils.ncbi.nlm.nih.gov/entrez/eutils/
- **Why**: Scientific abstracts, highly structured, domain-specific vocabulary
- **Use**: 40 abstracts from neuroscience + 40 from behavioral economics
- **Key stress**: Tests `/research/` vs `/mental-models/` classification ambiguity

#### Productivity Domain: James Clear Blog
- **Source**: https://jamesclear.com/articles (public blog posts)
- **Why**: Habit formation content heavily overlaps with mental-models and personal domains — maximum cross-domain stress
- **Use**: 20 articles on habits, systems, identity

### Tier 3 — Edge Case Generators (Synthetic)

These do not exist online — generate them using `corpus/generate_corpus.go`:

| Generator | Purpose | Count |
|-----------|---------|-------|
| Near-duplicate pairs | Tests dedup at 80% similarity threshold | 20 pairs |
| Exact duplicate pairs | Tests exact dedup path | 10 pairs |
| Conflicting-fact pairs | Tests conflict detection markers | 15 pairs |
| 1200-line monster files | Forces auto-split (threshold: 1116 lines) | 5 files |
| 3-word micro inputs | Tests minimum viable ingest | 20 items |
| Unicode/multilingual | Tests non-ASCII file handling | 10 files |
| Cross-domain anchors | Content explicitly mentioning multiple domains | 15 files |

### Dataset Summary

| Source | Domain | Files | Approx Words | Priority |
|--------|--------|-------|-------------|----------|
| Wikipedia (200 articles) | All 9 | 200 | ~500K | P0 |
| Paul Graham Essays | startups, engineering | 30 | ~150K | P0 |
| arXiv CS Abstracts | ai-ml, research | 100 | ~35K | P0 |
| AOSA Book Chapters | engineering | 10 | ~100K | P1 |
| Farnam Street | mental-models, people | 30 | ~90K | P1 |
| PubMed Abstracts | research, people | 80 | ~28K | P1 |
| James Clear Blog | productivity, personal | 20 | ~40K | P1 |
| Synthetic Generators | all edge cases | 95 | ~30K | P0 |
| **TOTAL** | | **565 files** | **~973K words** | |

---

## Corpus Structure

```
test/load/corpus/
├── README.md                     # How to download/generate each dataset
├── generate_corpus.go            # Synthetic corpus generator (Go)
├── wikipedia-article-list.txt    # 200 curated Wikipedia article titles/URLs
├── download_datasets.sh          # Automated download script for Tier 1 + 2
│
├── tier1-wikipedia/              # 200 Wikipedia articles
│   ├── ai-ml/                    # 25 articles (GPT, Neural Networks, Transformers...)
│   ├── startups/                 # 25 articles (Y Combinator, PMF, Sequoia...)
│   ├── engineering/              # 25 articles (MapReduce, Kubernetes, Git...)
│   ├── productivity/             # 25 articles (GTD, Pomodoro, Flow state...)
│   ├── mental-models/            # 25 articles (Cognitive bias, Bayesian, Feynman...)
│   ├── people-insights/          # 25 articles (Psychology, Leadership, Motivation...)
│   ├── research/                 # 25 articles (Scientific method, peer review...)
│   ├── business/                 # 25 articles (Porter's Five Forces, BCG matrix...)
│   └── cross-domain/             # 25 articles (AI startups, Engineer founders...)
│
├── tier2-domain-specific/        # Domain champions
│   ├── paul-graham-essays/       # 30 essays
│   ├── arxiv-abstracts/          # 100 abstracts
│   ├── aosa-chapters/            # 10 chapters
│   ├── farnam-street/            # 30 articles
│   ├── pubmed-abstracts/         # 80 abstracts
│   └── james-clear/              # 20 articles
│
└── tier3-synthetic/              # Generated edge cases
    ├── near-duplicates/          # 20 pairs (40 files)
    ├── exact-duplicates/         # 10 pairs (20 files)
    ├── conflicting-facts/        # 15 pairs (30 files)
    ├── monster-files/            # 5 files >1116 lines
    ├── micro-inputs/             # 20 tiny files
    ├── unicode/                  # 10 multilingual files
    └── cross-domain-anchors/     # 15 cross-domain files
```

---

## Test Phases

### Phase 0: Environment Setup (Prerequisite)

**Goal**: Fresh isolated knowledge base, verified working binary

```bash
# 1. Build fresh binary
cd /path/to/secondmem && go build -o secondmem .

# 2. Create isolated test knowledge base (DO NOT use ~/.secondmem)
export SECONDMEM_KB_PATH=/tmp/secondmem-load-test-$(date +%s)
mkdir -p $SECONDMEM_KB_PATH

# 3. Initialize with mock provider (no real LLM calls)
SECONDMEM_KB=$SECONDMEM_KB_PATH ./secondmem init

# 4. Verify binary works
./secondmem --version
./secondmem stats

# 5. Record baseline
./secondmem graph stats > test/load/results/baseline.txt
./secondmem validate >> test/load/results/baseline.txt
```

**Pass criteria**: Binary builds, init succeeds, stats shows 0 files, 0 nodes

---

### Phase 1: Warm-Up Load (10 files)

**Goal**: Verify all 9 domain classification paths work correctly

**Dataset**: 1 file per domain from Tier 1 Wikipedia + 1 cross-domain

**Script**: `test/load/scripts/phase1_warmup.sh`

**Steps**:
```bash
# Ingest 1 file per domain
for domain_file in test/load/corpus/tier1-wikipedia/*/[first-file].txt; do
  ./secondmem ingest "$domain_file"
  sleep 1  # let filesystem settle
done

# Validate after each ingest
./secondmem validate
./secondmem graph validate
./secondmem stats
```

**Assertions after Phase 1**:
- [ ] 9 domain directories created in knowledge base
- [ ] 9 hierarchy.md files exist (root + 8 domain dirs)
- [ ] Graph node count = file count (no phantom nodes)
- [ ] `secondmem graph validate` reports 0 discrepancies
- [ ] `secondmem ask "what do you know about AI?"` returns relevant answer
- [ ] All 10 files appear in `secondmem tree`

---

### Phase 2: Volume Load — Single Domain Deep Dive (50 files)

**Goal**: Stress a single domain until auto-split triggers; verify split consistency

**Dataset**: 50 Paul Graham essays into `/startups/` domain

**Why**: PG essays are well-known to reference each other — maximum cross-reference density in one domain

**Steps**:
```bash
# Ingest all PG essays sequentially
for essay in test/load/corpus/tier2-domain-specific/paul-graham-essays/*.txt; do
  echo "Ingesting: $essay"
  time ./secondmem ingest "$essay"
done

# Record state after all ingests
./secondmem stats > test/load/results/phase2_stats.txt
./secondmem tree >> test/load/results/phase2_stats.txt
./secondmem graph stats >> test/load/results/phase2_stats.txt
./secondmem validate >> test/load/results/phase2_stats.txt
./secondmem graph validate >> test/load/results/phase2_stats.txt
```

**Assertions after Phase 2**:
- [ ] At least one file split occurred (files > 1116 lines get split)
- [ ] After split: original file deleted, subdirectory created with hierarchy.md
- [ ] After split: cross-references pointing to split files were updated (no dead links)
- [ ] `secondmem rebalance --dry-run` shows no additional splits needed
- [ ] Graph node count matches filesystem file count exactly
- [ ] Query `"what is product-market fit"` returns synthesized answer from multiple files
- [ ] No data corruption in FTS index (node count == FTS count in `graph validate`)

---

### Phase 3: Cross-Domain Stress (200 files across all domains)

**Goal**: Maximum classification diversity; test cross-reference creation between domains

**Dataset**: 25 files × 8 domains from Tier 1 Wikipedia

**Steps**:
```bash
# Ingest all domains in random order to simulate real-world usage
find test/load/corpus/tier1-wikipedia -name "*.txt" | shuf | while read f; do
  ./secondmem ingest "$f"
done

# Run full analysis
./secondmem stats > test/load/results/phase3_stats.txt
./secondmem tree --depth 3 >> test/load/results/phase3_stats.txt
./secondmem graph stats >> test/load/results/phase3_stats.txt
./secondmem validate >> test/load/results/phase3_stats.txt
./secondmem graph validate >> test/load/results/phase3_stats.txt
./secondmem rebalance --dry-run >> test/load/results/phase3_stats.txt
```

**Cross-Domain Query Battery** (run all 20 queries, record answers):
```bash
QUERIES=(
  "What is the relationship between AI and startup fundraising?"
  "How do mental models apply to engineering decisions?"
  "What do I know about distributed systems?"
  "Summarize everything about productivity frameworks"
  "How does cognitive bias affect business strategy?"
  "What are the key insights about deep learning research?"
  "How do successful founders think about product decisions?"
  "What is the connection between stoicism and startup resilience?"
  "Explain transformer architectures and their business applications"
  "What do I know about Y Combinator?"
)

for q in "${QUERIES[@]}"; do
  echo "=== QUERY: $q ===" >> test/load/results/phase3_queries.txt
  ./secondmem ask "$q" --cite >> test/load/results/phase3_queries.txt
  echo "" >> test/load/results/phase3_queries.txt
done
```

**Assertions after Phase 3**:
- [ ] All 9 domain directories populated
- [ ] Cross-domain queries return answers pulling from 2+ different domain directories
- [ ] `--cite` flag correctly lists source files
- [ ] Zero broken cross-references in `secondmem validate`
- [ ] Graph has edges between cross-domain files (check `secondmem graph connections <file>`)
- [ ] Rebalance dry-run shows no critical issues

---

### Phase 4: Deduplication & Conflict Stress (40 near-duplicate + 30 conflict pairs)

**Goal**: Verify dedup (exact + similarity) and conflict detection work correctly at scale

**Dataset**: Tier 3 synthetic — near-duplicates, exact duplicates, conflicting-facts

**Steps**:
```bash
# Test 1: Exact duplicates — should be silently skipped
echo "=== EXACT DUPLICATE TEST ===" > test/load/results/phase4_dedup.txt
for f in test/load/corpus/tier3-synthetic/exact-duplicates/*_original.txt; do
  ./secondmem ingest "$f"  # first ingest
done
for f in test/load/corpus/tier3-synthetic/exact-duplicates/*_duplicate.txt; do
  output=$(./secondmem ingest "$f" 2>&1)
  echo "$output" >> test/load/results/phase4_dedup.txt
  # Should print "Duplicate content detected..."
done

# Test 2: Near-duplicates — should append to existing file with similarity notice
echo "=== NEAR-DUPLICATE TEST ===" >> test/load/results/phase4_dedup.txt
for f in test/load/corpus/tier3-synthetic/near-duplicates/*.txt; do
  ./secondmem ingest "$f"
done

# Test 3: Conflicting facts — should add <!-- CONFLICT --> markers
echo "=== CONFLICT TEST ===" >> test/load/results/phase4_dedup.txt
for f in test/load/corpus/tier3-synthetic/conflicting-facts/*.txt; do
  ./secondmem ingest "$f"
done

# Validate conflict markers exist in knowledge files
grep -r "CONFLICT" ~/.secondmem/knowledge/ >> test/load/results/phase4_dedup.txt
```

**Assertions after Phase 4**:
- [ ] Exact duplicates: `ingest` prints "Duplicate content detected" and skips — file count unchanged
- [ ] Near-duplicates (>80% similar): `ingest` prints similarity % and appends — file count same or slightly higher
- [ ] Conflicting facts: `<!-- CONFLICT:` markers appear in affected knowledge files
- [ ] `secondmem validate` shows no broken links after dedup operations
- [ ] Graph node count still matches filesystem count (dedup doesn't break graph)

---

### Phase 5: File Split Stress (5 monster files)

**Goal**: Verify the 1116-line auto-split path is fully correct end-to-end

**Dataset**: Tier 3 synthetic — 5 files with 1,200–2,500 lines each

**Steps**:
```bash
for f in test/load/corpus/tier3-synthetic/monster-files/*.txt; do
  echo "=== Ingesting monster file: $f ===" >> test/load/results/phase5_split.txt
  wc -l "$f" >> test/load/results/phase5_split.txt
  
  ./secondmem ingest "$f"
  
  echo "After ingest:" >> test/load/results/phase5_split.txt
  ./secondmem tree --depth 4 >> test/load/results/phase5_split.txt
  ./secondmem graph stats >> test/load/results/phase5_split.txt
  ./secondmem validate >> test/load/results/phase5_split.txt
  ./secondmem graph validate >> test/load/results/phase5_split.txt
done
```

**Assertions after Phase 5**:
- [ ] Each monster file produces a subdirectory with 2-4 theme files
- [ ] Original oversized file is DELETED (not left behind)
- [ ] Split subdirectory has its own hierarchy.md
- [ ] Parent hierarchy.md references the new subdirectory (not the deleted file)
- [ ] Cross-references to the original file now point to split pieces or subdirectory
- [ ] `secondmem ask` about content from the original file still returns correct answers
- [ ] Graph nodes for split files exist; node for original file is removed

---

### Phase 6: Full Corpus Stress Test (565 files)

**Goal**: Maximum volume — trigger every code path multiple times, find emergent failures

**Dataset**: All Tier 1 + Tier 2 + Tier 3 combined

**Steps**:
```bash
# Ingest all files in random order
find test/load/corpus -name "*.txt" | shuf > test/load/ingest-order.txt

start_time=$(date +%s)
total=0
failed=0

while IFS= read -r f; do
  total=$((total+1))
  if ! ./secondmem ingest "$f" >> test/load/results/phase6_ingest.log 2>&1; then
    failed=$((failed+1))
    echo "FAILED: $f" >> test/load/results/phase6_failures.txt
  fi
  
  # Validate graph every 50 ingests
  if (( total % 50 == 0 )); then
    echo "=== Checkpoint at $total files ===" >> test/load/results/phase6_checkpoints.txt
    ./secondmem graph validate >> test/load/results/phase6_checkpoints.txt
    ./secondmem stats >> test/load/results/phase6_checkpoints.txt
  fi
done < test/load/ingest-order.txt

end_time=$(date +%s)
echo "Total: $total, Failed: $failed, Time: $((end_time-start_time))s" >> test/load/results/phase6_summary.txt

# Final full validation
./secondmem stats > test/load/results/phase6_final.txt
./secondmem tree --depth 4 >> test/load/results/phase6_final.txt
./secondmem graph stats >> test/load/results/phase6_final.txt
./secondmem validate >> test/load/results/phase6_final.txt
./secondmem graph validate >> test/load/results/phase6_final.txt
./secondmem rebalance --dry-run >> test/load/results/phase6_final.txt
```

**Full Query Battery after Phase 6** (30 queries across all domains):
```bash
# Run all Phase 3 queries PLUS 10 additional synthesis queries
./secondmem ask "What are the top 5 most important things I know about AI?" --cite
./secondmem ask "Compare different approaches to startup fundraising" --cite
./secondmem ask "What engineering practices should every startup follow?" --cite
./secondmem ask "Summarize the key mental models for decision-making" --cite
./secondmem ask "What do the best researchers have in common?" --cite
```

**Assertions after Phase 6**:
- [ ] Ingest failure rate < 2% (at most 11 of 565 files fail)
- [ ] Graph node count is within 5% of filesystem file count (known rebuild bug tolerance)
- [ ] All 9 domain directories have files
- [ ] `secondmem validate` shows dead-link rate < 5% of total cross-references
- [ ] Query response time < 30 seconds for any single query (hierarchy traversal path)
- [ ] Graph search path (FTS) returns results for 90%+ of domain-specific queries
- [ ] No panic or crash in any command

---

### Phase 7: Rebalance Stress (Post Phase 6)

**Goal**: Verify the 7-check rebalance sweeps the corrupted/unbalanced state from Phase 6

**Steps**:
```bash
# Dry run first
./secondmem rebalance --dry-run > test/load/results/phase7_dryrun.txt

# Count issues
grep "needs split\|Orphaned\|Dead link\|Broken\|not listed\|Potential merge\|not in root" \
  test/load/results/phase7_dryrun.txt | wc -l

# Run actual rebalance
./secondmem rebalance > test/load/results/phase7_rebalance.txt

# Validate AFTER rebalance
./secondmem validate > test/load/results/phase7_post_validate.txt
./secondmem graph validate >> test/load/results/phase7_post_validate.txt
./secondmem graph rebuild  # rebuild graph to fix any FTS inconsistencies
./secondmem graph validate >> test/load/results/phase7_post_validate.txt

# Re-run all 30 queries — results should be BETTER after rebalance
./secondmem ask "What is the most important thing I know about startups?" --cite
```

**Assertions after Phase 7**:
- [ ] Zero orphaned files after rebalance
- [ ] Zero dead links after rebalance
- [ ] Hierarchy completeness: all files listed in their directory hierarchy.md
- [ ] Root hierarchy lists all topic directories
- [ ] Graph validate after `graph rebuild` shows 0 discrepancies
- [ ] Query answers after rebalance reference more source files than before (better cross-refs)

---

## Knowledge Structure Analysis Protocol

**Run this analysis after EVERY phase. Do not skip.**

### 1. Directory Health Check
```bash
# Count files per domain
for dir in ai-ml startups engineering productivity mental-models people-insights research business personal; do
  count=$(find $KB_PATH/knowledge/$dir -name "*.md" 2>/dev/null | wc -l)
  echo "$dir: $count files"
done

# Check every directory has hierarchy.md
find $KB_PATH/knowledge -type d | while read d; do
  if [ ! -f "$d/hierarchy.md" ]; then
    echo "MISSING hierarchy.md: $d"
  fi
done
```

### 2. File Size Distribution
```bash
# Find any files still over the limit (should be 0 after rebalance)
find $KB_PATH/knowledge -name "*.md" | while read f; do
  lines=$(wc -l < "$f")
  if [ $lines -gt 1116 ]; then
    echo "OVERSIZED ($lines lines): $f"
  fi
done

# Distribution histogram
find $KB_PATH/knowledge -name "*.md" -not -name "hierarchy.md" | \
  xargs wc -l | sort -n | awk '{
    if ($1 < 100) small++;
    else if ($1 < 500) medium++;
    else if ($1 < 1116) large++;
    else oversized++;
  } END {
    print "Small (<100 lines):", small;
    print "Medium (100-500):", medium;
    print "Large (500-1116):", large;
    print "Oversized (>1116):", oversized;
  }'
```

### 3. Cross-Reference Density
```bash
# Count total cross-references in the knowledge base
grep -r "\[.*\](.*\.md)" $KB_PATH/knowledge --include="*.md" | \
  grep -v "hierarchy.md" | wc -l

# Find files with zero cross-references (should be < 10%)
total=$(find $KB_PATH/knowledge -name "*.md" -not -name "hierarchy.md" | wc -l)
no_xref=$(find $KB_PATH/knowledge -name "*.md" -not -name "hierarchy.md" | \
  while read f; do
    if ! grep -q "\[.*\](.*\.md)" "$f"; then echo "$f"; fi
  done | wc -l)
echo "Files without cross-references: $no_xref / $total"
```

### 4. Graph Consistency Check
```bash
./secondmem graph stats      # nodes, edges, FTS entries
./secondmem graph validate   # node/FTS parity, orphaned edges, SQLite integrity

# Node/file count parity
nodes=$(./secondmem graph stats | grep "Nodes:" | awk '{print $2}')
files=$(find $KB_PATH/knowledge -name "*.md" -not -name "hierarchy.md" | wc -l)
echo "Graph nodes: $nodes, Filesystem files: $files, Diff: $((nodes-files))"
```

### 5. Query Smoke Test
```bash
# Run these 5 queries after every phase — track answer quality degradation/improvement
./secondmem ask "What is machine learning?" --cite
./secondmem ask "How do startups find product-market fit?" --cite
./secondmem ask "What are the best productivity systems?" --cite
./secondmem ask "What cross-domain connections exist in my knowledge?" --cite
./secondmem ask "Summarize the most important engineering principles" --cite
```

Record:
- Time taken (wall clock)
- Number of source files cited
- Whether answer is relevant or nonsensical

---

## Best Practices for Every Load Test Run

### Before You Start
1. **Use an isolated KB path** — never run load tests against `~/.secondmem`. Use `/tmp/secondmem-loadtest-<timestamp>/`
2. **Record the git commit** — `git rev-parse HEAD` into results
3. **Snapshot the binary** — copy the binary being tested; do not rebuild mid-test
4. **Set deterministic mock provider** — use `MockProvider` for phases 0–5 to eliminate LLM variance; use real provider only in Phase 6 final query battery
5. **Enable verbose logging** — set `SECONDMEM_LOG_LEVEL=debug` to capture all agent decisions
6. **Clear graph.db before each phase** — `./secondmem graph rebuild` at phase start

### During Each Phase
1. **Checkpoint validate every 50 ingests** — catch corruption early, not at the end
2. **Record wall-clock time per ingest** — detect performance regression as KB grows
3. **Log every failed ingest** — capture error + file path + file size
4. **Never ignore warnings** — LLM parse failures in ingest are silent by default; grep logs for `WARN`
5. **Check filesystem state before querying** — run `validate` before `ask` to ensure you're testing on valid state

### After Each Phase
1. **Run the 5-query smoke test** — answers should improve as corpus grows
2. **Run full validate + graph validate** — non-negotiable
3. **Save ALL output** — results/, logs/, and tree snapshots to `test/load/results/phase{N}/`
4. **Compare graph node count to filesystem file count** — difference > 5% is a critical finding
5. **Document anomalies immediately** in `docs/feedback/` — do not defer

### What "Good" Looks Like at Scale
- After 100 files: Query answers reference 3–5 source files; cross-references link across 2+ domains
- After 300 files: 3–5 auto-splits have occurred; hierarchy is 2–3 levels deep in dense domains
- After 565 files: Rebalance finds and fixes < 15% of total files; query synthesis improves over single-file answers

---

## Graph Integrity Validation Checklist

Run after every phase. Record pass/fail for each.

```
[ ] Node count == Filesystem .md file count (excluding hierarchy.md)
[ ] FTS count == Node count (no phantom FTS entries)
[ ] Zero orphaned edges (edges pointing to deleted nodes)
[ ] SQLite PRAGMA integrity_check returns "ok"
[ ] graph validate returns "Graph is consistent"
[ ] No WAL file larger than 100MB (WAL bloat = uncommitted transactions)
[ ] graph.db file size < 500MB (for 565 files, should be ~50-100MB)
[ ] After graph rebuild: validate shows same results as before rebuild
[ ] Queries return different results before vs after rebuild ONLY IF rebuild fixed something
```

---

## Metrics to Collect

Record these in `test/load/results/metrics.csv`:

```csv
phase,files_ingested,ingest_success_rate,avg_ingest_time_ms,total_kb_files,graph_nodes,fts_count,node_file_delta,broken_links,orphaned_files,oversized_files,cross_refs_total,splits_triggered,merges_triggered,query_avg_time_ms,query_files_cited_avg
```

Example:
```csv
phase1,10,100%,4500,10,10,10,0,0,0,0,3,0,0,8200,2.1
phase2,50,98%,5200,47,47,47,0,2,0,2,8,1,3,9100,3.4
```

---

## Step-by-Step Implementation Guide for AI Agent

The following steps are in order. Complete each step fully before moving to the next.

### Step 1: Create Corpus Generator

**File to create**: `test/load/corpus/generate_corpus.go`

This Go program generates the Tier 3 synthetic corpus. It must produce:

- `near-duplicates/`: 20 pairs of files where second file is first file with 20% of sentences changed. Both files discuss same topic.
- `exact-duplicates/`: 10 pairs where second file is byte-for-byte copy of first with same content.
- `conflicting-facts/`: 15 pairs where second file asserts the opposite of a fact in the first (e.g., "Company X was founded in 2010" vs "Company X was founded in 2015")
- `monster-files/`: 5 text files each containing 1200–2500 lines of coherent content about a single topic (use lorem ipsum-style academic text)
- `micro-inputs/`: 20 files each containing 10-30 words on a single factual statement
- `unicode/`: 10 files mixing English with Japanese, Arabic, Chinese, or Spanish content
- `cross-domain-anchors/`: 15 files that explicitly mention topics from 2+ different domains

**Run with**: `go run test/load/corpus/generate_corpus.go --output test/load/corpus/tier3-synthetic/`

### Step 2: Create Wikipedia Article List

**File to create**: `test/load/corpus/wikipedia-article-list.txt`

Format: one Wikipedia article title per line, grouped by domain, 25 per domain.

Example for ai-ml domain:
```
# ai-ml (25 articles)
Transformer (machine learning)
GPT-4
Attention mechanism
Backpropagation
Convolutional neural network
...
```

For each domain include articles that cross-reference each other (e.g., "Startup" + "Y Combinator" + "Paul Graham" all cross-reference).

### Step 3: Create Download Script

**File to create**: `test/load/corpus/download_datasets.sh`

This bash script downloads datasets using only standard tools (curl, wget, python3).

For Wikipedia: Use the Wikipedia REST API which requires no auth:
```bash
# Download Wikipedia article as plain text
curl "https://en.wikipedia.org/w/api.php?action=query&titles=<TITLE>&prop=extracts&format=json&explaintext=1" \
  | python3 -c "import sys,json; data=json.load(sys.stdin); print(list(data['query']['pages'].values())[0]['extract'])"
```

For arXiv: Use the arXiv API (no auth required):
```bash
curl "https://export.arxiv.org/api/query?search_query=cat:cs.LG&start=0&max_results=50" \
  | python3 -c "..." # extract abstracts
```

For Paul Graham: Scrape essays.paulgraham.com (public HTML, no robots.txt restriction for research)

### Step 4: Create Phase Scripts

**Files to create**: `test/load/scripts/phase{0-7}.sh`

Each script implements exactly the steps described in the Test Phases section above. Each script must:
- Accept `--kb-path` argument for the isolated knowledge base path
- Accept `--binary` argument for the secondmem binary to use
- Write all output to `test/load/results/phase{N}/`
- Exit with code 1 if any assertion fails
- Print a PASS/FAIL summary at the end

### Step 5: Create Run-All Orchestrator

**File to create**: `test/load/scripts/run_all_phases.sh`

Runs phases 0–7 in sequence, stops on first critical failure, collects all results into a timestamped directory `test/load/results/<timestamp>/`.

### Step 6: Create Results Analyzer

**File to create**: `test/load/scripts/analyze_results.sh`

Reads all result files from a run directory and produces a human-readable summary:
- Phase-by-phase pass/fail
- Metrics CSV
- Critical findings list
- Recommendations list

### Step 7: Create Go Benchmark Tests

**File to create**: `test/load/load_test.go`

Go benchmark tests using `testing.B` that:
- `BenchmarkIngest100`: Ingest 100 files from Phase 1+2 corpus using MockProvider
- `BenchmarkAsk`: Query against a pre-built 100-file knowledge base
- `BenchmarkRebalance`: Rebalance a knowledge base with known issues (orphaned files, oversized files)
- `BenchmarkGraphSearch`: FTS search across 100-file graph

Run with: `go test -bench=. -benchtime=30s ./test/load/`

---

## Pass / Fail Criteria

### Critical (any failure = block release)

| Check | Threshold | Measured By |
|-------|-----------|-------------|
| Ingest crash rate | 0% panics | grep "panic" in logs |
| Graph FTS inconsistency | 0 after graph rebuild | `graph validate` |
| Data loss after split | 0 files lost | file count before == file count after (in subdirs) |
| Exact duplicate skip | 100% skip rate | dedup log messages |
| Hierarchy.md corruption | 0 | `validate` dead links on hierarchy files |

### High (>2 failures = block release)

| Check | Threshold |
|-------|-----------|
| Ingest failure rate | < 2% |
| Broken cross-references after rebalance | < 1% of total |
| Graph node/file delta after rebuild | 0 |
| Query returns "I don't have knowledge" for known content | < 5% of queries |

### Medium (document and plan to fix)

| Check | Threshold |
|-------|-----------|
| Average ingest time | < 30s per file |
| Files without cross-references | < 20% |
| Rebalance issues pre-rebalance | < 30% of total files need action |
| Query cites fewer than 2 sources | < 20% of queries |

---

## Known Critical Risks to Stress-Test

These are from the LORE-GRAPH code review (April 2026). Each load test phase must specifically exercise these:

### Risk 1: FTS Index Data Corruption (CRITICAL)
**From**: `feedback/LORE-GRAPH-CODE-REVIEW.md`  
**Symptom**: Phantom search results — nodes deleted from SQLite but FTS entries remain  
**Trigger**: Delete a file, ingest a replacement file with same path  
**Test**: In Phase 4, ingest exact duplicates using `--force` flag. Verify `graph validate` shows `node count == FTS count`

### Risk 2: Graph Rebuild Drops Nodes (CRITICAL)
**From**: `feedback/LORE-GRAPH-CODE-REVIEW.md`  
**Symptom**: 15–50% of nodes silently dropped during `graph rebuild`  
**Trigger**: Large knowledge bases (100+ files) + rebuild  
**Test**: In Phase 6, run `graph rebuild` on 565-file corpus. Count nodes before/after. Any drop > 5% is a critical finding.

### Risk 3: Race Conditions Under Concurrent Ingest
**From**: Code review — "app-level locking missing"  
**Trigger**: Parallel ingest calls (no mutex on file writes)  
**Test**: In Phase 6, try parallel ingest: `./secondmem ingest f1.txt & ./secondmem ingest f2.txt & wait`. Check for corrupted hierarchy.md or partial writes.

### Risk 4: Silent LLM Parse Failures
**From**: `agent/ingest.go:243` — falls back silently when JSON parse fails  
**Symptom**: Content classified incorrectly, placed in wrong directory  
**Test**: Monitor `grep -i "failed to parse" logs` across all phases. Misclassification rate > 10% is a high finding.

---

## Feedback and Enhancement Loop

After completing all phases:

1. **Write a feedback doc**: `docs/feedback/load-test-run-<YYYY-MM-DD>.md` using the template at `docs/feedback/LOAD_TEST_FEEDBACK_TEMPLATE.md`

2. **Categorize findings** into:
   - Bugs (functional failures)
   - Performance issues (slow paths)
   - Data quality issues (classification accuracy, cross-reference density)
   - Enhancement opportunities (features that would improve quality)

3. **Priority matrix**: Score each finding by Impact (1-5) × Frequency (1-5)

4. **Create GitHub issues** for all Critical and High findings

5. **Update this strategy document** with new risks discovered in the run

See `docs/feedback/` for all historical feedback docs.
