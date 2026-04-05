# Architecture Overview

Understanding how secondmem works under the hood helps you use it more effectively. This guide explains the system design, data flow, and key concepts without getting too technical.

## 🏗️ System Overview

secondmem is a **markdown-native knowledge database** designed for agents, not humans. Unlike traditional note-taking apps, it uses LLM agents to automatically organize, cross-reference, and maintain your knowledge.

### Core Philosophy

> **The hierarchy IS the index.** No vector databases, no embeddings — just `.md` files that agents navigate like a filesystem-native brain.

### Two Operating Modes

| Mode | Purpose | Process |
|------|---------|---------|
| **Write (Ingest)** | Add knowledge | Parse → Classify → Store → Rebalance |
| **Read (Query)** | Retrieve knowledge | Navigate → Read → Synthesize |

## 📁 Knowledge Base Structure

Your knowledge lives in `~/.secondmem/knowledge/` as plain markdown files (on Windows: `C:\Users\<username>\.secondmem\knowledge\`):

```
~/.secondmem/knowledge/
├── hierarchy.md              # 📚 Root table of contents
├── ai-ml/                    # 🤖 Machine learning topics
│   ├── hierarchy.md         # Directory TOC
│   ├── transformers.md      # Content files
│   └── attention-mechanism.md
├── startups/                 # 🚀 Business topics
│   ├── hierarchy.md
│   ├── pmf-frameworks.md
│   └── fundraising/
│       ├── hierarchy.md     # Subdirectory TOC
│       ├── seed-tactics.md
│       └── series-a-signals.md
└── productivity/             # ⚡ Work topics
    ├── hierarchy.md
    └── deep-work-notes.md
```

### Key Files Explained

#### hierarchy.md (The Index)
Every directory contains a `hierarchy.md` that serves as:
- **Table of contents** for that directory
- **Navigation guide** for agents
- **Metadata store** for content descriptions

Example `hierarchy.md`:
```markdown
# Hierarchy: AI & ML

## Overview
Core knowledge on artificial intelligence, machine learning, and LLM internals.

## Contents
- [transformers.md](transformers.md) — Core transformer architecture
- [attention-mechanism.md](attention-mechanism.md) — Self-attention explained

## Key Concepts
- Neural networks
- Deep learning
- Natural language processing
```

#### Content Files (.md)
Actual knowledge stored as readable markdown:
```markdown
# Transformer Architecture

**Topic:** ai-ml
**Source:** Research paper by Vaswani et al.
**Ingested:** 2026-04-04

---

## Core Innovation
Transformers use self-attention instead of recurrence...

## Key Components
- Multi-head attention
- Position-wise feed-forward networks
- Residual connections

## Related
- [see also: Attention Mechanism](attention-mechanism.md)
```

#### skill.md (Agent Constitution)
Located at `~/.secondmem/skill.md` (on Windows: `C:\Users\<username>\.secondmem\skill.md`), this file defines:
- How agents classify content
- File naming rules
- When to split or merge files
- Cross-referencing syntax
- Rebalance triggers

**Every operation starts by reading this file.**

## 🔄 Data Flow: How Knowledge Gets In

### Ingest Process (Write Mode)

```mermaid
graph TD
    A[User runs: secondmem ingest source.txt] --> B[Agent reads skill.md]
    B --> C[Parse content from source]
    C --> D[LLM classifies into topic directory]
    D --> E[Find/create target .md file]
    E --> F[Write structured content]
    F --> G[Update directory hierarchy.md]
    G --> H[Add cross-references]
    H --> I[Trigger rebalance]
    I --> J[Log operation]
```

### Step-by-Step Breakdown

1. **Constitution Check**: Agent reads `skill.md` to understand rules
2. **Content Parsing**: Extract clean text from input source
3. **Topic Classification**: LLM decides which directory this belongs in
4. **File Management**: Find existing relevant file or create new one
5. **Content Writing**: Format as structured markdown with metadata
6. **Hierarchy Updates**: Update `hierarchy.md` files to reflect new content
7. **Cross-Referencing**: Add bidirectional links to related content
8. **Rebalancing**: Check for splits, merges, or structural issues
9. **Logging**: Record the operation for debugging

## 💬 Data Flow: How Knowledge Comes Out

### Query Process (Read Mode)

```mermaid
graph TD
    A[User asks: secondmem ask "question"] --> B[Agent reads skill.md]
    B --> C[Read root hierarchy.md]
    C --> D[LLM identifies relevant directories]
    D --> E[Read directory hierarchies]
    E --> F[LLM selects content files]
    F --> G[Read selected .md files]
    G --> H[LLM synthesizes answer]
    H --> I[Include source citations]
```

### Navigation Strategy

**No vector search** — agents navigate hierarchically:

1. **Root Scan**: Read `hierarchy.md` to understand topic landscape
2. **Directory Selection**: Choose 1-3 most relevant topic directories
3. **File Selection**: Within directories, select 2-5 most relevant files
4. **Content Reading**: Read full selected files (max 5 files per query)
5. **Synthesis**: Combine information into coherent answer
6. **Citation**: Always cite source files used

### Efficiency Design

- **Limited reads**: Never reads more than 5 files per query
- **Hierarchical navigation**: Uses `hierarchy.md` as roadmap
- **Semantic selection**: LLM chooses most relevant content
- **No full scan**: Avoids reading entire knowledge base

## ⚖️ Rebalance Engine (Self-Maintenance)

### What Triggers Rebalance

- **Automatic**: After every ingest operation
- **Manual**: `secondmem rebalance` command
- **Scheduled**: Can be run on entire knowledge base

### What Rebalance Does

#### 1. Size Management
```
File > 1116 lines?
├── Yes → Split into themed subdirectory
└── No → Continue
```

#### 2. Duplicate Detection
```
Files >70% semantically similar?
├── Yes → Merge into single file
└── No → Continue
```

#### 3. Link Maintenance
```
Cross-references still valid?
├── Yes → Keep
└── No → Remove/update
```

#### 4. Hierarchy Sync
```
All hierarchy.md files current?
├── Yes → Done
└── No → Regenerate
```

### Split Example

**Before** (file too large):
```
startups/
├── hierarchy.md
└── startup-strategies.md (1,200 lines)
```

**After** split:
```
startups/
├── hierarchy.md (updated)
└── startup-strategies/
    ├── hierarchy.md (new)
    ├── idea-validation.md (split content)
    ├── mvp-development.md (split content)
    └── growth-scaling.md (split content)
```

## 🧱 Core Design Decisions

### Why Markdown-Native?

| Approach | secondmem Choice | Alternative |
|----------|------------------|-------------|
| **Storage** | Plain `.md` files | Database/SQL |
| **Indexing** | `hierarchy.md` files | Vector embeddings |
| **Navigation** | LLM traversal | Search algorithms |
| **Organization** | Agent-driven | Manual tagging |

**Benefits:**
- ✅ **Portable**: Just files, works with git
- ✅ **Transparent**: You can see and edit everything
- ✅ **Offline**: No cloud dependency
- ✅ **Agent-first**: Optimized for programmatic access
- ✅ **Cross-platform**: Linux, macOS, and Windows

### Why Agent-Driven?

**Humans** browse and read knowledge.
**Agents** maintain and query it.

- **Consistency**: Agents follow rules perfectly
- **Scalability**: Handles complexity humans can't
- **Automation**: Self-organizing, self-healing
- **Precision**: Structured output, perfect cross-references

### Why Hierarchical?

**Flat structure** breaks down with scale.
**Hierarchy** provides:
- Natural organization by topic
- Efficient navigation paths
- Contextual relationships
- Scalable growth patterns

## 🔗 Cross-Reference System

### How It Works

Cross-references create a web of connections:

```markdown
## Related
- [see also: Product-Market Fit](../startups/pmf-frameworks.md)
- [see also: Growth Strategies](growth-strategies.md)
```

### Bidirectional Links

When File A references File B, File B automatically gets a back-reference to File A.

### Navigation Benefits

- **Discovery**: "If you liked this, also see..."
- **Context**: Related concepts surface together
- **Integrity**: Links are validated and maintained

## 🤖 LLM Provider Architecture

### Abstraction Layer

secondmem supports multiple LLM providers through a unified interface:

```go
type LLMProvider interface {
    Complete(systemPrompt, userPrompt string) (string, error)
}
```

### Supported Providers

| Provider | Use Case | Model |
|----------|----------|-------|
| **OpenAI** | Balanced performance | GPT-4o |
| **Anthropic** | Complex reasoning | Claude Sonnet 3.5+ |
| **Groq** | Fast responses | Llama 3.3 70B |
| **GitHub Copilot** | Free access | GPT-5-mini/Claude |

### Fallback Strategy

1. Use configured active provider
2. If fails, prompt user to re-authenticate
3. Manual override with `--provider` flag

## 🔷 LORE-GRAPH: Hybrid Knowledge Graph (v0.3)

secondmem v0.3 introduces **LORE-GRAPH**, a SQLite-based knowledge graph layer that complements the markdown-native architecture.

### Why LORE-GRAPH?

The `hierarchy.md` system serves two purposes:
1. **Human-readable table of contents** (browsing)
2. **Agent navigation index** (ask flow)

As the knowledge base grows, these concerns conflict. `hierarchy.md` can drift stale, causing the agent to miss content.

**The fix:** separate these concerns permanently.

```
Before (single concern):
  .md files (content) + hierarchy.md (navigation + browsing)

After (separated):
  .md files (content) ← source of truth for knowledge
  SQLite graph (navigation) ← source of truth for finding knowledge
  hierarchy.md (view) ← auto-generated from SQLite, human browsing only
```

### Architecture

```
~/.secondmem/
  knowledge/                    ← .md files (unchanged, source of truth)
    hierarchy.md                ← AUTO-GENERATED from SQLite
    /startups/
      hierarchy.md              ← auto-generated
      product-market-fit.md     ← content
  graph.db                      ← NEW: SQLite knowledge graph
  skill.md
  config.toml
```

### graph.db Schema

```sql
-- Every .md knowledge file is a node
CREATE TABLE nodes (
  id           TEXT PRIMARY KEY,   -- relative path
  title        TEXT NOT NULL,
  node_type    TEXT NOT NULL,      -- "file" | "directory"
  topic        TEXT,               -- top-level topic
  summary      TEXT,               -- LLM-generated summary
  keywords     TEXT,               -- JSON array
  tags         TEXT,               -- JSON array
  source_type  TEXT,               -- "tweet" | "blog" | "note" | "direct"
  line_count   INTEGER,
  created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
  updated_at   DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Full-text search index
CREATE VIRTUAL TABLE nodes_fts USING fts5(
  id UNINDEXED,
  title,
  summary,
  keywords,
  content='nodes'
);

-- Directed edges between nodes
CREATE TABLE edges (
  id          INTEGER PRIMARY KEY AUTOINCREMENT,
  source_id   TEXT NOT NULL,
  target_id   TEXT NOT NULL,
  edge_type   TEXT NOT NULL,       -- "references" | "related" | "parent" | "sibling"
  weight      REAL DEFAULT 1.0,
  created_at  DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

### Ingest Flow with LORE-GRAPH

```mermaid
graph TD
    A[User runs: secondmem ingest source.txt] --> B[Agent reads skill.md]
    B --> C[Parse content from source]
    C --> D[LLM classifies into topic directory]
    D --> E[Find/create target .md file]
    E --> F[Write structured content]
    F --> G[Extract metadata via LLM]
    G --> H[Write node to graph.db]
    H --> I[Detect relationships → create edges]
    I --> J[Update FTS index]
    J --> K[Update cross-references]
    K --> L[Trigger rebalance]
```

### Query Flow with LORE-GRAPH

```mermaid
graph TD
    A[User asks: secondmem ask "question"] --> B[FTS search in graph.db]
    B --> C[Rank results by relevance]
    C --> D[Traverse edges for related nodes]
    D --> E[Select top 2-5 files]
    E --> F[Read selected .md files]
    F --> G[LLM synthesizes answer]
    G --> H[Include source citations]
```

### Key Benefits

1. **Better Rebalancing**: Automatic domain categorization and graph-based organization
2. **Better Question Answering**: Cross-file relationship detection and synthesis
3. **Better KB Management**: Full-text search, graph validation, relationship tracking

### Beta Testing Results (April 2026)

- ✅ 100% accuracy on cross-domain relationship queries (4/4 queries)
- ✅ Automatic domain organization across 3+ domains
- ✅ Perfect graph/filesystem consistency (100% sync)
- ✅ Successfully tested with 6+ files, 111 lines of content

### Graph Commands

```bash
# Show graph statistics
secondmem graph stats

# Validate graph vs filesystem
secondmem graph validate

# Rebuild graph from .md files
secondmem graph rebuild

# Full-text search
secondmem graph search "query"

# Show file connections
secondmem graph connections file.md
```

### Known Limitations

| Issue | Impact | Workaround |
|-------|--------|------------|
| FTS search NULL handling | Search fails on some queries | Use `ask` command instead |
| Edge weight display | Shows zeros/empty | Relationships work in queries |
| Large synthesis timeout | Complex queries may timeout | Break into smaller queries |

See [LORE-GRAPH Feature Spec](features/SECONDMEM-GRAPH-hybrid-knowledge-graph.md) for complete details.

## 📊 Quality Assurance

### Structural Invariants

These rules are always maintained:

1. **Every directory has `hierarchy.md`**
2. **Every file is listed in its directory's `hierarchy.md`**
3. **No content file exceeds 1116 lines**
4. **All cross-references resolve**
5. **File names follow semantic conventions**

### Validation Commands

```bash
# Check everything is correct
secondmem validate

# See quantitative overview
secondmem stats

# Preview rebalance changes
secondmem rebalance --dry-run
```

## 🔄 Evolution & Growth

### How Knowledge Base Scales

**Small** (start): Few files, flat structure
**Medium** (growth): Subdirectories emerge via splits
**Large** (mature): Deep hierarchy with cross-references

### Self-Organization

The system evolves:
- New topics create directories
- Related content clusters
- Cross-references form organically
- Structure emerges from usage patterns

### Human Oversight

While agents maintain structure, humans can:
- Edit content directly
- Move files between directories
- Add manual cross-references
- Override agent decisions

## 🎯 Key Insights

### For Users
- **Trust the agents**: They maintain structure better than humans
- **Add context**: Rich source attribution improves answers
- **Iterate queries**: Start broad, drill down with follow-ups
- **Review periodically**: Check `stats` and `validate` regularly

### Design Philosophy
- **Simplicity over complexity**: Files > databases
- **Agent advantage**: Leverage LLM capabilities for organization
- **User control**: You own the data, you can edit anything
- **Evolution**: System improves as your knowledge grows

---

*This architecture enables secondmem to scale from personal notes to comprehensive knowledge bases while maintaining simplicity and reliability.*