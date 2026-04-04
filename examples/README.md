# Sample Content Examples

This directory contains sample content files you can use to test and explore secondmem. These examples demonstrate different types of knowledge and how they get organized.

## 🚀 Quick Start with Examples

```bash
# Ingest a sample article
secondmem ingest examples/sample-article.txt

# Ingest startup insights
secondmem ingest examples/startup-tweet.txt

# Ask about the content
secondmem ask "What do I know about product-market fit?"
secondmem ask --cite "What startup advice do I have?"
```

## 📁 Sample Files

### sample-article.txt
A blog post excerpt about product-market fit. Shows how articles get distilled into key insights.

### startup-tweet.txt
A Twitter thread from Pieter Levels about building in public. Demonstrates tweet ingestion.

### research-notes.txt
Personal notes on machine learning concepts. Shows how research gets organized.

### meeting-summary.txt
Meeting notes from a product strategy discussion. Demonstrates business content handling.

### code-example.txt
Technical notes about system design patterns. Shows engineering content classification.

## 🎯 Learning Objectives

Use these examples to learn:

- **Content Classification**: See how secondmem categorizes different types of knowledge
- **Query Responses**: Experience different answer styles and citation formats
- **Rebalancing**: Watch how the knowledge base organizes and cross-references content
- **Best Practices**: Learn effective ingestion patterns from real examples

## 🔄 Try the Full Workflow

**Linux/macOS:**
```bash
# 1. Ingest all examples
for file in examples/*.txt; do
  echo "Ingesting $file..."
  secondmem ingest "$file"
done

# 2. Explore the structure
secondmem tree
secondmem stats

# 3. Ask comprehensive questions
secondmem ask "What business insights do I have?"
secondmem ask "What do I know about AI and ML?"
secondmem ask "Any advice on building products?"

# 4. See cross-references emerge
secondmem rebalance
secondmem tree --depth 2
```

**Windows (PowerShell):**
```powershell
# 1. Ingest all examples
Get-ChildItem examples\*.txt | ForEach-Object {
  Write-Host "Ingesting $($_.Name)..."
  secondmem ingest $_.FullName
}

# 2. Explore the structure
secondmem tree
secondmem stats

# 3. Ask comprehensive questions
secondmem ask "What business insights do I have?"
secondmem ask "What do I know about AI and ML?"
secondmem ask "Any advice on building products?"

# 4. See cross-references emerge
secondmem rebalance
secondmem tree --depth 2
```

## 📝 Creating Your Own Examples

When creating sample content for testing:

1. **Include source attribution**: Helps with answer quality
2. **Add specific insights**: General content gets classified broadly
3. **Mix content types**: Articles, tweets, personal notes, research
4. **Test edge cases**: Very short content, ambiguous topics, duplicates

## 🧹 Cleanup

To remove example content:

**Linux/macOS:**
```bash
# Remove all knowledge
rm -rf ~/.secondmem/knowledge/*

# Reinitialize
secondmem init

# Or selective removal (advanced)
find ~/.secondmem/knowledge/ -name "*sample*" -delete
secondmem rebalance
```

**Windows (PowerShell):**
```powershell
# Remove all knowledge
Remove-Item "$env:USERPROFILE\.secondmem\knowledge\*" -Recurse

# Reinitialize
secondmem init

# Or selective removal (advanced)
Get-ChildItem -Recurse "$env:USERPROFILE\.secondmem\knowledge" -Filter "*sample*" | Remove-Item
secondmem rebalance
```

---

*These examples are designed to showcase secondmem's capabilities. Use them to explore before adding your own knowledge.*