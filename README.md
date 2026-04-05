# secondmem — Markdown-Native Agent Memory

> **Turn tweets, PDFs, blogs, and raw text into an agent-ready memory that compounds.**
>
> **Your smartest local wiki for the AI era.** No embeddings. No cloud. Just `.md` files, meaningful hierarchies, and an agent that keeps everything organized for you.

Inspired by [Andrej Karpathy](https://x.com/karpathy/status/2039805659525644595?s=20). Thanks to [Heet Vadiya](https://github.com/heetvadiya) for the support.

![secondmem overview](docs/images/image.png)

## 🚀 What is secondmem?

secondmem is a CLI that lets you feed everyday knowledge into one client-side agent using the simplest input format possible: text files.

Copy a tweet into a `.txt` file. Drop in a blog post. Convert a PDF to text. Add a research note. `secondmem` ingests it, understands it, and compiles it into a living markdown wiki on your local system.

Instead of throwing your knowledge into a black-box database, secondmem builds a recursive `hierarchy.md` system that agents can navigate like a filesystem-native brain.

### Brief Intro
- **Best input workflow**: Give the agent tweets, copied text, PDF extracts, and blogs as plain text files.
- **One living hierarchy**: A top-level `hierarchy.md` can point to content files or deeper topic directories.
- **Recursive by design**: If a topic grows, `hierarchy.md` can reference another sub-`hierarchy.md`, and so on.
- **Meaningful markdown structure**: Every file and directory is named clearly so both humans and agents can understand the system.
- **Local-first memory**: Your knowledge stays on your machine as real markdown files, not in a hidden SaaS backend.

### LORE-GRAPH: Hybrid Knowledge Graph (v0.3)

secondmem now includes **LORE-GRAPH**, a SQLite-based knowledge graph layer that provides:

- **Better rebalancing**: Automatic domain categorization and graph-based content organization
- **Better question answering**: Cross-file relationship detection and synthesis across multiple domains
- **Better knowledge base management**: Full-text search (FTS5), graph validation, and relationship tracking

**Beta Testing Results (April 2026):**
- ✅ 100% accuracy on cross-domain relationship queries (4/4 queries)
- ✅ Automatic domain organization across 3+ domains
- ✅ Perfect graph/filesystem consistency (100% sync)
- ✅ Successfully tested with 6+ files, 111 lines of content

See [LORE-GRAPH Feature Spec](docs/features/SECONDMEM-GRAPH-hybrid-knowledge-graph.md) for details.

### How The System Organizes Knowledge
- **`hierarchy.md` is the map**: It points to either actual content `.md` files or subdirectories.
- **Directories stay focused**: Each directory can contain its own `hierarchy.md` plus more specific markdown files.
- **`skill.md` is the operating manual**: The agent reads it constantly to decide how to update, create, split, and rebalance the wiki.
- **Auto-rebalance keeps things healthy**: The system can create new files, create new directories, move knowledge, and refresh cross-references over time.
- **Hard size discipline**: Each markdown file is capped at 1116 lines, so large topics naturally split into cleaner structures.
- **Cross-linking stays alive**: Cross-file and cross-directory references are updated over time as the knowledge base grows.
- **Hierarchy always stays current**: The root and sub-`hierarchy.md` files are continuously updated with meaningful names and fresh links.

### Core Philosophy
- **Agent-first design**: Humans do not need to manually maintain the knowledge base. Agents maintain and query it.
- **Markdown-native**: Knowledge lives in plain `.md` files, not databases or vector stores.
- **Self-organizing**: Every ingest triggers automatic rebalancing as files split, merge, and cross-reference themselves.
- **Portable & git-friendly**: Your knowledge base is just files you can version control, inspect, and sync.
### Two Modes

| Mode | Command | Purpose |
|------|---------|---------|
| **Write** | `secondmem ingest` | Add new knowledge from tweets, blogs, articles, PDFs |
| **Read** | `secondmem ask` | Query your knowledge base with natural language |

## ✨ Features

- **GitHub Copilot LLM backend**: Uses your existing Copilot subscription via device auth
- **Smart ingestion**: Automatic classification, deduplication, and cross-referencing
- **Auto-rebalance**: Files split when they grow too large, duplicates merge automatically
- **Rich input support**: Text files, direct strings, PDFs (planned), ZIP bundles (planned)
- **Git-compatible**: Knowledge base lives in `~/.secondmem/knowledge/` as plain files
- **Agent constitution**: LLM reads `skill.md` before every operation for consistent behavior

## 📦 Installation

### Prerequisites
- Go 1.21+ (for building from source)
- Linux, macOS, or Windows

### Install from Source
```bash
git clone https://github.com/your-org/secondmem.git
cd secondmem
go build -o secondmem .
sudo mv secondmem /usr/local/bin/  # optional: add to PATH (Linux/macOS)
```

### Windows

**Option 1 — PowerShell (recommended)**
```powershell
iwr https://raw.githubusercontent.com/om-ashish-soni/2nd-mem/main/install.ps1 | iex
```

**Option 2 — Scoop**
```powershell
scoop bucket add secondmem https://github.com/om-ashish-soni/scoop-secondmem
scoop install secondmem
```

**Option 3 — Manual**
Download `secondmem.exe` from GitHub Releases and add to your PATH.

**Option 4 — Build from source**
```powershell
git clone https://github.com/your-org/secondmem.git
cd secondmem
go build -o secondmem.exe .
```

### Verify Installation
```bash
secondmem --version
```

## 🚀 Quick Start

### 1. Initialize your knowledge base
```bash
secondmem init
```
This creates `~/.secondmem/` with your agent constitution (`skill.md`) and root hierarchy.

On Windows, this creates `C:\Users\<you>\.secondmem\`.

### 2. Set up authentication
```bash
# Authenticate with GitHub Copilot (recommended — only supported method)
secondmem auth copilot --device
```
This opens a device flow where you authorize via your browser. You need an active GitHub Copilot subscription.

### 3. Ingest your first knowledge
```bash
# From a text file
secondmem ingest article.txt

# Or directly from string
secondmem ingest "Airbnb found PMF by focusing on design-conscious travelers in 2008"

# Or from a tweet
secondmem ingest tweet.txt
```

### 4. Ask questions
```bash
secondmem ask "What do I know about product-market fit?"
secondmem ask "Summarize my notes on startup distribution strategies"
```

## 📖 Usage Examples

### Ingesting Different Content Types

```bash
# Blog post or article
secondmem ingest startup-blog-post.txt

# Twitter thread
secondmem ingest pieter-levels-thread.txt

# Research paper summary
secondmem ingest "Key insight from the transformer paper: attention is all you need"

# Multiple files at once (when ZIP support is added)
secondmem ingest research-papers.zip
```

### Querying Your Knowledge

```bash
# Factual questions
secondmem ask "What are the key signals of product-market fit?"

# Synthesis requests
secondmem ask "How do successful startups approach hiring?"

# With source citations
secondmem ask --cite "What insights do I have about deep work?"

# When knowledge doesn't exist yet
secondmem ask "What do I know about quantum computing?"
# → Suggests ingesting relevant content
```

### Managing Your Knowledge Base

```bash
# See the hierarchy structure
secondmem tree

# Get statistics
secondmem stats

# Validate integrity
secondmem validate

# Manual rebalance
secondmem rebalance

# LORE-GRAPH commands (v0.3)
secondmem graph stats        # Show knowledge graph statistics
secondmem graph validate     # Validate graph vs filesystem
secondmem graph rebuild      # Rebuild graph.db from .md files
secondmem graph search "query"  # Full-text search
secondmem graph connections file.md  # Show file connections
```

## 🎯 How It Works

### The Knowledge Base Structure
```
~/.secondmem/
├── skill.md                    # Agent constitution (rules for all operations)
├── config.toml                 # Provider keys and preferences
├── knowledge/                  # The actual knowledge database
│   ├── hierarchy.md           # Master table of contents
│   ├── ai-ml/
│   │   ├── hierarchy.md
│   │   ├── transformers-arch.md
│   │   └── attention-mechanism.md
│   ├── startups/
│   │   ├── hierarchy.md
│   │   ├── pmf-frameworks.md
│   │   └── fundraising-tactics.md
│   └── productivity/
│       ├── hierarchy.md
│       └── deep-work-notes.md
└── logs/
    ├── ingest.log
    └── query.log
```

### Ingest Flow
1. **Read constitution**: Agent loads `skill.md` rules
2. **Classify content**: Determine which topic directory this belongs to
3. **Find or create file**: Locate existing relevant `.md` file or create new one
4. **Write knowledge**: Store as structured markdown with source attribution
5. **Cross-reference**: Add bidirectional links to related content
6. **Rebalance**: Split oversized files, merge duplicates, update hierarchies

### Query Flow
1. **Navigate hierarchy**: Agent reads `hierarchy.md` files to find relevant areas
2. **Read content**: Pulls 2-5 most relevant `.md` files
3. **Synthesize answer**: Combines information with proper citations
4. **Handle gaps**: Suggests ingestion when knowledge is missing

### Key Design Decisions

- **No vector search**: The `hierarchy.md` files ARE the index. LLMs navigate like filesystem explorers.
- **File size limits**: No `.md` file exceeds 1116 lines — splits into subdirectories automatically.
- **Agent constitution**: Every operation starts by reading `skill.md` for consistent behavior.
- **Bidirectional cross-references**: Knowledge connections are always mutual.

## 🛠️ Commands Reference

### Core Commands

| Command | Description |
|---------|-------------|
| `secondmem init` | Initialize `~/.secondmem/` with agent constitution |
| `secondmem ingest <source>` | Add knowledge from file or string |
| `secondmem ask <query>` | Query the knowledge base |
| `secondmem auth <provider>` | Set up LLM provider authentication |

### Management Commands

| Command | Description |
|---------|-------------|
| `secondmem tree` | Display knowledge base hierarchy |
| `secondmem stats` | Show file counts and topic breakdown |
| `secondmem validate` | Check all links and structure integrity |
| `secondmem rebalance` | Manually trigger knowledge base reorganization |

### LORE-GRAPH Commands (v0.3)

| Command | Description |
|---------|-------------|
| `secondmem graph stats` | Show knowledge graph statistics (nodes, edges, FTS entries) |
| `secondmem graph validate` | Validate graph.db matches filesystem |
| `secondmem graph rebuild` | Rebuild graph.db from all .md files |
| `secondmem graph search "query"` | Full-text search across knowledge graph |
| `secondmem graph connections file.md` | Show all connections for a specific file |

### Configuration

| Command | Description |
|---------|-------------|
| `secondmem auth copilot --device` | Authenticate with GitHub Copilot |
| `secondmem auth copilot --list-models` | List available Copilot models |
| `secondmem auth status` | Show current provider and configuration |

### Flags and Options

#### `ingest` options
- `--watch <dir>`: Monitor directory for new files (planned)
- `--dry-run`: Show what would be ingested without doing it

#### `ask` options
- `--cite`: Include source file citations in answers
- `--provider <name>`: Override default LLM provider for this query

#### `tree` options
- `--depth <n>`: Limit hierarchy depth displayed

#### `rebalance` options
- `--dry-run`: Show what changes would be made
- `--full`: Rebalance entire knowledge base (not just affected areas)

## 🏗️ Architecture

### Windows Notes
- Knowledge base stored at: `C:\Users\<you>\.secondmem\`
- Best terminal: Windows Terminal or PowerShell 7+
- CMD is supported but falls back to ASCII symbols (`[OK]`, `[WARN]`, `[FAIL]`)
- WSL2 users: use the Linux binary instead for the best experience
- Clipboard integration uses the built-in `clip` command
- Browser opening uses `rundll32 url.dll,FileProtocolHandler`

### System Components

- **CLI Layer**: Command parsing and user interaction (Cobra framework)
- **Agent Core**: LLM-powered logic for ingest, query, and rebalance operations
- **Provider Abstraction**: Unified interface for OpenAI, Anthropic, Groq, GitHub Copilot
- **Knowledge Engine**: File operations, hierarchy management, cross-referencing
- **LORE-GRAPH**: SQLite-based knowledge graph with FTS5 for relationship detection and search
- **Config System**: TOML-based configuration with provider credentials

### LLM Provider Support

| Provider | Model | Best For |
|----------|-------|----------|
| **GitHub Copilot** | claude-haiku-4.5 (default) | Fast, included with your Copilot subscription |
| **GitHub Copilot** | claude-sonnet-4.6 | Complex reasoning tasks |
| **GitHub Copilot** | gpt-5-mini | Balanced performance |
| **GitHub Copilot** | gemini-3.1-pro-preview | Google's latest model |

Available models depend on your GitHub Copilot subscription tier. Run `secondmem auth copilot --list-models` to see what's available to you.

### Knowledge Organization Rules

- **Taxonomy**: 9 top-level categories (ai-ml, startups, engineering, etc.)
- **Naming**: Kebab-case, semantic filenames (max 5 words)
- **Structure**: Every directory has `hierarchy.md`, files never exceed 1116 lines
- **Connections**: Bidirectional cross-references between related content

## 🤝 Contributing

### Development Setup
```bash
git clone https://github.com/your-org/secondmem.git
cd secondmem
go mod download
go build
```

### Testing
```bash
go test ./...
```

### Code Organization
- `cmd/`: CLI command implementations
- `agent/`: Core business logic (ingest, query, rebalance)
- `providers/`: LLM provider integrations
- `config/`: Configuration management
- `parsers/`: Input format parsers (txt, pdf, zip)

### Agent Constitution
All behavior is governed by `skill.md` — the agent reads this before every operation. When adding features, update `skill.md` first.

## 📄 License

MIT License - see LICENSE file for details.

## Acknowledgments

Made by om-ashish-soni.

Inspired in part by [Andrej Karpathy's tweet](https://x.com/karpathy/status/2039805659525644595?s=20).

Thanks to [Heet Vadiya](https://github.com/heetvadiya) for the support.

Thanks to open-code and GitHub Copilot for supporting this CLI.

---

*secondmem v0.1 — The markdown-native knowledge revolution begins.*
