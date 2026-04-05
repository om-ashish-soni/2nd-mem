# secondmem — Codebase Index

> **Purpose of this file:** Mid-level code blueprint for AI agents and developers. Read this before touching any code. Every pointer is `file:line`. No need to scan all files — start here.

---

## What is secondmem?

A markdown-native, agent-first **personal knowledge base CLI**. You throw text, PDFs, or ZIPs at it and it:
1. Extracts the text
2. Classifies the topic via LLM
3. Decides whether to create a new `.md` file or upsert into an existing one
4. Deduplicates, detects conflicts, adds cross-references
5. Maintains a navigable `hierarchy.md` index at every level

The knowledge base lives at `~/.secondmem/knowledge/` (configurable). It is plain markdown files — no vector DB, no embeddings, no SQLite beyond the optional graph layer.

---

## Repo Layout

```
.
├── main.go                        # Entrypoint → cmd.Execute()
├── cmd/                           # Cobra CLI commands (thin layer, delegates to agent/)
│   ├── root.go                    # RootCmd, --log-level flag, PersistentPreRun logger init
│   ├── ingest.go                  # `secondmem ingest` — file/string/watch modes
│   ├── ask.go                     # `secondmem ask`
│   ├── rebalance.go               # `secondmem rebalance`
│   ├── tree.go                    # `secondmem tree`
│   ├── stats.go                   # `secondmem stats`
│   ├── validate.go                # `secondmem validate`
│   ├── config.go                  # `secondmem config get/set`
│   ├── auth.go                    # `secondmem auth` (Copilot PAT/device flow)
│   ├── graph.go                   # `secondmem graph`
│   └── init.go                    # `secondmem init`
├── agent/                         # All business logic — LLM-driven operations
│   ├── ingest.go                  # Core ingestion pipeline (classify → upsert → xref)
│   ├── dedup.go                   # Duplicate detection (SHA256 + semantic LLM)
│   ├── conflict.go                # Contradiction detection between new and existing content
│   ├── merge.go                   # Merge two KB files with semantic overlap
│   ├── rebalance.go               # KB maintenance: sizes, orphans, dead links, merge candidates
│   ├── crossref.go                # Cross-reference identification and bidirectional linking
│   ├── context.go                 # skill.md loading, system prompt construction, KB path resolution
│   ├── json.go                    # Generic LLM response JSON extractor + timestamp helpers
│   └── logger.go                  # Structured file+stdout logger (DEBUG/INFO/WARN/ERROR)
├── parsers/
│   ├── pdf.go                     # ParsePDF() — extracts text from PDF using unidoc
│   └── zip.go                     # ParseZIP() / IngestZIP() — reads .txt files from ZIP archive
├── providers/
│   ├── interface.go               # LLMProvider interface: Complete(system, user) (string, error)
│   ├── openai.go                  # OpenAI provider
│   ├── anthropic.go               # Anthropic provider
│   └── groq.go                    # Groq provider
├── .secondmem/
│   └── config.toml                # Runtime config (provider, model, knowledge path, etc.)
├── skill.md                       # System prompt loaded for all LLM calls (the "persona")
└── docs/
    ├── CODEBASE_INDEX.md          # ← YOU ARE HERE
    ├── architecture.md            # High-level architecture narrative
    ├── api-reference.md           # CLI flags reference
    └── features/                  # Feature specs (Jira-style)
        ├── feat-github-copilot-auth.md
        └── SECONDMEM-GRAPH-hybrid-knowledge-graph.md
```

---

## Ingestion Pipeline — Step by Step

The most important flow. Entry: `cmd/ingest.go:40` → `Run` handler.

### 1. File Type Dispatch — `cmd/ingest.go:59`

```
input arg
  ├── .txt   → os.ReadFile → content string, sourceType="file"
  ├── .pdf   → parsers.ParsePDF() → content string, sourceType="pdf"
  ├── .zip   → parsers.IngestZIP() → calls IngestWithOptions() per .txt file inside
  └── (none) → treat as direct string, sourceType="direct"
```

- **PDF parser:** `parsers/pdf.go:12` — `ParsePDF(filePath)` iterates pages 1..N using `unidoc`, concatenates page text with `\n`
- **ZIP parser:** `parsers/zip.go:12` — `ParseZIP(filePath)` reads `.txt` files only; `IngestZIP()` at `parsers/zip.go:41` wraps it to call ingest per file

### 2. `agent.IngestWithOptions()` — `agent/ingest.go:44`

```
IngestWithOptions(content, sourceType, opts)
  │
  ├── ShouldChunk(content)          # agent/ingest.go:65
  │     threshold: >5000 words
  │     YES → ingestChunked()       # agent/ingest.go:93
  │           splits into chunks, calls ingestSingle() per chunk
  │     NO  → continue
  │
  ├── CheckDuplicate()              # agent/dedup.go:21  (skippable via opts.SkipDedup)
  │     1. SHA256 exact hash scan   # agent/dedup.go:41
  │     2. keyword filter → top-5 candidates → LLM semantic similarity  # agent/dedup.go:62
  │     IsExact → skip (unless --force)
  │     Similarity > 80% → warn, append to existing
  │
  └── ingestSingle()                # agent/ingest.go:113
```

### 3. `ingestSingle()` — `agent/ingest.go:113`

```
ingestSingle(content, sourceType, cfg, llm, knowledgePath, opts)
  │
  ├── BuildSystemPrompt("INGEST")   # agent/context.go:38 → loads skill.md
  │
  ├── classifyContent()             # agent/ingest.go:222
  │     LLM → JSON: { core_topic, key_concepts, target_directory, summary }
  │     target_directory is ONE OF:
  │       /ai-ml/ /startups/ /engineering/ /productivity/ /mental-models/
  │       /people-insights/ /research/ /business/ /personal/
  │
  ├── os.MkdirAll(targetDir)
  ├── create hierarchy.md if missing (CreateHierarchyTemplate)
  │
  ├── decideFileAction()            # agent/ingest.go:259
  │     LLM reads existing files in dir + hierarchy.md
  │     → JSON: { action: "create"|"upsert", filename, existing_file, section, merge_strategy }
  │
  ├── formatContent()               # agent/ingest.go:351
  │     wraps content in standard markdown header + tags + ## Related footer
  │
  ├── IF upsert + merge_strategy != "":
  │     DetectConflicts()           # agent/conflict.go:24  (skippable via opts.SkipConflict)
  │     smartUpsert()               # agent/ingest.go:312 — LLM merges into existing file
  │
  ├── os.WriteFile(targetFilePath)
  │
  ├── countLines() → if > cfg.Knowledge.MaxFileLines → Split()   # auto-split
  │
  ├── AddFileToHierarchy()          # update dir's hierarchy.md
  ├── IdentifyRelatedFiles()        # agent/crossref.go:20 — LLM finds related KB files
  ├── AddCrossReferences()          # agent/crossref.go:64 — bidirectional ## Related links
  └── AddSubfolderToHierarchy()     # update root hierarchy.md
```

---

## Key Functions — Quick Reference

### Ingestion

| Function | File:Line | What it does |
|---|---|---|
| `Ingest(content, sourceType)` | `agent/ingest.go:31` | Public entrypoint, calls IngestWithOptions with defaults |
| `IngestWithOptions(content, sourceType, opts)` | `agent/ingest.go:44` | Chunking check + dedup check + dispatch |
| `ingestChunked(...)` | `agent/ingest.go:93` | Splits >5000-word content, calls ingestSingle per chunk |
| `ingestSingle(...)` | `agent/ingest.go:113` | Full pipeline: classify → decide → write → xref |
| `classifyContent(...)` | `agent/ingest.go:222` | LLM → topic dir + summary |
| `decideFileAction(...)` | `agent/ingest.go:259` | LLM → create or upsert into which file |
| `smartUpsert(...)` | `agent/ingest.go:312` | LLM-driven content merge into existing file |
| `formatContent(...)` | `agent/ingest.go:351` | Wraps raw content in standard KB markdown format |

### Deduplication

| Function | File:Line | What it does |
|---|---|---|
| `CheckDuplicate(content, kbPath, llm)` | `agent/dedup.go:21` | SHA256 exact check, then semantic LLM check |
| `checkExactHash(hash, kbPath)` | `agent/dedup.go:41` | Walks all .md files comparing SHA256 |
| `checkSemanticDuplicate(...)` | `agent/dedup.go:62` | Keyword filter → top-5 candidates → LLM overlap |
| `filterCandidates(content, allFiles, kbPath)` | `agent/dedup.go:97` | Scores files by keyword overlap, returns top-5 |
| `checkOverlap(content1, content2, llm)` | `agent/dedup.go:146` | LLM returns overlap %, should_merge bool |
| `extractKeyWords(content)` | `agent/dedup.go:182` | Strips stop words, returns up to 20 significant words |

### Conflict Detection

| Function | File:Line | What it does |
|---|---|---|
| `DetectConflicts(new, existing, llm)` | `agent/conflict.go:24` | LLM finds contradictions, returns ConflictResult |
| `FormatConflictReport(result)` | `agent/conflict.go:71` | Human-readable conflict report for CLI output |

### Cross-References

| Function | File:Line | What it does |
|---|---|---|
| `IdentifyRelatedFiles(content, kbPath, llm)` | `agent/crossref.go:20` | LLM selects up to 5 related KB files |
| `AddCrossReferences(filePath, related, kbPath)` | `agent/crossref.go:64` | Writes bidirectional `## Related` links |
| `UpdateCrossReferences(oldPath, newPath, kbPath)` | `agent/crossref.go:131` | Rewrites refs after rename/merge |
| `listAllKBFiles(kbPath)` | `agent/crossref.go:171` | Walks KB, returns relative paths of all non-hierarchy .md files |

### Merge & Rebalance

| Function | File:Line | What it does |
|---|---|---|
| `Merge(file1, file2)` | `agent/merge.go:22` | LLM merges two files if >70% overlap; deletes originals |
| `Rebalance(dryRun)` | `agent/rebalance.go:14` | 7-step KB maintenance scan (see below) |

**Rebalance checks** (`agent/rebalance.go`):
1. `checkFileSizes` :76 — files > MaxFileLines → `Split()`
2. `checkOrphanedFiles` :102 — .md files not in any hierarchy.md
3. `checkDeadLinks` :141 — broken links in hierarchy.md
4. `checkCrossReferences` :163 — broken `## Related` links in content files
5. `checkHierarchyCompleteness` :186 — files in dir not listed in hierarchy.md
6. `checkMergeCandidates` :233 — files with name overlap → `Merge()`
7. `checkRootHierarchySync` :276 — topic dirs not listed in root hierarchy.md

### Providers & LLM

| Symbol | File:Line | What it does |
|---|---|---|
| `LLMProvider` interface | `providers/interface.go:4` | `Complete(systemPrompt, userPrompt) (string, error)` — the only method |
| `getLLMProvider(cfg)` | resolved in `agent/` | Returns correct provider based on `cfg.Model.Provider` |
| `BuildSystemPrompt(mode)` | `agent/context.go:38` | Loads `skill.md` + appends mode string ("INGEST", "MERGE", etc.) |
| `LoadSkillContext()` | `agent/context.go:18` | Singleton load of `skill.md` (sync.Once cached) |

### Utilities

| Function | File:Line | What it does |
|---|---|---|
| `ParseJSON[T](response)` | `agent/json.go:12` | Generic: strips markdown fences, extracts JSON object/array, unmarshals |
| `ParseJSONWithRetry[T](...)` | `agent/json.go:27` | Retries ParseJSON with exponential backoff + retry callback |
| `ValidateRequiredFields(fields)` | `agent/json.go:106` | Returns list of empty field names |
| `GetKnowledgePath()` | `agent/context.go:47` | Reads config, expands `~`, returns KB root path |
| `truncate(s, max)` | `agent/dedup.go:223` | Truncates string to max chars (used before LLM calls) |
| `Info/Warn/Error/Debug(...)` | `agent/logger.go:138+` | Structured log to `~/.secondmem/logs/secondmem.log` |
| `LogOperation(op, msg)` | `agent/logger.go:174` | Writes to per-operation log file (e.g. `ingest.log`) |

---

## File Parsers

### PDF — `parsers/pdf.go`

```
ParsePDF(filePath string) (string, error)
  └── unidoc/v3: NewPdfReader → GetNumPages → loop GetPage → extractor.New → ExtractText
  └── Concatenates all page text with \n
  └── No chunking here — raw full text returned; chunking happens in agent/ingest.go:65
```

**Dependency:** `github.com/unidoc/unipdf/v3` (requires license for commercial use)

### ZIP — `parsers/zip.go`

```
ParseZIP(filePath) → []string          # returns text of each .txt file inside the ZIP
IngestZIP(filePath, ingestFunc) error  # calls ingestFunc per .txt file
  └── sourceType format: "zip:<basename>:<index>"
  └── Only processes .txt files — other types inside ZIP are ignored
```

---

## Knowledge Base Structure (Runtime)

```
~/.secondmem/knowledge/              ← cfg.Knowledge.Path
├── hierarchy.md                     ← ROOT index: lists all topic subdirs
├── ai-ml/
│   ├── hierarchy.md                 ← DIR index: lists files in this dir
│   ├── transformers-attention.md
│   └── llm-scaling-laws.md
├── engineering/
│   ├── hierarchy.md
│   └── distributed-systems.md
└── ... (9 topic dirs total)
```

**Topic directories** (hardcoded in `classifyContent` prompt, `agent/ingest.go:234`):
`/ai-ml/` `/startups/` `/engineering/` `/productivity/` `/mental-models/` `/people-insights/` `/research/` `/business/` `/personal/`

**KB file format** (written by `formatContent`, `agent/ingest.go:351`):
```markdown
# <CoreTopic>

**Topic:** <target_directory>
**Source:** <sourceType>
**Ingested:** <YYYY-MM-DD>
**Tags:** <key_concepts comma-separated>

---

<raw content>

---

## Related
- [other-file.md](../dir/other-file.md) — why related
```

---

## Configuration — `.secondmem/config.toml`

Managed via `config/` package. Key fields:

```toml
[model]
provider = "openai"          # "openai" | "anthropic" | "groq" | "copilot"

[openai]
model = "gpt-4o"

[anthropic]
model = "claude-sonnet-4-6"

[groq]
model = "llama3-70b-8192"

[knowledge]
path = "~/.secondmem/knowledge"
max_file_lines = 500          # Triggers auto-split above this threshold

[copilot]                     # Optional — see feat-github-copilot-auth.md
mode = "pat"
github_token = "ghp_xxxx"
```

Config path: `config.GetConfigPath()` → typically `~/.secondmem/config.toml`

---

## CLI Commands Map

| Command | File | Core agent function |
|---|---|---|
| `secondmem ingest [file\|str]` | `cmd/ingest.go:24` | `agent.IngestWithOptions()` |
| `secondmem ingest --watch <dir>` | `cmd/ingest.go:122` | `runWatchMode()` → `ingestWatchedFile()` |
| `secondmem ask <query>` | `cmd/ask.go:12` | `agent.Ask()` |
| `secondmem rebalance` | `cmd/rebalance.go` | `agent.Rebalance(dryRun)` |
| `secondmem tree [--depth N]` | `cmd/tree.go:16` | `agent.Tree(depth)` |
| `secondmem stats` | `cmd/stats.go` | `agent.Stats()` |
| `secondmem validate` | `cmd/validate.go` | `agent.Validate()` |
| `secondmem config get/set` | `cmd/config.go:16` | `config.LoadConfig` / `config.SaveConfig` |
| `secondmem auth copilot` | `cmd/auth.go` | token exchange via `providers/copilot.go` |
| `secondmem graph` | `cmd/graph.go` | graph navigation layer (SQLite) |
| `secondmem init` | `cmd/init.go` | scaffold KB directory + config |

**Global flag:** `--log-level [debug|info|warn|error]` — set in `cmd/root.go:52`

---

## Watch Mode — `cmd/ingest.go:122`

Uses `github.com/fsnotify/fsnotify`. On `Create` or `Write` events for `.txt`, `.pdf`, `.zip`:
- Debounce: skip if same file processed within last 2 seconds (`cmd/ingest.go:168`)
- Retry with exponential backoff (3 attempts) — `cmd/ingest.go:199`
- Calls same `agent.Ingest()` pipeline; sourceType prefixed with `"watch:"`

---

## LLM Call Pattern

Every LLM interaction in `agent/` follows this pattern:

```go
skillContext := BuildSystemPrompt("MODE_NAME")      // agent/context.go:38
userPrompt   := fmt.Sprintf(`...%s...`, content)
response, err := llm.Complete(skillContext, userPrompt)
result, err  := ParseJSON[MyStruct](response)       // agent/json.go:12
```

Modes used: `INGEST`, `DEDUPLICATION`, `CONFLICT-DETECTION`, `CROSS-REFERENCE`, `MERGE`

LLM is always asked to return **JSON** — `ParseJSON[T]` handles markdown fences and conversational preamble stripping.

---

## Chunking Logic

**Threshold:** >5000 words → `ingestChunked()` (`agent/ingest.go:65`)

Each chunk is wrapped as:
```
[Chunk N/Total of <sourceType>]

<chunk content>
```
Chunk metadata: `ChunkIndex`, `TotalChunks`, `Content` — defined in `ShouldChunk`/`ChunkContent` (located in `agent/` — search for `ChunkContent`).

Each chunk goes through the full `ingestSingle()` pipeline independently.

---

## Testing

Tests live alongside commands in `cmd/`:

| Test file | Coverage |
|---|---|
| `cmd/ingest_test.go` | Ingest command integration |
| `cmd/ask_test.go` | Ask query flow |
| `cmd/stats_test.go` | Stats output |
| `cmd/tree_test.go` | Tree rendering |
| `cmd/validate_test.go` | Link validation |
| `cmd/rebalance_test.go` | Rebalance checks |
| `cmd/init_test.go` | KB initialization |
| `cmd/auth_test.go` | Auth flows |

---

## Feature Specs

Detailed Jira-style feature docs in `docs/features/`:

| File | Epic |
|---|---|
| `feat-github-copilot-auth.md` | GitHub Copilot as free LLM backend (PAT + device flow) |
| `SECONDMEM-GRAPH-hybrid-knowledge-graph.md` | SQLite graph navigation layer (LORE-GRAPH) |

---

## Key Dependencies

| Package | Purpose |
|---|---|
| `github.com/spf13/cobra` | CLI framework |
| `github.com/unidoc/unipdf/v3` | PDF text extraction |
| `github.com/fsnotify/fsnotify` | File system watch mode |
| `encoding/json` | JSON marshal/unmarshal (stdlib) |
| `crypto/sha256` | Content fingerprinting for dedup |
| `sync.Once` | `skill.md` singleton cache |

---

*Last updated: 2026-04-05. Update this file when adding new commands, agent functions, or changing the ingestion pipeline.*
