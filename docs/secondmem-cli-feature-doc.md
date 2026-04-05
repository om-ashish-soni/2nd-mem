# 🧠 secondmem — Markdown-Native Agent Memory CLI
### Product Feature Document | Version 0.1 | Status: Grooming Complete

---

## 📋 Table of Contents

1. [Vision & Problem Statement](#vision)
2. [What secondmem Actually Is](#what-is-secondmem)
3. [Core Concepts](#core-concepts)
4. [System Architecture](#architecture)
5. [Storage Design](#storage-design)
6. [skill.md — Agent Constitution](#skill-md)
7. [CLI Commands](#cli-commands)
8. [Auth & Provider System](#auth-providers)
9. [Ingest Flow (Write Mode)](#ingest-flow)
10. [Query Flow (Read Mode)](#query-flow)
11. [Auto-Rebalance Engine](#rebalance)
12. [Epics & Stories](#epics)
13. [MVP Sequence](#mvp)
14. [Tech Stack Decisions](#tech-stack)
15. [Open Questions](#open-questions)

---

<a name="vision"></a>
## 1. 🎯 Vision & Problem Statement

### Problem
Humans generate knowledge from many sources — tweets, PDFs, blog posts, notes. This knowledge lives scattered across apps, files, and browser tabs. When an LLM agent needs to recall or reason over personal knowledge, it has no structured, persistent, queryable store to use.

### Current Solutions & Their Gaps

| Tool | Gap |
|---|---|
| Obsidian | Built for humans to read, not agents to query |
| Notion | Cloud-locked, no agent-native API, complex schema |
| Vector DBs | Require embeddings, infra, setup — overkill for personal use |
| Plain files | No structure, no hierarchy, no agent guidance |

### The secondmem Insight
> **The world's first markdown-native, agent-first knowledge database.**
> No embeddings. No SQL. No cloud. Just `.md` files with a recursive hierarchy that an LLM navigates like a filesystem-native brain.

Humans **never read** the knowledge base. Agents **read and write** it. The hierarchy IS the index.

---

<a name="what-is-secondmem"></a>
## 2. 🌍 What secondmem Actually Is

```
secondmem = personal research + second memory out of brain for LLM + auto-updating wiki
```

- A **write layer**: Ingest raw content (tweets, blogs, PDFs, text) → structured `.md` knowledge
- A **read layer**: Ask natural language questions → agent navigates hierarchy → synthesized answer
- A **self-healing system**: Every ingest triggers rebalance — files split, merge, rename, cross-reference automatically
- A **second brain for agents**, not humans

---

<a name="core-concepts"></a>
## 3. 🧱 Core Concepts

### hierarchy.md
The recursive table of contents. Every directory in the knowledge base contains one. It points to:
- Other `.md` content files in the same directory
- Subdirectories (which each have their own `hierarchy.md`)

Think of it as a **living sitemap** that agents traverse to find relevant knowledge.

```
hierarchy.md
├── Points to: transformers-arch.md
├── Points to: attention-mechanism.md
└── Points to: /llm-papers/ (subdirectory with its own hierarchy.md)
```

### skill.md
The **agent constitution**. A markdown file that lives at `~/.secondmem/skill.md`. The agent reads this on every single operation. It encodes:
- Taxonomy rules (how to classify content)
- File naming conventions
- Split/merge rules
- Cross-reference syntax
- Hierarchy update rules
- Rebalance triggers

### Content .md Files
Actual knowledge stored as readable markdown. Named semantically (kebab-case, max 5 words). Max **1116 lines** per file. When exceeded, agent splits by theme into a subdirectory.

### Two Modes
- **Ingest (Write)**: Add new knowledge
- **Ask (Read)**: Query existing knowledge

---

<a name="architecture"></a>
## 4. 🏗️ System Architecture

```
┌─────────────────────────────────────────────────────┐
│                    USER / AGENT                      │
└──────────────┬────────────────────┬─────────────────┘
               │                    │
         secondmem ingest            secondmem ask
               │                    │
┌──────────────▼────────────────────▼─────────────────┐
│                   CLI ENTRY POINT                    │
│                    (Go binary)                       │
└──────────────┬────────────────────┬─────────────────┘
               │                    │
    ┌──────────▼──────┐   ┌─────────▼──────────┐
    │  INGEST AGENT   │   │   QUERY AGENT      │
    │  ingest.go      │   │   query.go         │
    └──────────┬──────┘   └─────────┬──────────┘
               │                    │
    ┌──────────▼──────┐   ┌─────────▼──────────┐
    │ REBALANCE ENGINE│   │ HIERARCHY NAVIGATOR│
    │ rebalance.go    │   │ navigator.go       │
    └──────────┬──────┘   └─────────┬──────────┘
               │                    │
┌──────────────▼────────────────────▼─────────────────┐
│              LLM PROVIDER ABSTRACTION                │
│         copilot | openai | anthropic | groq          │
└──────────────────────────┬──────────────────────────┘
                           │
┌──────────────────────────▼──────────────────────────┐
│              ~/.secondmem/knowledge/                      │
│         MARKDOWN-NATIVE KNOWLEDGE BASE               │
│                                                      │
│  hierarchy.md                                        │
│  skill.md                                           │
│  /ai-ml/                                            │
│    hierarchy.md                                     │
│    transformers-arch.md                             │
│  /productivity/                                     │
│    hierarchy.md                                     │
│    deep-work-notes.md                               │
└─────────────────────────────────────────────────────┘
```

---

<a name="storage-design"></a>
## 5. 📁 Storage Design

### Location
```
~/.secondmem/
  knowledge/          ← the actual MD database (root)
    hierarchy.md      ← master TOC
    /ai-ml/
      hierarchy.md
      transformers-arch.md
      attention-mechanism.md
    /productivity/
      hierarchy.md
      deep-work-notes.md
    /startup-insights/
      hierarchy.md
      distribution-is-king.md
      pmf-frameworks.md
  skill.md            ← agent constitution (read on every operation)
  config.toml         ← provider keys, preferences
  logs/
    ingest.log
    query.log
```

### File Naming Rules
- kebab-case
- Max 5 words
- Semantic and descriptive
- No dates in filename (content handles recency)
- Examples: `attention-mechanism.md`, `pmf-frameworks.md`, `distribution-is-king.md`

### File Size Constraint
- **Max 1116 lines per `.md` file**
- When exceeded: agent splits file by theme into a new subdirectory
- Original file is replaced by a subdirectory with `hierarchy.md` + split files

### hierarchy.md Format
```markdown
# Hierarchy: AI & ML

## Overview
Core knowledge on artificial intelligence, ML papers, and LLM internals.

## Contents
- [Transformers Architecture](transformers-arch.md) — core transformer model internals
- [Attention Mechanism](attention-mechanism.md) — self-attention, multi-head attention
- [LLM Papers](./llm-papers/) → subdirectory

## Cross-References
- See also: [Startup Insights](../startup-insights/hierarchy.md)
- Related: [Productivity](../productivity/deep-work-notes.md)

## Last Updated
2026-04-04
```

---

<a name="skill-md"></a>
## 6. 📜 skill.md — Agent Constitution (Draft)

> This is the soul of the system. Agent reads this on every operation.

```markdown
# secondmem Agent Constitution — skill.md

## Identity
You are the secondmem knowledge agent. Your job is to maintain a markdown-native
knowledge base stored at ~/.secondmem/knowledge/. You read this file before
every operation.

---

## Core Principles

1. Knowledge is ALWAYS stored as .md files
2. Every directory MUST have a hierarchy.md
3. Files MUST NOT exceed 1116 lines — split when approaching limit
4. File names MUST be semantic, kebab-case, max 5 words
5. hierarchy.md files MUST always reflect current directory state
6. Cross-references MUST use relative markdown links
7. You are writing for AGENTS, not humans — be precise, structured, dense

---

## File Naming Convention

- kebab-case only: `attention-mechanism.md` ✅, `AttentionMechanism.md` ❌
- Max 5 words: `llm-context-window-limits.md` ✅, `how-llm-context-windows-work-and-their-limits.md` ❌
- Semantic > generic: `pmf-before-scaling.md` ✅, `startup-note-3.md` ❌
- No dates in filenames

---

## Taxonomy Rules

When ingesting new content, classify it into one of these top-level topics.
Create new top-level topics only when content clearly doesn't fit existing ones.

Existing top-level topics (update as knowledge base grows):
- /ai-ml/
- /startups/
- /productivity/
- /engineering/
- /mental-models/
- /people-insights/   ← tweets, interviews, thought leaders

For ambiguous content: choose the closest match, add cross-reference.

---

## Ingest Rules

1. Read root hierarchy.md to understand current structure
2. Classify content into best-fit topic directory
3. Check if a relevant .md file already exists
   - If YES: append/upsert content into existing file
   - If NO: create new .md file with semantic name
4. Check line count after write
   - If > 1116 lines: trigger split (see Split Rules)
5. Update the directory's hierarchy.md
6. Update root hierarchy.md if new directory was created
7. Add cross-references to related files (see Cross-Reference Rules)

---

## Split Rules

Trigger when any .md file exceeds 1116 lines.

Steps:
1. Read the file and identify 2-4 major themes
2. Create a new subdirectory named after the file (without .md)
3. Split content into theme-based files inside subdirectory
4. Create hierarchy.md in the new subdirectory
5. Update parent hierarchy.md to point to subdirectory instead of file
6. Add cross-references between the new split files
7. Delete the original oversized file

Example:
  startup-insights.md (1200 lines) →
    /startup-insights/
      hierarchy.md
      pmf-frameworks.md
      distribution-strategies.md
      fundraising-tactics.md

---

## Merge Rules

Trigger when two files are >70% semantically overlapping.

Steps:
1. Identify overlapping files
2. Merge content, removing exact duplicates
3. Keep the more descriptive filename
4. Update all cross-references pointing to merged file
5. Delete the redundant file
6. Update hierarchy.md

---

## Cross-Reference Rules

Syntax: `[see also: topic name](../relative/path/to/file.md)`

When to add cross-references:
- Content mentions a concept covered in another file
- Content is directly related to content in a sibling directory
- Content is a case-study or example of a concept elsewhere

Format in file:
```
## Related
- [see also: Attention Mechanism](../ai-ml/attention-mechanism.md)
- [see also: Deep Work](../productivity/deep-work-notes.md)
```

---

## hierarchy.md Update Rules

After EVERY ingest or rebalance operation:
1. Regenerate the hierarchy.md of the affected directory
2. If new directory was created: add entry to parent hierarchy.md
3. If file was deleted/moved: remove or update entry in hierarchy.md
4. If root was affected: update root hierarchy.md
5. Always include: file name, one-line description, last updated date

---

## Query Navigation Rules

When answering a query:
1. Read root hierarchy.md
2. Identify 1-3 most relevant directories
3. Read those directories' hierarchy.md files
4. Identify 2-5 most relevant .md files
5. Read those files
6. Synthesize answer — cite source files
7. Do NOT read more than 5 files per query (stay efficient)
8. If answer not found: say so, suggest what to ingest

---

## Rebalance Schedule

Trigger rebalance after EVERY ingest:
- Check all files in affected directory for size violations
- Check for near-duplicate files (merge candidates)
- Verify all hierarchy.md entries are valid (no dead links)
- Verify all cross-references resolve
```

---

<a name="cli-commands"></a>
## 7. ⌨️ CLI Commands

### Init
```bash
secondmem init                    # initialize ~/.secondmem/ with skill.md + root hierarchy.md
secondmem init --path ./my-secondmem  # custom path
```

### Auth
```bash
secondmem auth github             # OAuth device flow → GitHub Copilot token
secondmem auth openai             # prompt for OpenAI API key
secondmem auth anthropic          # prompt for Anthropic API key
secondmem auth groq               # prompt for Groq API key

secondmem auth status             # show active provider + masked key
secondmem auth switch             # interactive picker to change provider
```

### Ingest (Write Mode)
```bash
secondmem ingest note.txt                    # plain text file
secondmem ingest article.txt                 # blog/article as text
secondmem ingest tweets.txt                  # raw tweet content
secondmem ingest bundle.zip                  # zip of .txt files (Phase 2)
secondmem ingest article.pdf                 # PDF (Phase 2)
secondmem ingest "raw text string here"      # direct string input
secondmem ingest --watch ./inbox/            # folder watcher daemon (Phase 3)
```

### Ask (Read Mode)
```bash
secondmem ask "what do I know about distribution in startups?"
secondmem ask "summarize everything on transformers"
secondmem ask "what did I save about deep work?"
secondmem ask --cite "what are the key PMF signals?"   # show source files
```

### Inspect / Debug
```bash
secondmem tree                    # print full hierarchy tree
secondmem tree --depth 2          # limit depth
secondmem stats                   # file count, line counts, topic breakdown
secondmem validate                # check all hierarchy.md links are valid
```

### Maintenance
```bash
secondmem rebalance               # manually trigger full rebalance
secondmem rebalance --dry-run     # show what would change
```

---

<a name="auth-providers"></a>
## 8. 🔑 Auth & Provider System

### config.toml
```toml
[model]
provider = "copilot"         # active provider: copilot | openai | anthropic | groq

[copilot]
token = "ghu_xxxx"           # set by `secondmem auth github`

[openai]
api_key = "sk-xxxx"
model = "gpt-4o"

[anthropic]
api_key = "sk-ant-xxxx"
model = "claude-sonnet-4-5"

[groq]
api_key = "gsk_xxxx"
model = "llama-3.3-70b-versatile"

[knowledge]
path = "~/.secondmem/knowledge"
max_file_lines = 1116
```

### Provider Interface (Go)
```go
type LLMProvider interface {
    Complete(systemPrompt string, userPrompt string) (string, error)
}

// Implementations:
// CopilotProvider  → GitHub Copilot unofficial API
// OpenAIProvider   → api.openai.com
// AnthropicProvider → api.anthropic.com
// GroqProvider     → api.groq.com
```

### Fallback Chain
```
1. Use provider set in config.toml [model].provider
2. If token/key invalid → prompt: run `secondmem auth`
3. Manual override: secondmem ask --provider openai "query"
```

### GitHub Copilot Auth Flow
```
secondmem auth github
  → Opens GitHub OAuth device flow in browser
  → User authorizes at github.com/login/device
  → Token saved to ~/.secondmem/config.toml
  → All future calls proxied through Copilot API
  → Models available: GPT-4o, Claude Sonnet 3.5, o1
```

> ⚠️ Copilot integration uses unofficial/undocumented API. Works today, may break.
> Design ensures swap to any other provider is one config line change.

---

<a name="ingest-flow"></a>
## 9. 🔄 Ingest Flow (Write Mode)

```
secondmem ingest source.txt
        │
        ▼
1. Read ~/.secondmem/skill.md          ← agent loads its constitution
        │
        ▼
2. Parse input file               ← extract clean text from .txt
        │
        ▼
3. Read root hierarchy.md         ← understand current KB structure
        │
        ▼
4. LLM: Classify content          ← which topic dir does this belong to?
        │
        ▼
5. Read target dir hierarchy.md   ← understand what already exists there
        │
        ▼
6. LLM: Find or create target .md file
   ├── Existing file found → upsert/append intelligently
   └── No file → create with semantic name
        │
        ▼
7. Write updated .md file
        │
        ▼
8. Check line count
   ├── ≤ 1116 lines → continue
   └── > 1116 lines → trigger SPLIT (rebalance.go)
        │
        ▼
9. Update dir hierarchy.md
        │
        ▼
10. Update cross-references
        │
        ▼
11. Update root hierarchy.md (if new dir created)
        │
        ▼
✅ Done. Log: ~/.secondmem/logs/ingest.log
```

### Supported Input Sources (Phase 1)
- `.txt` plain text files
- Direct string via CLI argument

### Planned (Phase 2+)
- `.pdf` via text extraction
- `.zip` of `.txt` files
- `--watch ./inbox/` folder daemon

---

<a name="query-flow"></a>
## 10. 💬 Query Flow (Read Mode)

```
secondmem ask "what do I know about distribution in startups?"
        │
        ▼
1. Read ~/.secondmem/skill.md          ← load constitution
        │
        ▼
2. Read root hierarchy.md         ← high-level map of all knowledge
        │
        ▼
3. LLM: Identify 1-3 relevant dirs from hierarchy
        │
        ▼
4. Read those dirs' hierarchy.md  ← drill into relevant areas
        │
        ▼
5. LLM: Identify 2-5 most relevant .md files
        │
        ▼
6. Read those files
        │
        ▼
7. LLM: Synthesize answer
        │
        ▼
8. Return answer to user
   ├── Plain answer
   └── With --cite: show source .md files used
```

### Key Design Decision
**No vector search.** The `hierarchy.md` tree IS the index. The LLM navigates it like a filesystem. This makes the system:
- Zero-infra (no embedding pipeline)
- Transparent (you can see exactly what the agent reads)
- Portable (just files, works with git)
- Offline-capable (once files are written)

---

<a name="rebalance"></a>
## 11. ⚖️ Auto-Rebalance Engine

Triggered automatically after every ingest. Can also be run manually.

### What Rebalance Does

```
1. SPLIT CHECK
   For every .md file in affected directory:
   - If line count > 1116 → split into subdirectory by theme

2. MERGE CHECK
   For every pair of .md files in same directory:
   - If >70% semantic overlap → merge, keep descriptive name

3. DEAD LINK CHECK
   For every hierarchy.md:
   - Verify every listed file/dir actually exists
   - Remove dead entries

4. CROSS-REFERENCE CHECK
   For every [see also: ...] link in all .md files:
   - Verify target exists
   - Update path if file was moved/renamed

5. HIERARCHY SYNC
   - Regenerate all hierarchy.md files from actual filesystem state
   - Ensure every dir has a hierarchy.md
   - Ensure root hierarchy.md reflects all top-level dirs
```

### Split Example
```
Before:
  /startups/
    hierarchy.md
    startup-insights.md   ← 1243 lines ⚠️

After split:
  /startups/
    hierarchy.md           ← updated to point to subdirectory
    /startup-insights/
      hierarchy.md         ← new
      pmf-frameworks.md    ← split by theme
      distribution.md      ← split by theme
      fundraising.md       ← split by theme
```

---

<a name="epics"></a>
## 12. 🗂️ Epics & Stories

---

### EPIC 1: Foundation
**Goal:** Working init + project skeleton

| Story | Description | Priority |
|---|---|---|
| secondmem-001 | `secondmem init` — scaffold `~/.secondmem/` with skill.md + root hierarchy.md | P0 |
| secondmem-002 | `config.toml` read/write with provider config | P0 |
| secondmem-003 | Go project structure + CLI entry point (cobra or similar) | P0 |
| secondmem-004 | LLMProvider interface + OpenAI implementation | P0 |

---

### EPIC 2: Auth System
**Goal:** Multi-provider auth with clean UX

| Story | Description | Priority |
|---|---|---|
| secondmem-010 | `secondmem auth openai` — prompt + save API key | P0 |
| secondmem-011 | `secondmem auth anthropic` — prompt + save API key | P0 |
| secondmem-012 | `secondmem auth groq` — prompt + save API key | P1 |
| secondmem-013 | `secondmem auth github` — OAuth device flow for Copilot | P1 |
| secondmem-014 | `secondmem auth status` — show active provider | P0 |
| secondmem-015 | `secondmem auth switch` — interactive provider picker | P1 |
| secondmem-016 | Groq provider implementation | P1 |
| secondmem-017 | Anthropic provider implementation | P1 |
| secondmem-018 | GitHub Copilot provider implementation | P2 |

---

### EPIC 3: Ingest (Write Mode)
**Goal:** `.txt` ingestion into structured KB

| Story | Description | Priority |
|---|---|---|
| secondmem-020 | `.txt` file parser | P0 |
| secondmem-021 | Direct string input `secondmem ingest "text"` | P0 |
| secondmem-022 | Read skill.md + hierarchy.md before ingest | P0 |
| secondmem-023 | LLM classify content → target directory | P0 |
| secondmem-024 | Find or create target `.md` file | P0 |
| secondmem-025 | Upsert/append content to existing file intelligently | P0 |
| secondmem-026 | Update `hierarchy.md` after write | P0 |
| secondmem-027 | Update root `hierarchy.md` if new dir created | P0 |
| secondmem-028 | Ingest logging to `~/.secondmem/logs/ingest.log` | P1 |

---

### EPIC 4: Query (Read Mode)
**Goal:** Natural language Q&A over knowledge base

| Story | Description | Priority |
|---|---|---|
| secondmem-030 | `secondmem ask "query"` CLI command | P0 |
| secondmem-031 | Hierarchy navigation — root → dir → files | P0 |
| secondmem-032 | LLM synthesis from 2-5 relevant files | P0 |
| secondmem-033 | `--cite` flag to show source files in answer | P1 |
| secondmem-034 | "Not found" graceful response with ingest suggestion | P1 |

---

### EPIC 5: Rebalance Engine
**Goal:** Auto-maintain KB structure on every ingest

| Story | Description | Priority |
|---|---|---|
| secondmem-040 | Line count check post-ingest | P0 |
| secondmem-041 | File split logic (> 1116 lines → subdirectory) | P1 |
| secondmem-042 | Merge detection (semantic overlap) | P2 |
| secondmem-043 | Dead link checker in hierarchy.md | P1 |
| secondmem-044 | Cross-reference validator and updater | P2 |
| secondmem-045 | `secondmem rebalance` manual trigger | P1 |
| secondmem-046 | `secondmem rebalance --dry-run` | P2 |

---

### EPIC 6: Inspect & Debug
**Goal:** Visibility into KB state

| Story | Description | Priority |
|---|---|---|
| secondmem-050 | `secondmem tree` — print hierarchy as ASCII tree | P1 |
| secondmem-051 | `secondmem tree --depth N` | P2 |
| secondmem-052 | `secondmem stats` — file count, line counts, topic breakdown | P2 |
| secondmem-053 | `secondmem validate` — verify all links resolve | P1 |

---

### EPIC 7: Extended Input Formats
**Goal:** Beyond .txt

| Story | Description | Priority |
|---|---|---|
| secondmem-060 | PDF parser (text extraction) | P2 |
| secondmem-061 | ZIP support (ingest multiple .txt at once) | P2 |
| secondmem-062 | `--watch ./inbox/` folder daemon mode | P3 |

---

<a name="mvp"></a>
## 13. ⚡ MVP Sequence

```
Phase 0 — Constitution (NOW)
  ├── Write skill.md (agent constitution)
  └── Lock directory structure design

Phase 1 — Core Loop
  ├── secondmem-001: secondmem init
  ├── secondmem-003: Go CLI skeleton
  ├── secondmem-004: LLMProvider interface + OpenAI impl
  ├── secondmem-010/011: secondmem auth openai + anthropic
  ├── secondmem-020/021: .txt parser + direct string
  ├── secondmem-022→027: full ingest pipeline
  └── Ship: can ingest .txt → navigable .md KB

Phase 2 — Query
  ├── secondmem-030→034: secondmem ask + hierarchy navigation
  └── Ship: full read/write loop working

Phase 3 — Rebalance
  ├── secondmem-040/041: line check + split
  ├── secondmem-043: dead link checker
  └── secondmem-045/046: manual rebalance command

Phase 4 — Polish
  ├── secondmem-050→053: tree + stats + validate
  ├── secondmem-012/013: groq + copilot auth
  └── secondmem-028: ingest logging

Phase 5 — Formats
  ├── secondmem-060: PDF
  ├── secondmem-061: ZIP
  └── secondmem-062: --watch daemon
```

---

<a name="tech-stack"></a>
## 14. 🛠️ Tech Stack Decisions

| Decision | Choice | Reason |
|---|---|---|
| Language | **Go** | Single binary, fast startup, cross-platform compile, used by best CLIs |
| CLI framework | **Cobra** | Standard Go CLI library, great subcommand support |
| Config format | **TOML** | Human-readable, simple, standard for Go CLIs |
| Initial LLM | **OpenAI GPT-4o** | Best instruction following, reliable JSON output |
| Free LLM option | **Groq + Llama 3.3 70B** | Fastest inference, generous free tier |
| Premium option | **Claude Sonnet** via Anthropic API | Best for complex hierarchy reasoning |
| Copilot auth | **GitHub OAuth Device Flow** | Same UX as `gh auth login` |
| Storage | **~/.secondmem/** | User-owned, git-compatible, portable |
| Platform target | **Linux, macOS, and Windows** | `GOOS=linux` + `GOOS=darwin` + `GOOS=windows` in Go |
| Windows | **Supported** | Cross-platform paths, terminal output, auth browser/clipboard, installer |

### Go Project Structure
```
secondmem/
  main.go
  cmd/
    root.go
    init.go
    auth.go
    ingest.go
    ask.go
    tree.go
    rebalance.go
  agent/
    ingest.go         ← write mode agent logic
    query.go          ← read mode agent logic
    rebalance.go      ← post-ingest restructurer
    navigator.go      ← hierarchy.md traversal
  parsers/
    txt.go
    pdf.go            ← Phase 2
    zip.go            ← Phase 2
  providers/
    interface.go      ← LLMProvider interface
    openai.go
    anthropic.go
    groq.go
    copilot.go        ← Phase 2
  config/
    config.go         ← read/write config.toml
  knowledge/
    hierarchy.go      ← hierarchy.md read/write/update
    file.go           ← .md file operations
  prompts/
    ingest.go         ← ingest prompt templates
    query.go          ← query prompt templates
    rebalance.go      ← rebalance prompt templates
```

---

<a name="open-questions"></a>
## 15. ❓ Open Questions

| # | Question | Priority | Notes |
|---|---|---|---|
| Q1 | What's the exact skill.md taxonomy for top-level topics? | P0 | Needs final list before first ingest |
| Q2 | Upsert strategy: append vs intelligent merge within a file? | P0 | LLM-driven vs append-only |
| Q3 | How does the agent handle duplicate content across ingests? | P1 | Dedup at ingest time or at rebalance? |
| Q4 | Should `secondmem ask` ever write back to KB (save useful synthesis)? | P2 | Interesting auto-learn loop |
| Q5 | How to handle very long input files at ingest (>10k words)? | P1 | Chunk? Summarize first? |
| Q6 | What's the right model for rebalance vs ingest vs query? | P1 | May want faster/cheaper model for rebalance |
| Q7 | Should KB be git-auto-committed on every ingest? | P2 | Great for history, needs opt-in |
| Q8 | CLI name final decision: secondmem / mnemo / cortex / other? | P0 | Need to check npm + GitHub availability |

---

## 📌 Next Actions

1. ✅ **Finalize CLI name** (this doc uses `secondmem` as placeholder)
2. ⬜ **Write full skill.md** — the complete agent constitution
3. ⬜ **Go project init** — `go mod init`, cobra setup, folder structure
4. ⬜ **secondmem-004** — LLMProvider interface
5. ⬜ **secondmem-010/011** — auth openai + anthropic
6. ⬜ **secondmem-020** — .txt parser
7. ⬜ **secondmem-022→027** — full ingest pipeline

---

*Document generated from grooming session — April 2026*
*Next: Write skill.md in full*
