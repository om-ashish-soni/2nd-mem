# Quick Start with GitHub Copilot

This guide gets you from zero to querying your knowledge base in under 5 minutes using GitHub Copilot — the only supported LLM provider.

## Prerequisites

- Go 1.21+ installed
- A GitHub account with an active **Copilot subscription** (included with GitHub Pro, Enterprise, or as a standalone add-on)

## Step 1: Build the CLI

```bash
git clone https://github.com/your-org/secondmem.git
cd secondmem
go build -o secondmem .
```

## Step 2: Initialize Your Knowledge Base

```bash
./secondmem init
```

This creates `~/.secondmem/` with the agent constitution, config, and knowledge directory.

> **Windows:** Paths resolve to `C:\Users\<username>\.secondmem\`.

## Step 3: Authenticate with GitHub Copilot

```bash
./secondmem auth copilot --device
```

**What happens:**

1. You'll see a disclaimer — type `y` and press Enter
2. A device code and URL are displayed:
   ```
   Open this URL in your browser: https://github.com/login/device
   Enter code: XXXX-XXXX
   ```
3. Open the URL in your browser, enter the code, and click **Authorize**
4. The CLI automatically saves the token

**Expected output:**
```
✓ Authenticated
✓ Copilot subscription verified: <your-plan>
✓ Saved to ~/.secondmem/config.toml
Provider: copilot (device-flow mode) | model: claude-haiku-4.5
```

### Verify Authentication

```bash
./secondmem auth status
```

You should see:
```
Active provider: copilot
GitHub Copilot: ghu_****masked**** (mode: device, model: claude-haiku-4.5)
```

### Choose a Different Model (Optional)

Your Copilot subscription may offer multiple models. List them:

```bash
./secondmem auth copilot --list-models
```

Then re-authenticate with a specific model:

```bash
./secondmem auth copilot --device --model claude-sonnet-4.6
```

**Available models** (varies by subscription):

| Model | Speed | Best For |
|-------|-------|----------|
| `claude-haiku-4.5` | Fastest | Everyday ingest/ask (default) |
| `claude-sonnet-4.6` | Medium | Complex reasoning |
| `gpt-5-mini` | Fast | General purpose |
| `gpt-5.4` | Medium | High-quality responses |
| `gemini-3.1-pro-preview` | Medium | Google's latest |

## Step 4: Ingest Your First Knowledge

```bash
echo "Product-market fit is when users love your product and tell others about it. Key signal: organic growth without heavy marketing spend." > /tmp/notes.txt
./secondmem ingest /tmp/notes.txt
```

## Step 5: Ask Questions

```bash
./secondmem ask "What do I know about product-market fit?"
```

## Token Expiration

Device tokens expire periodically. When you see a `403` or "token exchange failed" error, simply re-run:

```bash
./secondmem auth copilot --device
```

## Troubleshooting

| Error | Fix |
|-------|-----|
| `Copilot token exchange failed (HTTP 403)` | Re-run `secondmem auth copilot --device` |
| `The requested model is not supported` | Run `secondmem auth copilot --list-models` and pick an available model |
| `no such file or directory: hierarchy.md` | Create `~/.secondmem/knowledge/hierarchy.md` (on Windows: `C:\Users\<you>\.secondmem\knowledge\hierarchy.md`) with a `# Knowledge Base Hierarchy` header |
