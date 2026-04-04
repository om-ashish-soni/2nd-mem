# API Reference

Complete technical reference for all secondmem commands, options, and configuration. This is the authoritative source for CLI usage.

## 📋 Command Overview

### Core Commands

| Command | Description | Aliases |
|---------|-------------|---------|
| `secondmem init` | Initialize knowledge base | - |
| `secondmem ingest` | Add content to knowledge base | - |
| `secondmem ask` | Query knowledge base | - |
| `secondmem rebalance` | Maintain knowledge structure | - |
| `secondmem tree` | Display hierarchy | - |
| `secondmem stats` | Show statistics | - |
| `secondmem validate` | Check integrity | - |

### Authentication Commands

| Command | Description |
|---------|-------------|
| `secondmem auth openai` | Configure OpenAI | - |
| `secondmem auth anthropic` | Configure Anthropic | - |
| `secondmem auth groq` | Configure Groq | - |
| `secondmem auth github` | Configure GitHub Copilot | - |
| `secondmem auth status` | Show auth status | - |
| `secondmem auth switch` | Switch provider | - |

## 🚀 secondmem init

Initialize a new secondmem knowledge base.

### Synopsis
```bash
secondmem init [flags]
```

### Description
Creates the directory structure and configuration files required for secondmem operation. This command must be run before using any other secondmem features.

### Options
```bash
-h, --help          help for init
      --path string   Custom path for secondmem directory (default "~/.secondmem")
```

### Examples
```bash
# Initialize with default path
secondmem init

# Initialize with custom path
secondmem init --path ./my-knowledge-base
```

### Output
```
Initializing secondmem knowledge base at /home/user/.secondmem/
Created: /home/user/.secondmem/skill.md
Created: /home/user/.secondmem/config.toml
Created: /home/user/.secondmem/knowledge/hierarchy.md
Created: /home/user/.secondmem/logs/
Knowledge base initialized successfully!
```

### Files Created
- `~/.secondmem/skill.md` - Agent constitution defining behavior rules
- `~/.secondmem/config.toml` - Configuration file with provider settings
- `~/.secondmem/knowledge/hierarchy.md` - Root table of contents
- `~/.secondmem/logs/` - Directory for operation logs

## 📥 secondmem ingest

Add new content to the knowledge base from files or direct input.

### Synopsis
```bash
secondmem ingest [source] [flags]
```

### Description
Parses content from various sources, classifies it into the appropriate topic, and stores it as structured markdown. Triggers automatic rebalancing after ingestion.

### Arguments
- `source`: Path to file, URL, or direct string content

### Options
```bash
-h, --help   help for ingest
```

### Supported Input Formats
- **Text files** (`.txt`): Plain text content
- **Direct strings**: Quoted text passed as argument
- **Future**: PDF files, ZIP archives, folder watching

### Examples
```bash
# Ingest from text file
secondmem ingest article.txt

# Ingest direct string
secondmem ingest "Airbnb found PMF by focusing on design-conscious travelers"

# Ingest from standard input
echo "Content here" | secondmem ingest -

# Batch ingest multiple files
for file in *.txt; do secondmem ingest "$file"; done
```

### Process Flow
1. Read agent constitution (`skill.md`)
2. Parse and extract content from source
3. Classify content into taxonomy topic
4. Find or create appropriate `.md` file
5. Write content with proper formatting
6. Update directory `hierarchy.md`
7. Add cross-references to related content
8. Trigger rebalance operation
9. Log operation to `ingest.log`

### Output Format
```
Reading constitution from ~/.secondmem/skill.md
Classified content as: startups
Created: ~/.secondmem/knowledge/startups/pmf-frameworks.md
Updated: ~/.secondmem/knowledge/startups/hierarchy.md
Updated: ~/.secondmem/knowledge/hierarchy.md
Rebalance completed
Ingest logged to ~/.secondmem/logs/ingest.log
```

## 💬 secondmem ask

Query the knowledge base with natural language questions.

### Synopsis
```bash
secondmem ask [query] [flags]
```

### Description
Navigates the knowledge hierarchy to find relevant information, synthesizes answers from multiple sources, and provides citations when requested.

### Arguments
- `query`: Natural language question or search term

### Options
```bash
      --cite   Include source file citations in answer
-h, --help   help for ask
```

### Query Process
1. Read agent constitution
2. Read root `hierarchy.md`
3. Identify 1-3 most relevant topic directories
4. Read directory `hierarchy.md` files
5. Identify 2-5 most relevant content files
6. Read and analyze content files
7. Synthesize coherent answer
8. Include source citations if `--cite` flag used

### Examples
```bash
# Basic query
secondmem ask "What do I know about product-market fit?"

# With citations
secondmem ask --cite "What are the key signals of PMF?"

# Specific questions
secondmem ask "Compare top-down vs bottom-up market sizing"

# Synthesis requests
secondmem ask "Summarize my notes on startup growth strategies"
```

### Output Formats

#### Standard Answer
```
Product-market fit occurs when a product satisfies strong market demand.
Key indicators include organic growth, user enthusiasm, and clear pain point solution.

This information comes from your PMF frameworks and startup growth notes.
```

#### With Citations
```
Product-market fit occurs when a product satisfies strong market demand.

Sources:
- startups/pmf-frameworks.md
- startups/growth-strategies.md
```

#### No Knowledge Found
```
I don't have knowledge on "quantum computing" yet.

To add it, run:
  secondmem ingest your-quantum-notes.txt

Closest related knowledge I do have:
  - ai-ml/neural-networks.md: Neural network fundamentals
  - ai-ml/deep-learning.md: Deep learning concepts
```

## ⚖️ secondmem rebalance

Maintain knowledge base structure through automatic organization.

### Synopsis
```bash
secondmem rebalance [flags]
```

### Description
Performs comprehensive maintenance on the knowledge base: splits oversized files, merges duplicates, validates links, and updates hierarchies. Runs automatically after every ingest but can be triggered manually.

### Options
```bash
      --dry-run   Show what changes would be made without applying them
-h, --help        help for rebalance
      --full      Rebalance entire knowledge base (default: affected areas only)
```

### Rebalance Operations

#### File Size Check
- Identifies `.md` files exceeding 1116 lines
- Splits large files into themed subdirectories
- Updates parent hierarchies and cross-references

#### Merge Detection
- Finds files with >70% semantic overlap
- Merges redundant content
- Keeps most descriptive filename
- Updates all references

#### Link Validation
- Verifies all `hierarchy.md` entries exist
- Checks cross-reference targets are valid
- Removes dead links and orphaned entries

#### Hierarchy Sync
- Regenerates all `hierarchy.md` files
- Ensures directory structure matches content
- Updates statistics and timestamps

### Examples
```bash
# Standard rebalance (affected areas only)
secondmem rebalance

# Preview changes
secondmem rebalance --dry-run

# Full knowledge base rebalance
secondmem rebalance --full
```

### Output Format
```
Starting rebalance (scope: affected)
Checks completed:
  Splits: 0
  Merges: 1 (startup-notes.md + growth-tips.md → startup-strategies.md)
  Dead links removed: 2
  Cross-refs fixed: 3
  Hierarchies updated: 5
Duration: 2.3s
Rebalance completed
```

## 🌳 secondmem tree

Display the knowledge base hierarchy as a tree structure.

### Synopsis
```bash
secondmem tree [flags]
```

### Description
Visualizes the directory and file structure of your knowledge base, showing how content is organized hierarchically.

### Options
```bash
      --depth int   Maximum depth to display (default: unlimited)
-h, --help          help for tree
```

### Examples
```bash
# Full tree
secondmem tree

# Limited depth
secondmem tree --depth 2

# Just top-level topics
secondmem tree --depth 1
```

### Output Format
```
~/.secondmem/knowledge/
├── hierarchy.md
├── ai-ml/
│   ├── hierarchy.md
│   ├── transformers.md
│   └── attention-mechanism.md
├── startups/
│   ├── hierarchy.md
│   ├── pmf-frameworks.md
│   └── fundraising/
│       ├── hierarchy.md
│       ├── seed-rounds.md
│       └── series-a.md
└── productivity/
    ├── hierarchy.md
    └── deep-work.md
```

## 📊 secondmem stats

Display comprehensive knowledge base statistics.

### Synopsis
```bash
secondmem stats [flags]
```

### Description
Provides quantitative overview of knowledge base contents, growth metrics, and organizational health.

### Options
```bash
-h, --help   help for stats
```

### Examples
```bash
secondmem stats
```

### Output Format
```
Knowledge Base Statistics:
Total topics: 8
Total files: 47
Total lines: 8,234
Last ingested: 2026-04-04 14:30:15
Last rebalanced: 2026-04-04 14:35:22

Topic Breakdown:
- ai-ml: 12 files, 2,145 lines
- startups: 15 files, 3,421 lines
- engineering: 8 files, 1,234 lines
- productivity: 6 files, 892 lines
- mental-models: 4 files, 567 lines
- people-insights: 2 files, 975 lines

File Size Distribution:
- Small (1-100 lines): 23 files
- Medium (101-500 lines): 18 files
- Large (501-1116 lines): 6 files
- Oversized (>1116 lines): 0 files
```

## ✅ secondmem validate

Check knowledge base integrity and identify issues.

### Synopsis
```bash
secondmem validate [flags]
```

### Description
Performs comprehensive validation of knowledge base structure, links, and consistency. Reports any issues found.

### Options
```bash
-h, --help   help for validate
```

### Validation Checks

#### Structural Integrity
- All directories have `hierarchy.md`
- All `hierarchy.md` files are valid markdown
- Directory structure matches hierarchy declarations

#### Link Validation
- All files listed in `hierarchy.md` exist
- All cross-references resolve to valid targets
- No broken relative links

#### Content Consistency
- File sizes within limits (<1116 lines)
- Naming conventions followed (kebab-case, semantic)
- Required metadata present (topic, source, etc.)

### Examples
```bash
secondmem validate
```

### Output Format
```
Validation Results:
✅ Structure: All directories have hierarchy.md
✅ Links: All hierarchy entries resolve
⚠️  Cross-references: 2 broken links found
  - startups/pmf-frameworks.md → invalid-link.md
  - ai-ml/transformers.md → missing-file.md
✅ File sizes: All files within limits
✅ Naming: All files follow conventions

Issues found: 2
Fix recommended: Run 'secondmem rebalance' to repair
```

## 🔑 Authentication Commands

### secondmem auth openai

Configure OpenAI API access.

```bash
secondmem auth openai
```

Prompts for API key, validates, and saves to `config.toml`.

### secondmem auth anthropic

Configure Anthropic API access.

```bash
secondmem auth anthropic
```

Prompts for API key from Anthropic console.

### secondmem auth groq

Configure Groq API access.

```bash
secondmem auth groq
```

Prompts for API key from Groq console.

### secondmem auth github

Configure GitHub Copilot access.

```bash
secondmem auth github
```

Initiates OAuth device flow for Copilot token.

### secondmem auth status

Show current authentication configuration.

```bash
secondmem auth status
```

Output:
```
Active provider: openai
API Key: sk-****masked**** (configured)
Available providers: openai, anthropic, groq, github
```

### secondmem auth switch

Interactively switch active LLM provider.

```bash
secondmem auth switch
```

Presents menu of configured providers.

## ⚙️ Configuration

### Configuration File

Location: `~/.secondmem/config.toml`

```toml
[model]
provider = "openai"  # active provider

[knowledge]
path = "~/.secondmem/knowledge"
max_file_lines = 1116

[openai]
api_key = "sk-xxxx"
model = "gpt-4o"

[anthropic]
api_key = "sk-ant-xxxx"
model = "claude-sonnet-4-5"

[groq]
api_key = "gsk_xxxx"
model = "llama-3.3-70b-versatile"

[github]
token = "ghu_xxxx"
```

### Environment Variables

- `SECONDMEM_PATH`: Override default knowledge base path
- `OPENAI_API_KEY`: Set OpenAI key (alternative to config)
- `ANTHROPIC_API_KEY`: Set Anthropic key
- `GROQ_API_KEY`: Set Groq key

## 📝 File Formats

### Content Files (.md)

```markdown
# {Title: Human-readable, describes content}

**Topic:** {taxonomy-category}
**Source:** {tweet|blog|article|note|pdf|direct}
**Ingested:** {YYYY-MM-DD}

---

## {Section Heading}

{Content with proper attribution}

## Related
- [see also: {topic}](../path/to/related.md)
```

### hierarchy.md Format

```markdown
# Hierarchy: {Topic Name}

## Overview
{2-4 sentences describing directory contents}

## Contents

### Files
- [filename.md](filename.md) — {one-line description}

### Subdirectories
- [subdir/](subdir/hierarchy.md) — {description}

## Key Concepts Covered
- {concept 1}
- {concept 2}

## Cross-References
- [see also: {topic}](../other-dir/file.md)

## Last Updated
{YYYY-MM-DD}
```

## 🚨 Error Codes

| Code | Description | Resolution |
|------|-------------|------------|
| 1 | Configuration error | Check `config.toml` syntax |
| 2 | Authentication failed | Run `secondmem auth status` |
| 3 | File not found | Verify file paths |
| 4 | LLM API error | Check provider status and keys |
| 5 | Validation failed | Run `secondmem validate` |

## 📊 Exit Codes

- `0`: Success
- `1`: General error
- `2`: Authentication/configuration error
- `3`: File system error
- `4`: LLM provider error
- `5`: Validation error

## 🔧 Global Options

Available on all commands:

```bash
      --log-level string   Log level: debug, info, warn, error (default "info")
-h, --help                 Show help for command
```

---

*Reference generated from secondmem v0.1 CLI. Commands subject to change.*