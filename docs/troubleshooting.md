# Troubleshooting Guide

Common issues and their solutions when using secondmem. If you're stuck, check this guide first.

## 🚨 Quick Diagnosis

Run these commands to check your setup:

**Linux/macOS:**
```bash
# Check if secondmem is installed
which secondmem

# Verify knowledge base exists
ls -la ~/.secondmem/

# Check authentication status
secondmem auth status

# Validate knowledge base integrity
secondmem validate

# See recent activity
tail ~/.secondmem/logs/ingest.log
```

**Windows (PowerShell):**
```powershell
# Check if secondmem is installed
Get-Command secondmem

# Verify knowledge base exists
Get-ChildItem -Force "$env:USERPROFILE\.secondmem"

# Check authentication status
secondmem auth status

# Validate knowledge base integrity
secondmem validate

# See recent activity
Get-Content -Tail 20 "$env:USERPROFILE\.secondmem\logs\ingest.log"
```

## 📦 Installation Issues

### "command not found: secondmem"

**Symptoms:** `secondmem` command not recognized

**Solutions:**

1. **Check PATH**

   **Linux/macOS:**
   ```bash
   echo $PATH
   # Should include /usr/local/bin or ~/bin
   ```

   **Windows (PowerShell):**
   ```powershell
   $env:PATH
   # Should include %USERPROFILE%\.secondmem\bin or your install directory
   ```

2. **Reinstall**

   **Linux/macOS:**
   ```bash
   # If installed to custom location
   export PATH="$HOME/bin:$PATH"

   # Or reinstall globally
   sudo cp /path/to/secondmem /usr/local/bin/
   ```

   **Windows (PowerShell):**
   ```powershell
   # Check where secondmem.exe is located
   Get-Command secondmem | Select-Object -ExpandProperty Source

   # Re-download using install script
   iwr https://raw.githubusercontent.com/om-ashish-soni/2nd-mem/main/install.ps1 | iex
   ```

3. **Verify binary**

   **Linux/macOS:**
   ```bash
   ls -la /usr/local/bin/secondmem
   # Should show executable permissions (-rwxr-xr-x)
   ```

   **Windows (PowerShell):**
   ```powershell
   Get-Item "$env:USERPROFILE\.secondmem\bin\secondmem.exe" | Select-Object Name, Length, LastWriteTime
   ```

### Build Failures

**Symptoms:** `go build` fails during installation

**Solutions:**

1. **Check Go version**
   ```bash
   go version  # Should be 1.21+
   ```

2. **Clean and rebuild**
   ```bash
   cd /path/to/secondmem-source
   go clean
   go mod tidy
   go build -o secondmem .
   ```

3. **Check dependencies**
   ```bash
   go mod download
   ```

### Permission Denied

**Symptoms:** "Permission denied" during installation

**Solution:**

**Linux/macOS:**
```bash
# Install to user directory instead
mkdir -p ~/bin
cp secondmem ~/bin/
export PATH="$HOME/bin:$PATH"
echo 'export PATH="$HOME/bin:$PATH"' >> ~/.bashrc
```

**Windows (PowerShell):**
```powershell
# Install to user directory
$installDir = "$env:USERPROFILE\.secondmem\bin"
New-Item -ItemType Directory -Force -Path $installDir | Out-Null
Move-Item secondmem.exe $installDir\
# Add to PATH
$currentPath = [Environment]::GetEnvironmentVariable("PATH", "User")
if ($currentPath -notlike "*$installDir*") {
    [Environment]::SetEnvironmentVariable("PATH", "$currentPath;$installDir", "User")
}
```

## 🔑 Authentication Problems

### "Copilot token exchange failed" or "403 Forbidden"

**Symptoms:** Ingest or query commands fail with Copilot session token errors

**Solutions:**

1. **Re-authenticate with device flow**
   ```bash
   secondmem auth copilot --device
   ```
   This refreshes your OAuth token (device tokens expire periodically)

2. **Check your GitHub Copilot subscription**
   - Ensure you have an active Copilot subscription
   - Visit [github.com/settings/copilot](https://github.com/settings/copilot)

3. **Verify auth status**
   ```bash
   secondmem auth status
   ```

### "Model not supported" Error

**Symptoms:** `The requested model is not supported`

**Solution:** Your Copilot subscription may not have access to all models. List available models:
```bash
secondmem auth copilot --list-models
```
Then set a supported model:
```bash
secondmem auth copilot --device --model claude-haiku-4.5
```

### Slow or No Response

**Solutions:**

1. **Check authentication**
   ```bash
   secondmem auth status
   ```

2. **Re-authenticate**
   ```bash
   secondmem auth copilot --device
   ```

3. **Check knowledge base**
   ```bash
   secondmem stats  # Should show files > 0
   ```

4. **Validate structure**
   ```bash
   secondmem validate
   ```

## 📥 Ingestion Problems

### "Classification failed" or "No suitable directory found"

**Symptoms:** Ingest command fails to categorize content

**Solutions:**

1. **Check content quality**
   - Ensure input has clear topic and substance
   - Avoid too-short or ambiguous content

2. **Manual classification**
   - Content gets classified into one of 9 topics
   - Check if content fits: ai-ml, startups, engineering, etc.

3. **Review agent constitution**

   **Linux/macOS:**
   ```bash
   head -50 ~/.secondmem/skill.md
   ```

   **Windows (PowerShell):**
   ```powershell
   Get-Content -TotalCount 50 "$env:USERPROFILE\.secondmem\skill.md"
   ```

### File Parsing Errors

**Symptoms:** "Could not parse file" errors

**Solutions:**

1. **Check file format**
   - Currently supports plain text (.txt) files
   - Ensure UTF-8 encoding

2. **File permissions**

   **Linux/macOS:**
   ```bash
   ls -la your-file.txt
   # Should be readable (-r--)
   ```

   **Windows (PowerShell):**
   ```powershell
   Get-Item your-file.txt | Select-Object Name, Length, IsReadOnly
   ```

3. **File size**
   - Very large files (>10MB) may cause issues
   - Consider splitting large content

### "File already exists" Conflicts

**Symptoms:** Ingest suggests content already exists

**Solution:**
```bash
# Check what exists
secondmem ask "What do I already know about [topic]?"

# Ingest with different focus
secondmem ingest "Additional perspective on [topic]: [content]"
```

## 💬 Query Issues

### Slow or No Response

**Symptoms:** Queries take too long or return no results

**Solutions:**

1. **Check authentication**
   ```bash
   secondmem auth status
   ```

2. **Switch providers**
   ```bash
   secondmem auth switch  # Try a different LLM
   ```

3. **Check knowledge base**
   ```bash
   secondmem stats  # Should show files > 0
   ```

4. **Validate structure**
   ```bash
   secondmem validate
   ```

### Irrelevant or Wrong Answers

**Symptoms:** Answers don't match your knowledge

**Solutions:**

1. **Be more specific**
   ```bash
   # Instead of: "business advice"
   secondmem ask "What are my notes on startup fundraising?"
   ```

2. **Check source citations**
   ```bash
   secondmem ask --cite "question"
   ```

3. **Review content quality**
   - Check if ingested content has clear insights
   - Look at actual files:

   **Linux/macOS:**
   ```bash
   cat ~/.secondmem/knowledge/topic/file.md
   ```

   **Windows (PowerShell):**
   ```powershell
   type "$env:USERPROFILE\.secondmem\knowledge\topic\file.md"
   ```

### "Not found" for Known Content

**Symptoms:** You know content exists but queries don't find it

**Solutions:**

1. **Check file location**

   **Linux/macOS:**
   ```bash
   find ~/.secondmem/knowledge/ -name "*.md" | xargs grep -l "your-keyword"
   ```

   **Windows (PowerShell):**
   ```powershell
   Get-ChildItem -Recurse "$env:USERPROFILE\.secondmem\knowledge" -Filter "*.md" | Select-String "your-keyword" | Select-Object -ExpandProperty Path -Unique
   ```

2. **Validate hierarchies**
   ```bash
   secondmem validate
   ```

3. **Rebalance knowledge base**
   ```bash
   secondmem rebalance
   ```

## 🏗️ Knowledge Base Structure Issues

### Validation Errors

**Symptoms:** `secondmem validate` shows problems

**Common Issues:**

1. **Missing hierarchy.md**
   ```
   Fix: secondmem rebalance
   ```

2. **Broken cross-references**
   ```
   Fix: secondmem rebalance
   ```

3. **Oversized files**
   ```
   Fix: secondmem rebalance  # Will split automatically
   ```

### Hierarchy Problems

**Symptoms:** Tree structure looks wrong

**Solutions:**

1. **Manual rebalance**
   ```bash
   secondmem rebalance --full
   ```

2. **Check for manual edits**
   - If you edited files directly, run rebalance

3. **Reset if corrupted**

   **Linux/macOS:**
   ```bash
   # Backup first!
   cp -r ~/.secondmem ~/.secondmem-backup
   rm -rf ~/.secondmem/knowledge/*
   secondmem init
   ```

   **Windows (PowerShell):**
   ```powershell
   # Backup first!
   Copy-Item -Recurse "$env:USERPROFILE\.secondmem" "$env:USERPROFILE\.secondmem-backup"
   Remove-Item "$env:USERPROFILE\.secondmem\knowledge\*" -Recurse
   secondmem init
   ```

## 📊 Performance Issues

### High Memory Usage

**Symptoms:** secondmem uses too much RAM

**Solutions:**

1. **Check file sizes**
   ```bash
   secondmem stats  # Look for oversized files
   ```

2. **Rebalance regularly**
   ```bash
   secondmem rebalance  # Keeps files under 1116 lines
   ```

3. **Use efficient queries**
   - Ask specific questions
   - Avoid very broad queries

### Slow Operations

**Symptoms:** Commands take unusually long

**Solutions:**

1. **Try a faster model**
   ```bash
   secondmem auth copilot --device --model claude-haiku-4.5
   ```

2. **Limit query scope**
   ```bash
   # Instead of full rebalance
   secondmem rebalance  # Only affected areas
   ```

3. **Check system resources**

   **Linux/macOS:**
   ```bash
   top  # Look for memory/disk issues
   ```

   **Windows:**
   - Open Task Manager (`Ctrl+Shift+Esc`) or run `Get-Process` in PowerShell

## 🔧 Configuration Problems

### Config File Issues

**Symptoms:** Settings not applied

**Solutions:**

1. **Check config syntax**

   **Linux/macOS:**
   ```bash
   cat ~/.secondmem/config.toml
   # Should be valid TOML
   ```

   **Windows (PowerShell):**
   ```powershell
   type "$env:USERPROFILE\.secondmem\config.toml"
   # Should be valid TOML
   ```

2. **Restart operations**
   - Config is read on each command
   - No restart needed

3. **Reset config**

   **Linux/macOS:**
   ```bash
   rm ~/.secondmem/config.toml
   secondmem init  # Recreates config
   ```

   **Windows (PowerShell):**
   ```powershell
   Remove-Item "$env:USERPROFILE\.secondmem\config.toml"
   secondmem init  # Recreates config
   ```

### Custom Path Issues

**Symptoms:** Custom knowledge base path not working

**Solutions:**

1. **Set environment variable**
   ```bash
   export SECONDMEM_PATH="/custom/path"
   secondmem init --path "/custom/path"
   ```

2. **Check permissions**
   ```bash
   ls -la /custom/path
   ```

## 📝 Content Quality Issues

### Poor Answer Quality

**Symptoms:** Answers lack depth or accuracy

**Solutions:**

1. **Improve ingestion quality**
   - Add source attribution
   - Include context and examples
   - Distill key insights, not full articles

2. **Review existing content**
   ```bash
   # Check what you have
   secondmem ask --cite "topic overview"
   ```

3. **Add more diverse sources**
   - Mix of personal notes, articles, books
   - Different perspectives on same topic

### Duplicate Content

**Symptoms:** Same information appears multiple times

**Solution:**
```bash
secondmem rebalance  # Will detect and merge duplicates
```

## 🚨 Emergency Recovery

### Complete Knowledge Base Loss

```bash
# If ~/.secondmem/ is corrupted or deleted
secondmem init  # Recreates structure
# You'll need to reconfigure auth
secondmem auth copilot --device  # Re-authenticate with Copilot
```

### Stuck Operations

```bash
# If a command hangs
Ctrl+C  # Interrupt
# Check logs
tail ~/.secondmem/logs/*.log
# Try again or run validate
secondmem validate
```

### Rebuild from Scratch

```bash
# Backup existing
cp -r ~/.secondmem ~/.secondmem-emergency-backup

# Clean slate
rm -rf ~/.secondmem
secondmem init
secondmem auth copilot --device  # Re-authenticate

# Restore content if needed
cp -r ~/.secondmem-emergency-backup/knowledge/* ~/.secondmem/knowledge/
secondmem rebalance --full
```

## 📞 Getting Help

### Self-Help Steps

1. **Run diagnostics**
   ```bash
   secondmem validate
   secondmem stats
   secondmem auth status
   ```

2. **Check logs**
   ```bash
   tail ~/.secondmem/logs/*.log
   ```

3. **Try basic operations**
   ```bash
   secondmem ask "test"
   ```

### Community Support

- **GitHub Issues**: [Report bugs](https://github.com/your-org/secondmem/issues)
- **Discussions**: [Ask questions](https://github.com/your-org/secondmem/discussions)
- **Documentation**: Check all docs in this directory

### Debug Information

When reporting issues, include:
```bash
# System info
uname -a
go version

# secondmem info
secondmem --version
secondmem auth status
secondmem stats

# Recent logs
tail -20 ~/.secondmem/logs/ingest.log
tail -20 ~/.secondmem/logs/query.log
```

### Common Error Messages

| Error | Cause | Fix |
|-------|-------|-----|
| `Copilot token exchange failed (HTTP 403)` | Device token expired | Re-run `secondmem auth copilot --device` |
| `The requested model is not supported` | Model not in your subscription | Run `secondmem auth copilot --list-models` |
| `failed to parse response: invalid character` | Bug in device code request | Update to latest version (fixed) |
| `404 page not found` | Wrong API endpoint | Update to latest version (fixed) |
| `no such file or directory: hierarchy.md` | Missing root hierarchy | Create `~/.secondmem/knowledge/hierarchy.md` |
| `sql: Scan error on column index 2, name "summary"` | FTS search NULL handling bug | Use `secondmem ask` instead of `graph search` |
| `context deadline exceeded` | Large synthesis query timeout | Break query into smaller parts |

## 🔷 LORE-GRAPH Issues (v0.3)

### FTS Search Fails with NULL Error

**Symptoms:** `secondmem graph search "query"` returns error:
```
sql: Scan error on column index 2, name "summary": converting NULL to string is unsupported
```

**Cause:** Some nodes have NULL summary values in the graph database, which the FTS query cannot handle.

**Workaround:**
```bash
# Instead of graph search, use ask command
secondmem ask "your search query"

# Or rebuild graph to regenerate summaries
secondmem graph rebuild
```

**Status:** Known issue, fix planned for v0.3.1

### Large Synthesis Queries Timeout

**Symptoms:** Complex multi-file synthesis queries fail with:
```
context deadline exceeded (Client.Timeout exceeded while awaiting headers)
```

**Cause:** Queries requiring synthesis across 5+ files may exceed the default API timeout.

**Workarounds:**
1. Break complex queries into smaller parts
2. Ask about specific topics first, then synthesize manually
3. Use `--log-level debug` to see which files are being read

**Example:**
```bash
# Instead of this (may timeout):
secondmem ask "Create a comprehensive framework integrating all startup concepts"

# Do this (works reliably):
secondmem ask "What do I know about Product-Market Fit?"
secondmem ask "How does Lean Startup relate to PMF?"
```

**Status:** Known issue, timeout increase planned for v0.3.1

### Edge Connections Show Zero Weights

**Symptoms:** `secondmem graph connections file.md` shows edges with weight 0.00:
```
Outgoing edges:
  -> file.md (, weight: 0.00)
```

**Cause:** Edge weight calculation or display issue. Does NOT affect query synthesis - relationships work correctly in `ask` commands.

**Impact:** Visual/debugging issue only. Query functionality unaffected.

**Status:** Known issue, cosmetic only

### Graph Out of Sync with Filesystem

**Symptoms:** `secondmem graph validate` reports discrepancies

**Solution:**
```bash
# Rebuild graph from .md files
secondmem graph rebuild

# Verify sync
secondmem graph validate
```

The graph is always rebuildable from `.md` files, which are the source of truth.

---

*Most issues resolve with `secondmem rebalance` or rechecking authentication. The system is designed to be self-healing.*