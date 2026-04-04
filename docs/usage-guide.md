# Usage Guide

This guide covers advanced usage patterns, best practices, and real-world scenarios for getting the most out of secondmem. Assumes you have completed the [Getting Started](getting-started.md) tutorial.

## 📚 Advanced Ingestion Patterns

### Ingesting Different Content Types

#### Text Files
```bash
# Blog posts
secondmem ingest blog-post.txt

# Research notes
secondmem ingest research-notes.txt

# Meeting summaries
secondmem ingest meeting-notes.txt
```

#### Direct Strings
```bash
# Quick notes
secondmem ingest "Airbnb raised $600k seed round in 2009"

# Tweet insights
secondmem ingest "Levelsio: Build in public. Ship daily. Revenue is king."

# Article summaries
secondmem ingest "Key insight from Andreessen: Product-market fit is felt, not measured"
```

#### Large Content
For long articles or books, distill first:
```bash
# Extract key points before ingesting
secondmem ingest "Book: 'The Lean Startup' - Core concepts: Build-Measure-Learn loop, Minimum Viable Product, Pivot vs Persevere"
```

### Batch Ingestion

**Linux/macOS:**
```bash
# Ingest multiple files
for file in *.txt; do
  secondmem ingest "$file"
done

# With error handling
for file in research/*.txt; do
  if secondmem ingest "$file"; then
    echo "✓ Ingested $file"
  else
    echo "✗ Failed to ingest $file"
  fi
done
```

**Windows (PowerShell):**
```powershell
# Ingest multiple files
Get-ChildItem *.txt | ForEach-Object { secondmem ingest $_.Name }

# With error handling
Get-ChildItem research\*.txt | ForEach-Object {
  if (secondmem ingest $_.Name) {
    Write-Host "✓ Ingested $($_.Name)"
  } else {
    Write-Host "✗ Failed to ingest $($_.Name)"
  }
}
```

## 🔍 Advanced Querying

### Query Strategies

#### Specific Questions
```bash
# Get precise information
secondmem ask "What are the exact steps for A/B testing?"

# Request comparisons
secondmem ask "Compare top-down vs bottom-up market sizing"

# Ask for examples
secondmem ask "Give me examples of successful startup pivots"
```

#### Citation Tracking
```bash
# Always use --cite to see sources
secondmem ask --cite "What do I know about growth hacking?"

# Check source credibility
secondmem ask --cite "Sources on venture capital terms?"
```

#### Iterative Refinement
```bash
# Start broad
secondmem ask "What do I know about marketing?"

# Then drill down
secondmem ask "What are my notes on content marketing specifically?"
secondmem ask "Any examples of viral marketing campaigns?"
```

### Handling Query Results

#### When Knowledge Doesn't Exist
```
I don't have knowledge on "quantum computing" yet.

To add it, run:
  secondmem ingest your-quantum-notes.txt

Closest related knowledge I do have:
  - ai-ml/transformers.md: Deep learning fundamentals
```

#### Managing Multiple Results
```bash
# Ask for synthesis when you have scattered knowledge
secondmem ask "Synthesize all my thoughts on team building"

# Request organization
secondmem ask "Organize my startup advice by stage: idea → launch → growth"
```

## 📁 Knowledge Base Management

### Understanding the Structure

Your knowledge base follows this hierarchy:

**Linux/macOS:**
```
~/.secondmem/knowledge/
├── hierarchy.md              # Root table of contents
├── ai-ml/                    # Topic directories
│   ├── hierarchy.md         # Directory TOC
│   ├── transformers.md      # Content files
│   └── neural-networks.md
├── startups/
│   ├── hierarchy.md
│   ├── pmf-frameworks.md
│   └── fundraising.md
└── productivity/
    ├── hierarchy.md
    └── deep-work.md
```

**Windows:** Paths resolve to `C:\Users\<username>\.secondmem\knowledge\` with `\` separators.

### Topic Organization

secondmem uses 9 top-level topics:
- `ai-ml/` - Machine learning, LLMs, research
- `startups/` - Business strategy, fundraising, growth
- `engineering/` - Software development, architecture
- `productivity/` - Work habits, tools, focus
- `mental-models/` - Thinking frameworks, decision-making
- `people-insights/` - Interviews, thought leaders, tweets
- `research/` - Academic papers, studies
- `business/` - Go-to-market, sales, marketing
- `personal/` - Personal notes, goals, reflections

### File Naming Conventions

Content files follow semantic naming:
- `kebab-case.md` (e.g., `attention-mechanism.md`)
- Max 5 words (e.g., `deep-learning-optimization-techniques.md` ❌ too long)
- Descriptive but concise (e.g., `startup-fundraising-tactics.md` ✅)

## 🔧 Maintenance & Optimization

### Regular Rebalancing

```bash
# Manual rebalance (happens automatically after ingests)
secondmem rebalance

# Preview changes before applying
secondmem rebalance --dry-run
```

Rebalancing:
- Splits files >1116 lines into subdirectories
- Merges highly similar files
- Updates cross-references
- Fixes broken hierarchy links

### Validation & Integrity Checks

```bash
# Check all links are valid
secondmem validate

# Get comprehensive statistics
secondmem stats

# View the full hierarchy
secondmem tree

# Limit depth for large knowledge bases
secondmem tree --depth 3
```

### Backup & Sync

Since your knowledge base is just files, you can:

**Linux/macOS:**
```bash
# Git version control
cd ~/.secondmem
git init
git add .
git commit -m "Knowledge base snapshot"

# Sync to cloud storage
rsync -av ~/.secondmem/ /path/to/backup/

# Export for sharing
zip -r knowledge-base.zip ~/.secondmem/knowledge/
```

**Windows (PowerShell):**
```powershell
# Git version control
cd "$env:USERPROFILE\.secondmem"
git init
git add .
git commit -m "Knowledge base snapshot"

# Sync to cloud storage
robocopy "$env:USERPROFILE\.secondmem" "D:\backup\.secondmem" /MIR

# Export for sharing
Compress-Archive -Path "$env:USERPROFILE\.secondmem\knowledge" -DestinationPath knowledge-base.zip
```

## 🎯 Best Practices

### Content Ingestion

#### Quality Over Quantity
- **Distill before ingesting**: Extract key insights, not full text
- **Add context**: Include source attribution and your thoughts
- **Be specific**: "Airbnb's growth hack was professional photography" vs "Airbnb grew fast"

#### Consistent Formatting
```markdown
# Good format
## Topic: Product Strategy
**Source:** Blog post by [Author](link)
**Key insight:** Clear product vision beats feature bloat

# Less ideal
Some thoughts on products
From a blog
Products should be simple and focused
```

#### Source Attribution
Always include where knowledge came from:
- Book: "Inspired by 'The Lean Startup' by Eric Ries"
- Article: "From [Marc Andreessen's PMF essay](link)"
- Personal: "Personal experience at Company X"

### Query Optimization

#### Ask Specific Questions
```bash
# Better: specific and actionable
secondmem ask "What are 3 proven ways to validate product-market fit?"

# Worse: vague
secondmem ask "Tell me about startups"
```

#### Use Follow-up Queries
```bash
# First query
secondmem ask "What do I know about A/B testing?"

# Follow up based on results
secondmem ask "Show me examples of A/B tests I've saved"
```

### Knowledge Organization

#### Cross-Reference Related Content
When ingesting, think about connections:
- "This growth strategy relates to my PMF notes"
- "This technical concept connects to my engineering principles"

#### Regular Review
```bash
# Check what's been added recently
secondmem stats

# Review old content for updates
secondmem ask "What are my outdated business assumptions?"
```

## 🌟 Advanced Scenarios

### Building a Research Knowledge Base

```bash
# Ingest research papers (summarized)
secondmem ingest "Paper: 'Attention is All You Need' - Transformers, self-attention, O(n²) complexity"

# Add related insights
secondmem ingest "Key insight: BERT uses bidirectional attention vs GPT's unidirectional"

# Query across papers
secondmem ask "Compare transformer architectures I've studied"
```

### Startup Advisor Knowledge Base

```bash
# Collect advice from multiple sources
secondmem ingest "Tweet: @levelsio 'Build in public. Ship daily. Revenue is king.'"
secondmem ingest "YC Advice: Always be fundraising, even when you don't need money"
secondmem ingest "Personal: My failed startup taught me to validate PMF before scaling"

# Get comprehensive advice
secondmem ask "Synthesize all advice on when to raise venture capital"
```

### Engineering Decision Framework

```bash
# Document architectural decisions
secondmem ingest "Decision: Chose PostgreSQL over MongoDB for ACID compliance in financial data"

# Add trade-offs
secondmem ingest "Trade-off: SQL complexity vs data consistency requirements"

# Query for similar decisions
secondmem ask "What are my documented architectural trade-offs?"
```

## 🔄 Integration Patterns

### With Note-Taking Apps

```bash
# Export from Roam/Notion as markdown
# Then ingest key insights
secondmem ingest roam-export.md

# Focus on synthesis over raw notes
secondmem ingest "Key insight from my Roam graph: Linking ideas creates unexpected connections"
```

### With Browser Bookmarks

```bash
# Save article summaries
secondmem ingest "Article: 'How Stripe scaled to billions' - Key: Dogfood your product, hire generalists"

# Track reading list
secondmem ingest "To read: 'The Hard Thing About Hard Things' by Ben Horowitz"
```

### With Meeting Notes

```bash
# After meetings, distill key decisions
secondmem ingest "Meeting: Product roadmap - Decided to prioritize mobile app over web first"

# Track action items
secondmem ingest "Action: Research React Native vs Flutter for mobile development"
```

## 📊 Monitoring & Analytics

### Track Knowledge Growth

```bash
# Regular statistics check
secondmem stats
```

**Linux/macOS:**
```bash
# Count files
secondmem tree | grep -c "\.md$"

# Check recent activity
tail ~/.secondmem/logs/ingest.log
```

**Windows (PowerShell):**
```powershell
# Count files
(secondmem tree | Select-String "\.md$").Count

# Check recent activity
Get-Content -Tail 20 "$env:USERPROFILE\.secondmem\logs\ingest.log"
```

### Quality Assessment

**Linux/macOS:**
```bash
# Validate structure
secondmem validate

# Check for orphaned files
find ~/.secondmem/knowledge/ -name "*.md" -exec grep -l "hierarchy\.md" {} \; | wc -l
```

**Windows (PowerShell):**
```powershell
# Validate structure
secondmem validate

# Check for orphaned files
(Get-ChildItem -Recurse "$env:USERPROFILE\.secondmem\knowledge" -Filter "*.md" | Select-String "hierarchy\.md" | Select-Object -ExpandProperty Path -Unique).Count
```

## 🚨 Troubleshooting Advanced Issues

### Performance Issues

If queries are slow:
- Check your LLM provider status: `secondmem auth status`
- Try a different provider: `secondmem auth switch`
- Reduce query scope: ask more specific questions

### Organization Problems

If knowledge feels disorganized:
- Run manual rebalance: `secondmem rebalance`
- Check hierarchy validity: `secondmem validate`
- Consider manual reorganization of topic directories

### Content Quality Issues

If answers seem off:
- Review source attribution in your files
- Check for contradictory information
- Update outdated content with fresh insights

## 🎯 Pro Tips

1. **Ingest immediately**: Add knowledge right after consuming it
2. **Use semantic filenames**: `customer-discovery-methods.md` beats `notes-3.md`
3. **Cite everything**: Future-you will thank present-you
4. **Query iteratively**: Start broad, drill down with follow-ups
5. **Rebalance regularly**: Keep your knowledge base tidy
6. **Backup religiously**: Your knowledge base is valuable

## 📚 Further Reading

- [Architecture Guide](architecture.md) - How secondmem works internally
- [API Reference](api-reference.md) - Complete command documentation
- [Troubleshooting](troubleshooting.md) - Solutions to common problems

---

*Advanced usage patterns verified with real knowledge bases containing 100+ files*