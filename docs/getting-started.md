# Getting Started Tutorial

Welcome to secondmem! This tutorial will take you from zero to querying your first knowledge base in about 15 minutes. We'll cover the complete workflow: setup, ingestion, and querying.

## 🎯 What You'll Learn

By the end of this tutorial, you'll know how to:
- Initialize your personal knowledge base
- Configure authentication for an LLM provider
- Ingest your first piece of knowledge
- Query your knowledge base with natural language
- Understand how secondmem organizes information

## 📋 Prerequisites

- secondmem installed (see [Installation](installation.md))
- A GitHub account with an active Copilot subscription
- About 15 minutes of time

## 🚀 Step 1: Initialize Your Knowledge Base

First, let's set up your personal knowledge base. This creates the directory structure and configuration files.

```bash
secondmem init
```

**What happens:**
- Creates `~/.secondmem/` directory (on Windows: `C:\Users\<username>\.secondmem\`)
- Generates `skill.md` (the agent constitution that defines behavior)
- Creates `config.toml` (your configuration file)
- Sets up `knowledge/` directory (where your knowledge lives)
- Initializes root `hierarchy.md` (the table of contents)

**Expected output:**
```
Initialized secondmem at ~/.secondmem
```

> **Windows users:** Paths will show `C:\Users\<username>\.secondmem` instead of `~/.secondmem`.

## 🔑 Step 2: Set Up Authentication

secondmem uses **GitHub Copilot** as the LLM provider. You need an active GitHub Copilot subscription (included with GitHub Pro, Enterprise, or as a standalone add-on).

### Authenticate with GitHub Copilot

```bash
secondmem auth copilot --device
```

**What happens:**
1. You'll see a disclaimer — type `y` to continue
2. A device code and URL will be displayed:
   ```
   Open this URL in your browser: https://github.com/login/device
   Enter code: XXXX-XXXX
   ```
3. Open the URL in your browser, enter the code, and authorize
4. The CLI will automatically poll and save the token

**Expected output:**
```
✓ Authenticated
✓ Copilot subscription verified: <your-plan>
✓ Saved to ~/.secondmem/config.toml
Provider: copilot (device-flow mode) | model: claude-haiku-4.5
```

### Verify Authentication

```bash
secondmem auth status
```

You should see:
```
Active provider: copilot
GitHub Copilot: ghu_****masked**** (mode: device, model: claude-haiku-4.5)
```

## 📥 Step 3: Ingest Your First Knowledge

Now let's add some knowledge to your base. We'll start with a simple text file.

### Create a Sample File

Create a text file with some knowledge:

**Linux/macOS:**
```bash
cat > my-first-knowledge.txt << 'EOF'
# Product-Market Fit

Product-market fit occurs when a product satisfies a strong market demand.
It's the moment when your product has found its ideal customer segment.

Key indicators:
- Users love your product and tell others about it
- Organic growth happens without heavy marketing spend
- Users are disappointed when features are removed
- The product solves a real pain point

Source: Inspired by Marc Andreessen's PMF Framework
EOF
```

**Windows (PowerShell):**
```powershell
@"
# Product-Market Fit

Product-market fit occurs when a product satisfies a strong market demand.
It's the moment when your product has found its ideal customer segment.

Key indicators:
- Users love your product and tell others about it
- Organic growth happens without heavy marketing spend
- Users are disappointed when features are removed
- The product solves a real pain point

Source: Inspired by Marc Andreessen's PMF Framework
"@ | Out-File -Encoding UTF8 my-first-knowledge.txt
```

### Ingest the Content

```bash
secondmem ingest my-first-knowledge.txt
```

**What happens:**
1. Agent reads your `skill.md` constitution
2. Parses the text content
3. Classifies it into the appropriate topic directory (`startups/`)
4. Creates a new file: `pmf-frameworks.md`
5. Updates the directory's `hierarchy.md`
6. Updates the root `hierarchy.md`
7. Adds cross-references if relevant
8. Rebalances the knowledge base structure

**Expected output:**
```
Classified content as: startups
Created: ~/.secondmem/knowledge/startups/pmf-frameworks.md
Updated: ~/.secondmem/knowledge/startups/hierarchy.md
Updated: ~/.secondmem/knowledge/hierarchy.md
Rebalance completed
```

> **Windows users:** Paths will use backslash separators, e.g. `C:\Users\<you>\.secondmem\knowledge\startups\pmf-frameworks.md`.

## 💬 Step 4: Query Your Knowledge

Now let's ask questions about what you've stored!

### Basic Query

```bash
secondmem ask "What do I know about product-market fit?"
```

**Expected response:**
```
Product-market fit occurs when a product satisfies a strong market demand. It's the moment when your product has found its ideal customer segment.

Key indicators include:
- Users love your product and tell others about it
- Organic growth happens without heavy marketing spend
- Users are disappointed when features are removed
- The product solves a real pain point

This information comes from your notes on PMF frameworks.
```

### Query with Citations

```bash
secondmem ask --cite "what are the signs of PMF?"
```

This shows the source files used to generate the answer.

## 🔍 Step 5: Explore Your Knowledge Base

Let's see how secondmem organized your knowledge.

### View the Hierarchy

```bash
secondmem tree
```

**Expected output:**
```
~/.secondmem/knowledge/
├── hierarchy.md
└── startups/
    ├── hierarchy.md
    └── pmf-frameworks.md
```

### Check Statistics

```bash
secondmem stats
```

**Expected output:**
```
Knowledge Base Statistics:
Total topics: 1
Total files: 1
Total lines: 12
Last ingested: 2026-04-04 10:30:00
Last rebalanced: 2026-04-04 10:30:00

Topics:
- startups: 1 file, 12 lines
```

### Read the Generated Files

Let's see what the agent created:

**Linux/macOS:**
```bash
# View the content file
cat ~/.secondmem/knowledge/startups/pmf-frameworks.md

# View the hierarchy
cat ~/.secondmem/knowledge/startups/hierarchy.md
```

**Windows (PowerShell):**
```powershell
# View the content file
type "$env:USERPROFILE\.secondmem\knowledge\startups\pmf-frameworks.md"

# View the hierarchy
type "$env:USERPROFILE\.secondmem\knowledge\startups\hierarchy.md"
```

## 📝 Step 6: Add More Knowledge

Let's add a related piece of knowledge to see cross-referencing in action.

### Create Another File

**Linux/macOS:**
```bash
cat > startup-growth.txt << 'EOF'
# Startup Growth After PMF

Once you've achieved product-market fit, focus shifts to scalable growth.
The key is finding the right distribution channels for your product.

Distribution strategies:
- Content marketing and SEO
- Paid advertising (if unit economics allow)
- Strategic partnerships
- Word-of-mouth and referrals
- Sales teams for enterprise

Remember: distribution is often more important than the product itself.

Source: Personal notes on startup scaling
EOF
```

**Windows (PowerShell):**
```powershell
@"
# Startup Growth After PMF

Once you've achieved product-market fit, focus shifts to scalable growth.
The key is finding the right distribution channels for your product.

Distribution strategies:
- Content marketing and SEO
- Paid advertising (if unit economics allow)
- Strategic partnerships
- Word-of-mouth and referrals
- Sales teams for enterprise

Remember: distribution is often more important than the product itself.

Source: Personal notes on startup scaling
"@ | Out-File -Encoding UTF8 startup-growth.txt
```

### Ingest It

```bash
secondmem ingest startup-growth.txt
```

Notice how the agent might create cross-references between your PMF and growth content.

## 🔄 Step 7: See Rebalancing in Action

Add one more piece of knowledge to trigger rebalancing:

**Linux/macOS:**
```bash
cat > fundraising-basics.txt << 'EOF'
# Startup Fundraising Basics

Fundraising is about convincing investors to back your vision.
Key elements of a compelling pitch:

Problem: Clear, painful problem you're solving
Solution: How your product uniquely solves it
Market: Large, growing market opportunity
Team: Capable team to execute
Traction: Evidence that people want your solution

Always be fundraising - even when you don't need money.

Source: Y Combinator advice
EOF
```

**Windows (PowerShell):**
```powershell
@"
# Startup Fundraising Basics

Fundraising is about convincing investors to back your vision.
Key elements of a compelling pitch:

Problem: Clear, painful problem you're solving
Solution: How your product uniquely solves it
Market: Large, growing market opportunity
Team: Capable team to execute
Traction: Evidence that people want your solution

Always be fundraising - even when you don't need money.

Source: Y Combinator advice
"@ | Out-File -Encoding UTF8 fundraising-basics.txt
```

```bash
secondmem ingest fundraising-basics.txt
```

Now check the structure again:

```bash
secondmem tree --depth 2
```

You should see how secondmem organized related content.

## 🎉 Congratulations!

You've successfully:
- ✅ Set up your secondmem knowledge base
- ✅ Configured LLM authentication
- ✅ Ingested multiple pieces of knowledge
- ✅ Queried your knowledge base
- ✅ Seen automatic organization and cross-referencing

## 🔷 Step 8: Explore LORE-GRAPH (v0.3)

secondmem v0.3 includes a SQLite-based knowledge graph for enhanced navigation and search.

### Check Graph Status

```bash
secondmem graph stats
```

**Expected output:**
```
Knowledge Graph Stats
  Nodes (files):       3
  Directory nodes:      2
  Edges (relations):   3
  FTS index entries:   4
  graph.db size:       76.0 KB
```

### Validate Graph Consistency

```bash
secondmem graph validate
```

**Expected output:**
```
Graph Validation Results
  Files on disk:  3
  Nodes in graph: 3

All files on disk are indexed in the graph.
All graph nodes have corresponding files on disk.

Graph is in sync with filesystem.
```

### Rebuild Graph (if needed)

If graph.db is missing or out of sync:

```bash
secondmem graph rebuild
```

This re-extracts metadata from all .md files and rebuilds the graph.

### Test Graph Search

```bash
secondmem graph search "product-market fit"
```

Note: If you encounter NULL handling errors, use `secondmem ask` instead.

## 🧹 Clean Up (Optional)

If you want to start fresh:

**Linux/macOS:**
```bash
rm -rf ~/.secondmem/
secondmem init
```

**Windows (PowerShell):**
```powershell
Remove-Item -Recurse -Force "$env:USERPROFILE\.secondmem"
secondmem init
```

**Windows (CMD):**
```cmd
rmdir /s /q %USERPROFILE%\.secondmem
secondmem init
```

## 🚀 What's Next?

Now that you have the basics:
- Read the [Usage Guide](usage-guide.md) for advanced features
- Explore [LORE-GRAPH Feature Spec](features/SECONDMEM-GRAPH-hybrid-knowledge-graph.md) for graph capabilities
- Check [Architecture Overview](architecture.md) to understand how the system works
- Explore [examples](../examples/) for more use cases
- Check [Troubleshooting](troubleshooting.md) if you run into issues

## 🆘 Need Help?

- Run `secondmem --help` for CLI help
- Check `secondmem auth status` if queries fail
- Review [Troubleshooting](troubleshooting.md) for common issues

Happy knowledge managing! 🧠