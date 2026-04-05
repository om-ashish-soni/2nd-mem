package cmd

import (
	"fmt"
	"os"
	"runtime"
)

// Symbols returns the appropriate checkmark/warning symbols for the current platform.
// On Windows CMD (non-Windows Terminal), falls back to ASCII-safe symbols.
func Symbols() (check, warn, fail string) {
	if runtime.GOOS == "windows" && !isModernTerminal() {
		return "[OK]", "[WARN]", "[FAIL]"
	}
	return "✓", "⚠", "✗"
}

// isModernTerminal detects if we're running in a terminal that supports Unicode.
// On Windows, Windows Terminal and PowerShell 7+ support Unicode; old CMD does not.
func isModernTerminal() bool {
	if runtime.GOOS != "windows" {
		return true
	}
	// WT_SESSION is set by Windows Terminal
	if os.Getenv("WT_SESSION") != "" {
		return true
	}
	// PowerShell 7+ sets PSModulePath with "PowerShell" in it and has pwsh.exe
	if os.Getenv("PSModulePath") != "" {
		return true
	}
	// ConEmu/ANSICON also support Unicode
	if os.Getenv("ConEmuPID") != "" || os.Getenv("ANSICON") != "" {
		return true
	}
	return false
}

// Success prints a success message with the appropriate symbol for the platform.
func Success(format string, a ...interface{}) {
	sym, _, _ := Symbols()
	fmt.Printf("%s %s\n", sym, fmt.Sprintf(format, a...))
}

// Warn prints a warning message with the appropriate symbol for the platform.
func Warn(format string, a ...interface{}) {
	_, sym, _ := Symbols()
	fmt.Printf("%s %s\n", sym, fmt.Sprintf(format, a...))
}

// Fail prints a failure message with the appropriate symbol for the platform.
func Fail(format string, a ...interface{}) {
	_, _, sym := Symbols()
	fmt.Printf("%s %s\n", sym, fmt.Sprintf(format, a...))
}
