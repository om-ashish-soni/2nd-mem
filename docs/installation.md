# Installation Guide

This guide will help you install secondmem on your system. secondmem is a Go-based CLI tool that runs on Linux, macOS, and Windows.

## 📋 Prerequisites

### System Requirements
- **Operating System**: Linux (Ubuntu 18.04+, CentOS 7+, etc.), macOS (10.15+), or Windows 10/11
- **Architecture**: x86_64 or ARM64
- **Memory**: 512MB RAM minimum, 1GB recommended
- **Storage**: 100MB free space for installation + knowledge base storage

### Required Software
- **Go 1.21+** (for building from source)
- **Git** (for cloning the repository)

### Optional Dependencies
- **curl** or **wget** (for downloading releases)
- **unzip** (for extracting archives)

## 🚀 Installation Methods

### Method 1: Install from Source (Recommended for Contributors)

1. **Clone the repository**
   ```bash
   git clone https://github.com/your-org/secondmem.git
   cd secondmem
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Build the binary**
   ```bash
   go build -o secondmem .
   ```

4. **Install globally (optional)**
   ```bash
   sudo mv secondmem /usr/local/bin/
   ```

5. **Verify installation**
   ```bash
   secondmem --help
   ```

### Method 2: Download Pre-built Binary

Download the appropriate binary for your platform from [GitHub Releases](https://github.com/your-org/secondmem/releases)

**Linux/macOS:**
```bash
tar -xzf secondmem-linux-x64.tar.gz
sudo mv secondmem /usr/local/bin/
```

**Windows:**
```powershell
# Download secondmem.exe from GitHub Releases
# Move to a directory in your PATH, e.g.:
New-Item -ItemType Directory -Force -Path "$env:USERPROFILE\.secondmem\bin"
Move-Item secondmem.exe "$env:USERPROFILE\.secondmem\bin\"
# Add to PATH if not already present
$currentPath = [Environment]::GetEnvironmentVariable("PATH", "User")
if ($currentPath -notlike "*$env:USERPROFILE\.secondmem\bin*") {
    [Environment]::SetEnvironmentVariable("PATH", "$currentPath;$env:USERPROFILE\.secondmem\bin", "User")
}
```

Verify installation:
```bash
secondmem --version
```

### Method 3: Install via Package Manager

**macOS/Linux:**
- **Homebrew**: `brew install secondmem` (planned)
- **Snap**: `snap install secondmem` (planned)

**Windows:**
- **Scoop**:
  ```powershell
  scoop bucket add secondmem https://github.com/om-ashish-soni/scoop-secondmem
  scoop install secondmem
  ```
- **PowerShell install script**:
  ```powershell
  iwr https://raw.githubusercontent.com/om-ashish-soni/2nd-mem/main/install.ps1 | iex
  ```

## 🔧 Post-Installation Setup

### 1. Initialize Your Knowledge Base

```bash
secondmem init
```

This creates:
- `~/.secondmem/` directory (on Windows: `C:\Users\<username>\.secondmem\`)
- Agent constitution (`skill.md`)
- Configuration file (`config.toml`)
- Knowledge base root (`knowledge/`)

### 2. Configure Authentication

secondmem uses **GitHub Copilot** as the recommended LLM provider. You need an active GitHub Copilot subscription (included with GitHub Pro, Enterprise, or as a standalone add-on).

```bash
# Authenticate with GitHub Copilot (recommended — only supported method)
secondmem auth copilot --device
```

**What happens:**
1. You'll see a disclaimer about using GitHub's internal Copilot API
2. Type `y` to continue
3. A device code and URL will be displayed:
   ```
   Open this URL in your browser: https://github.com/login/device
   Enter code: XXXX-XXXX
   ```
4. Open the URL in your browser, enter the code, and authorize
5. The CLI will poll and save the token automatically

**Expected output:**
```
✓ Authenticated
✓ Copilot subscription verified: <your-plan>
✓ Saved to ~/.secondmem/config.toml
Provider: copilot (device-flow mode) | model: claude-haiku-4.5
```

### 3. Verify Configuration

```bash
secondmem auth status
```

You should see:
```
Active provider: copilot
GitHub Copilot: ghu_****masked**** (mode: device, model: claude-haiku-4.5)
```

## 🐧 Platform-Specific Instructions

### Linux (Ubuntu/Debian)

```bash
# Install Go if not present
sudo apt update
sudo apt install golang-go git

# Build and install
git clone https://github.com/your-org/secondmem.git
cd secondmem
go build -o secondmem .
sudo mv secondmem /usr/local/bin/
```

### Linux (CentOS/RHEL/Fedora)

```bash
# Install Go
sudo yum install golang git  # CentOS/RHEL
# or
sudo dnf install golang git  # Fedora

# Build and install
git clone https://github.com/your-org/secondmem.git
cd secondmem
go build -o secondmem .
sudo mv secondmem /usr/local/bin/
```

### macOS

```bash
# Install Go using Homebrew (recommended)
brew install go

# Or download from golang.org

# Build and install
git clone https://github.com/your-org/secondmem.git
cd secondmem
go build -o secondmem .
sudo mv secondmem /usr/local/bin/
```

### macOS (Apple Silicon/M1/M2)

The Go binary is universal and works on both Intel and Apple Silicon Macs.

### Windows

**Option 1 — Build from source**
```powershell
# Install Go from https://golang.org/dl/ or via winget:
winget install GoLang.Go

# Clone and build
git clone https://github.com/your-org/secondmem.git
cd secondmem
go build -o secondmem.exe .
# Add to PATH (optional)
$installDir = "$env:USERPROFILE\.secondmem\bin"
New-Item -ItemType Directory -Force -Path $installDir | Out-Null
Move-Item secondmem.exe $installDir\
$currentPath = [Environment]::GetEnvironmentVariable("PATH", "User")
if ($currentPath -notlike "*$installDir*") {
    [Environment]::SetEnvironmentVariable("PATH", "$currentPath;$installDir", "User")
}
```

**Option 2 — PowerShell install script**
```powershell
iwr https://raw.githubusercontent.com/om-ashish-soni/2nd-mem/main/install.ps1 | iex
```

**Option 3 — Scoop**
```powershell
scoop bucket add secondmem https://github.com/om-ashish-soni/scoop-secondmem
scoop install secondmem
```

> **Windows Notes:**
> - Best terminal: **Windows Terminal** or **PowerShell 7+**
> - CMD is supported but falls back to ASCII symbols (`[OK]`, `[WARN]`, `[FAIL]`)
> - Knowledge base stored at: `C:\Users\<you>\.secondmem\`
> - WSL2 users: use the Linux binary instead

## 🔍 Troubleshooting Installation

### Go Version Issues
```bash
go version
# Should show 1.21 or higher
```
If you have an older version, update Go:
```bash
# Using Homebrew (macOS)
brew upgrade go

# Or download latest from https://golang.org/dl/
```

### Permission Errors
If you get permission errors during installation:
```bash
# Option 1: Install to user directory
mv secondmem ~/bin/
export PATH="$HOME/bin:$PATH"

# Option 2: Use sudo (not recommended for security)
sudo mv secondmem /usr/local/bin/
```

### Build Failures
```bash
# Clean and rebuild
go clean
go mod tidy
go build -o secondmem .
```

### PATH Issues
If `secondmem` command is not found:
```bash
# Check where it's installed
which secondmem

# Add to PATH if needed
echo 'export PATH="/usr/local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc
```

## ✅ Verification

After installation, verify everything works:

```bash
# Check CLI is accessible
secondmem --help

# Initialize knowledge base
secondmem init

# Check auth status
secondmem auth status

# Test basic functionality
echo "Test content" > test.txt
secondmem ingest test.txt
secondmem ask "what test content do I have?"
```

## 🆘 Getting Help

If you encounter issues:
- Check this troubleshooting section
- Review the [troubleshooting guide](troubleshooting.md)
- Open an issue on [GitHub](https://github.com/your-org/secondmem/issues)

## 🎯 Next Steps

Once installed:
1. Complete the [Getting Started](getting-started.md) tutorial
2. Explore the [Usage Guide](usage-guide.md) for advanced features
3. Check out [examples](../examples/) for sample usage

---

*Installation verified on: Ubuntu 20.04, macOS 12.0, CentOS 8, Windows 10/11*