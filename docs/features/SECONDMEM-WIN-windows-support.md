# SECONDMEM-WIN | Windows Support

**Type:** Epic
**Priority:** P2
**Status:** Done
**Target:** v0.1 — implemented alongside core features

---

## Summary

Add full Windows support to secondmem — binary distribution, path handling,
terminal UX, and auth flows — so Windows users get the same first-class
experience as Linux and macOS users.

---

## Background

secondmem is built in Go, which cross-compiles to Windows trivially with:
```
GOOS=windows GOARCH=amd64 go build -o secondmem.exe .
```

However, a working binary is not the same as a good Windows experience.
Several areas need explicit attention: file paths, config locations, terminal
color output, clipboard access in device flow auth, browser opening, and
distribution. This epic covers all of them.

---

## Stories

---

### SECONDMEM-WIN-001 | Windows Binary Build + CI

**Type:** Task
**Priority:** P0 (within epic)
**Estimate:** 2 hours

#### Description

Add Windows as a build target in the CI pipeline and produce a
`secondmem.exe` binary on every release.

#### Implementation

```yaml
# .github/workflows/release.yml
strategy:
  matrix:
    include:
      - os: ubuntu-latest
        GOOS: linux
        GOARCH: amd64
        binary: secondmem

      - os: ubuntu-latest
        GOOS: darwin
        GOARCH: amd64
        binary: secondmem-mac-intel

      - os: ubuntu-latest
        GOOS: darwin
        GOARCH: arm64
        binary: secondmem-mac-arm

      - os: ubuntu-latest
        GOOS: windows
        GOARCH: amd64
        binary: secondmem.exe
```

#### Release Artifacts

Every GitHub release should include:
```
secondmem-linux-amd64
secondmem-darwin-amd64
secondmem-darwin-arm64
secondmem.exe                  ← new
secondmem-windows-arm64.exe    ← stretch goal
```

#### Acceptance Criteria

- [ ] `GOOS=windows go build` produces a working `.exe` with no errors
- [ ] CI builds Windows binary on every push to main
- [ ] Windows `.exe` included in every GitHub release as a downloadable asset
- [ ] `secondmem.exe --version` works in PowerShell and CMD

---

### SECONDMEM-WIN-002 | Windows Path Handling

**Type:** Task
**Priority:** P0 (within epic)
**Estimate:** 3 hours

#### Description

File paths behave differently on Windows. Every hardcoded or assumed Unix
path in the codebase must be replaced with cross-platform equivalents.

#### Problems to Fix

**Config directory:**
```go
// WRONG — Unix only
configDir := "~/.secondmem/"

// CORRECT — cross-platform
import "os"

configDir := filepath.Join(os.UserHomeDir(), ".secondmem")

// On Windows this resolves to:
// C:\Users\Om\.secondmem\
```

**Path separators:**
```go
// WRONG
path := knowledgeDir + "/" + filename

// CORRECT
import "path/filepath"
path := filepath.Join(knowledgeDir, filename)
```

**Knowledge base location on Windows:**
```
C:\Users\<username>\.secondmem\
  skill.md
  config.toml
  knowledge\
    hierarchy.md
  logs\
    ingest.log
```

**Line endings:**
Windows uses `\r\n`. The 1116-line limit check and all file reads must use
`bufio.Scanner` which handles both `\n` and `\r\n` correctly. Never use
`strings.Split(content, "\n")` directly.

```go
// WRONG — breaks on Windows \r\n files
lines := strings.Split(content, "\n")

// CORRECT
scanner := bufio.NewScanner(strings.NewReader(content))
var lines []string
for scanner.Scan() {
    lines = append(lines, scanner.Text())
}
```

#### Acceptance Criteria

- [ ] `secondmem init` creates `C:\Users\<user>\.secondmem\` correctly on Windows
- [ ] All file path joins use `filepath.Join()` — no hardcoded `/` separators
- [ ] `os.UserHomeDir()` used everywhere instead of `~/`
- [ ] Line count logic handles `\r\n` correctly — 1116-line limit works on Windows files
- [ ] `secondmem tree` displays paths with `\` on Windows
- [ ] All existing tests pass on `GOOS=windows`

---

### SECONDMEM-WIN-003 | Windows Terminal Color + Output

**Type:** Task
**Priority:** P1 (within epic)
**Estimate:** 2 hours

#### Description

Windows terminals (CMD, PowerShell, Windows Terminal) have varying support
for ANSI color codes. Old CMD does not support them at all. Windows Terminal
and modern PowerShell do. The CLI must detect and handle this gracefully.

#### Problem

secondmem uses ANSI escape codes for coSECONDMEMd output:
```
✓ Saved to ~/.secondmem/config.toml   ← green checkmark
⚠ Token validation warning            ← yellow warning
✗ Ingest failed                       ← red error
```

On old CMD this renders as garbage: `←[32m✓←[0m Saved to...`

#### Solution

Use a cross-platform color library that auto-detects Windows terminal support:

```go
// Use github.com/fatih/color or github.com/mgutz/ansi
// These libraries auto-disable color on Windows CMD
// and enable it on Windows Terminal / PowerShell

import "github.com/fatih/color"

green := color.New(color.FgGreen)
green.Println("✓ Saved to ~/.secondmem/config.toml")
// → renders correctly on all terminals
// → falls back to plain text on CMD
```

Alternatively use `golang.org/x/sys/windows` to enable VT100 processing:
```go
// Enable ANSI on Windows Terminal / PowerShell
kernel32 := syscall.NewLazyDLL("kernel32.dll")
setConsoleMode := kernel32.NewProc("SetConsoleMode")
```

#### Acceptance Criteria

- [ ] CoSECONDMEMd output renders correctly in Windows Terminal
- [ ] CoSECONDMEMd output renders correctly in PowerShell
- [ ] Falls back to plain text (no garbage escape codes) in CMD
- [ ] Unicode symbols (✓ ✗ ⚠) render correctly or fall back to ASCII (OK, FAIL, WARN)
- [ ] Progress indicators work without flickering

---

### SECONDMEM-WIN-004 | Windows Auth — Browser Open + Clipboard

**Type:** Task
**Priority:** P1 (within epic)
**Estimate:** 2 hours

#### Description

The GitHub Copilot device flow auth (`secondmem auth copilot --device`) needs
to open a browser and copy a code to clipboard. Both of these are OS-specific.

#### Current Code (Linux/macOS only)

```go
// Open browser
exec.Command("xdg-open", url).Start()  // Linux
exec.Command("open", url).Start()       // macOS

// Copy to clipboard
exec.Command("xclip", "-selection", "clipboard").Start()  // Linux
exec.Command("pbcopy").Start()                             // macOS
```

#### Fixed Cross-Platform Code

```go
import "runtime"

func openBrowser(url string) error {
    switch runtime.GOOS {
    case "linux":
        return exec.Command("xdg-open", url).Start()
    case "darwin":
        return exec.Command("open", url).Start()
    case "windows":
        return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
    default:
        return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
    }
}

func copyToClipboard(text string) error {
    switch runtime.GOOS {
    case "linux":
        cmd := exec.Command("xclip", "-selection", "clipboard")
        cmd.Stdin = strings.NewReader(text)
        return cmd.Run()
    case "darwin":
        cmd := exec.Command("pbcopy")
        cmd.Stdin = strings.NewReader(text)
        return cmd.Run()
    case "windows":
        cmd := exec.Command("clip")
        cmd.Stdin = strings.NewReader(text)
        return cmd.Run()
    default:
        return fmt.Errorf("unsupported OS: %s", runtime.GOOS)
    }
}
```

Or use `github.com/atotto/clipboard` which handles all three platforms
automatically.

#### Acceptance Criteria

- [ ] `secondmem auth copilot --device` opens browser on Windows via `rundll32`
- [ ] Device flow code is copied to clipboard via `clip` command on Windows
- [ ] If browser open fails: URL printed to terminal with clear instruction
- [ ] If clipboard copy fails: code printed to terminal with clear instruction
- [ ] Both fallbacks work gracefully — auth flow never fully breaks on Windows

---

### SECONDMEM-WIN-005 | Windows Installation + Distribution

**Type:** Task
**Priority:** P1 (within epic)
**Estimate:** 3 hours

#### Description

Linux/macOS users can install with a simple curl script. Windows users need
a different installation experience. This story covers two Windows-friendly
distribution paths: a PowerShell install script and a Scoop package.

#### Option A — PowerShell Install Script

```powershell
# install.ps1 — hosted at raw.githubusercontent.com
# Usage: iwr https://raw.githubusercontent.com/om-ashish-soni/2nd-mem/main/install.ps1 | iex

$version = "latest"
$repo = "om-ashish-soni/2nd-mem"
$installDir = "$env:USERPROFILE\.secondmem\bin"

# Create install dir
New-Item -ItemType Directory -Force -Path $installDir | Out-Null

# Download latest release
$releaseUrl = "https://github.com/$repo/releases/latest/download/secondmem.exe"
$destination = "$installDir\secondmem.exe"

Write-Host "Downloading secondmem..."
Invoke-WebRequest -Uri $releaseUrl -OutFile $destination

# Add to PATH if not already there
$currentPath = [Environment]::GetEnvironmentVariable("PATH", "User")
if ($currentPath -notlike "*$installDir*") {
    [Environment]::SetEnvironmentVariable(
        "PATH",
        "$currentPath;$installDir",
        "User"
    )
    Write-Host "Added $installDir to PATH"
}

Write-Host "✓ secondmem installed! Restart your terminal and run: secondmem init"
```

#### Option B — Scoop Package (Recommended)

Scoop is the most developer-friendly Windows package manager. Adding secondmem
to a Scoop bucket means one-line install:

```powershell
scoop bucket add secondmem https://github.com/om-ashish-soni/scoop-secondmem
scoop install secondmem
```

Scoop manifest (`secondmem.json`):
```json
{
    "version": "0.1.0",
    "description": "Markdown-native agent memory CLI",
    "homepage": "https://github.com/om-ashish-soni/2nd-mem",
    "license": "MIT",
    "architecture": {
        "64bit": {
            "url": "https://github.com/om-ashish-soni/2nd-mem/releases/download/v0.1.0/secondmem.exe",
            "hash": "sha256:<hash>"
        }
    },
    "bin": "secondmem.exe",
    "checkver": "github",
    "autoupdate": {
        "architecture": {
            "64bit": {
                "url": "https://github.com/om-ashish-soni/2nd-mem/releases/download/v$version/secondmem.exe"
            }
        }
    }
}
```

#### Acceptance Criteria

- [ ] `install.ps1` downloads correct binary and adds to PATH
- [ ] `install.ps1` works on PowerShell 5.1 (Windows 10 default) and PowerShell 7+
- [ ] Scoop manifest created and tested
- [ ] README updated with Windows installation section
- [ ] Both methods verified end-to-end: install → `secondmem init` → `secondmem ingest`

---

### SECONDMEM-WIN-006 | Windows README + Docs

**Type:** Task
**Priority:** P2 (within epic)
**Estimate:** 1 hour

#### Description

Update README and docs with Windows-specific instructions.

#### README Changes Needed

Add Windows install section:
```markdown
### Windows

**Option 1 — PowerShell (recommended)**
\`\`\`powershell
iwr https://raw.githubusercontent.com/om-ashish-soni/2nd-mem/main/install.ps1 | iex
\`\`\`

**Option 2 — Scoop**
\`\`\`powershell
scoop bucket add secondmem https://github.com/om-ashish-soni/scoop-secondmem
scoop install secondmem
\`\`\`

**Option 3 — Manual**
Download secondmem.exe from GitHub Releases and add to your PATH.
```

Add Windows notes section:
```markdown
### Windows Notes
- Knowledge base stored at: `C:\Users\<you>\.secondmem\`
- Best terminal: Windows Terminal or PowerShell 7+
- CMD is supported but no color output
- WSL2 users: use the Linux binary instead
```

#### Acceptance Criteria

- [ ] README has Windows install instructions (all 3 options)
- [ ] README notes Windows Terminal recommendation
- [ ] WSL2 users directed to Linux binary
- [ ] Config path documented for Windows

---

## Story Summary

| Story | Description | Effort | Priority |
|---|---|---|---|
| SECONDMEM-WIN-001 | Windows binary + CI build | 2h | P0 |
| SECONDMEM-WIN-002 | Cross-platform path handling | 3h | P0 |
| SECONDMEM-WIN-003 | Terminal color + Unicode output | 2h | P1 |
| SECONDMEM-WIN-004 | Browser open + clipboard for auth | 2h | P1 |
| SECONDMEM-WIN-005 | PowerShell installer + Scoop package | 3h | P1 |
| SECONDMEM-WIN-006 | Windows README + docs | 1h | P2 |

**Total estimate:** ~13 hours

---

## Implementation Order

```
1. SECONDMEM-WIN-002  →  fix paths first (everything depends on this)
2. SECONDMEM-WIN-001  →  get the binary building in CI
3. SECONDMEM-WIN-003  →  fix terminal output
4. SECONDMEM-WIN-004  →  fix auth browser/clipboard
5. SECONDMEM-WIN-005  →  distribution (installer + Scoop)
6. SECONDMEM-WIN-006  →  docs last
```

---

## Testing Requirements

All stories must be tested on:
- Windows 11 + Windows Terminal (primary target)
- Windows 10 + PowerShell 7
- Windows 10 + CMD (basic fallback)
- WSL2 on Windows (should use Linux binary — document this)

Minimum test cases per story:
```
secondmem init                           → creates correct Windows path
secondmem auth openrouter                → works in PowerShell
secondmem auth copilot --device          → browser opens, clipboard works
secondmem ingest sample.txt             → ingests correctly
secondmem ask "what do I know about X"  → query works
secondmem tree                           → hierarchy displays correctly
```

---

## Notes

- WSL2 users on Windows should use the Linux binary — document this clearly
  as the recommended path for developers already using WSL2
- Windows ARM (Surface Pro X, Copilot+ PCs) is a stretch goal —
  `GOOS=windows GOARCH=arm64` compiles trivially but needs testing
- No Windows-specific features needed — full feature parity with Linux/macOS
  is the only goal of this epic
