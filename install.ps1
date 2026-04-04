# secondmem Windows Installer
# Usage: iwr https://raw.githubusercontent.com/om-ashish-soni/2nd-mem/main/install.ps1 | iex

param(
    [string]$Version = "latest",
    [string]$InstallDir = "$env:USERPROFILE\.secondmem\bin"
)

$ErrorActionPreference = "Stop"

$repo = "om-ashish-soni/2nd-mem"

Write-Host "=== secondmem Windows Installer ===" -ForegroundColor Cyan

# Create install directory
if (-not (Test-Path $InstallDir)) {
    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    Write-Host "Created directory: $InstallDir"
}

# Resolve version
if ($Version -eq "latest") {
    $releaseUrl = "https://github.com/$repo/releases/latest/download/secondmem.exe"
    Write-Host "Downloading latest release..."
} else {
    $releaseUrl = "https://github.com/$repo/releases/download/v$Version/secondmem.exe"
    Write-Host "Downloading version $Version..."
}

$destination = "$InstallDir\secondmem.exe"

try {
    Invoke-WebRequest -Uri $releaseUrl -OutFile $destination -UseBasicParsing
    Write-Host "Downloaded secondmem.exe to $destination" -ForegroundColor Green
} catch {
    Write-Host "Error: Failed to download secondmem.exe" -ForegroundColor Red
    Write-Host "Details: $_"
    Write-Host "Check that the release exists at https://github.com/$repo/releases"
    exit 1
}

# Add to PATH if not already there
$currentPath = [Environment]::GetEnvironmentVariable("PATH", "User")
if ($currentPath -notlike "*$InstallDir*") {
    [Environment]::SetEnvironmentVariable(
        "PATH",
        "$currentPath;$InstallDir",
        "User"
    )
    Write-Host "Added $InstallDir to PATH" -ForegroundColor Green
    Write-Host "Note: Restart your terminal for PATH changes to take effect"
} else {
    Write-Host "$InstallDir is already in PATH"
}

Write-Host ""
Write-Host "Installed successfully!" -ForegroundColor Green
Write-Host "Restart your terminal and run: secondmem init"
