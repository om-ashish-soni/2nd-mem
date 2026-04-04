//go:build !windows

package cmd

import (
	"os"
	"os/signal"
	"syscall"
)

func setupSignalHandler() chan os.Signal {
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	return sigChan
}
