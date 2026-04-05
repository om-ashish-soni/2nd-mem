/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
	"secondmem/agent"
	"secondmem/config"
	"secondmem/parsers"

	"github.com/spf13/cobra"
)

// ingestCmd represents the ingest command
var ingestCmd = &cobra.Command{
	Use:   "ingest [file|string]",
	Short: "Ingest content into the knowledge base",
	Long: `Ingest new content into the secondmem knowledge base.

The content can be provided as a file path or direct string.
The agent will classify, organize, and cross-reference the content.

Examples:
  secondmem ingest article.txt                    # Ingest a text file
  secondmem ingest "Some notes about AI"          # Ingest direct string
  secondmem ingest document.pdf                   # Ingest a PDF
  secondmem ingest notes.zip                      # Ingest all .txt files from ZIP
  secondmem ingest --watch ./inbox/               # Watch folder for new files
  secondmem ingest article.txt --force            # Force ingest (skip dedup)
  secondmem ingest article.txt --git-commit       # Auto-commit to git`,
	Run: func(cmd *cobra.Command, args []string) {
		watchDir, _ := cmd.Flags().GetString("watch")
		force, _ := cmd.Flags().GetBool("force")
		gitCommit, _ := cmd.Flags().GetBool("git-commit")

		if watchDir != "" {
			runWatchMode(watchDir)
			return
		}

		if len(args) == 0 {
			fmt.Println("Error: must provide content file or string")
			os.Exit(1)
		}

		input := args[0]
		var content, sourceType string
		var err error

		if _, statErr := os.Stat(input); statErr == nil {
			ext := strings.ToLower(filepath.Ext(input))
			switch ext {
			case ".txt":
				data, err := os.ReadFile(input)
				if err != nil {
					fmt.Printf("Error reading file: %v\n", err)
					os.Exit(1)
				}
				content = string(data)
				sourceType = "file"
			case ".pdf":
				pdfStrategy, _ := cmd.Flags().GetString("pdf-strategy")
				skipConfirm, _ := cmd.Flags().GetBool("yes")
				pdfOpts := agent.IngestOptions{
					Force:       force,
					GitCommit:   gitCommit,
					PDFStrategy: pdfStrategy,
					SkipConfirm: skipConfirm,
				}
				if err := agent.IngestPDF(input, pdfStrategy, pdfOpts); err != nil {
					fmt.Printf("PDF ingest failed: %v\n", err)
					os.Exit(1)
				}
				fmt.Println("Ingest completed successfully")
				return
			case ".zip":
				err = parsers.IngestZIP(input, func(text, src string) error {
					return agent.IngestWithOptions(text, src, agent.IngestOptions{Force: force, GitCommit: gitCommit})
				})
				if err != nil {
					fmt.Printf("Error ingesting ZIP: %v\n", err)
					os.Exit(1)
				}
				fmt.Println("ZIP ingested successfully")
				return
			default:
				fmt.Printf("Unsupported file type: %s\n", ext)
				os.Exit(1)
			}
		} else {
			content = input
			sourceType = "direct"
		}

		opts := agent.IngestOptions{
			Force:     force,
			GitCommit: gitCommit,
		}

		if err := agent.IngestWithOptions(content, sourceType, opts); err != nil {
			fmt.Printf("Ingest failed: %v\n", err)
			os.Exit(1)
		}

		if gitCommit {
			cfg, _ := config.LoadConfig(config.GetConfigPath())
			kbPath := strings.Replace(cfg.Knowledge.Path, "~", os.Getenv("HOME"), 1)
			if agent.IsGitRepo(kbPath) {
				if err := agent.GitCommit(kbPath, fmt.Sprintf("ingest: Added knowledge about %s", sourceType)); err != nil {
					fmt.Printf("Git commit failed: %v\n", err)
				} else {
					fmt.Println("Git commit successful")
				}
			}
		}

		fmt.Println("Ingest completed successfully")
	},
}

func runWatchMode(watchDir string) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		fmt.Printf("Error creating watcher: %v\n", err)
		os.Exit(1)
	}
	defer watcher.Close()

	err = watcher.Add(watchDir)
	if err != nil {
		fmt.Printf("Error watching directory %s: %v\n", watchDir, err)
		os.Exit(1)
	}

	// Also watch subdirectories
	filepath.Walk(watchDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}
		if info.IsDir() {
			watcher.Add(path)
		}
		return nil
	})

	fmt.Printf("Watching %s for new files... (Press Ctrl+C to stop)\n", watchDir)

	// Track recently processed files to avoid duplicates
	processed := make(map[string]time.Time)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-sigChan:
			fmt.Println("\nShutting down watch mode...")
			return
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			if event.Has(fsnotify.Create) || event.Has(fsnotify.Write) {
				ext := strings.ToLower(filepath.Ext(event.Name))
				if ext == ".txt" || ext == ".pdf" || ext == ".zip" {
					// Debounce: skip if processed within last 2 seconds
					if lastTime, exists := processed[event.Name]; exists {
						if time.Since(lastTime) < 2*time.Second {
							continue
						}
					}
					processed[event.Name] = time.Now()

					fmt.Printf("New file detected: %s\n", event.Name)
					if err := ingestWatchedFile(event.Name); err != nil {
						fmt.Printf("Ingest failed for %s: %v (will retry on next event)\n", event.Name, err)
						delete(processed, event.Name)
					} else {
						fmt.Printf("Successfully ingested: %s\n", event.Name)
					}
				}
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			fmt.Printf("Watcher error: %v\n", err)
		}
	}
}

func ingestWatchedFile(filePath string) error {
	ext := strings.ToLower(filepath.Ext(filePath))

	// Retry with exponential backoff
	maxRetries := 3
	for attempt := 0; attempt < maxRetries; attempt++ {
		var content string
		var sourceType string
		var err error

		switch ext {
		case ".txt":
			var data []byte
			data, err = os.ReadFile(filePath)
			if err != nil {
				if attempt < maxRetries-1 {
					time.Sleep(time.Duration(attempt+1) * time.Second)
					continue
				}
				return fmt.Errorf("failed to read file after %d attempts: %w", maxRetries, err)
			}
			content = string(data)
			sourceType = "watch:txt"
		case ".pdf":
			content, err = parsers.ParsePDF(filePath)
			if err != nil {
				if attempt < maxRetries-1 {
					time.Sleep(time.Duration(attempt+1) * time.Second)
					continue
				}
				return fmt.Errorf("failed to parse PDF after %d attempts: %w", maxRetries, err)
			}
			sourceType = "watch:pdf"
		case ".zip":
			err = parsers.IngestZIP(filePath, func(text, src string) error {
				return agent.Ingest(text, "watch:"+src)
			})
			if err != nil {
				if attempt < maxRetries-1 {
					time.Sleep(time.Duration(attempt+1) * time.Second)
					continue
				}
				return fmt.Errorf("failed to ingest ZIP after %d attempts: %w", maxRetries, err)
			}
			return nil
		}

		if content != "" {
			if err := agent.Ingest(content, sourceType); err != nil {
				if attempt < maxRetries-1 {
					time.Sleep(time.Duration(attempt+1) * time.Second)
					continue
				}
				return fmt.Errorf("failed to ingest after %d attempts: %w", maxRetries, err)
			}
		}
		return nil
	}

	return fmt.Errorf("all retries exhausted")
}

func init() {
	rootCmd.AddCommand(ingestCmd)

	ingestCmd.Flags().String("watch", "", "Watch folder for new files and ingest them")
	ingestCmd.Flags().Bool("force", false, "Force ingest, skip dedup and conflict checks")
	ingestCmd.Flags().Bool("git-commit", false, "Auto-commit changes to git after ingest")
	ingestCmd.Flags().String("pdf-strategy", "auto", "PDF routing: auto | flat | structured")
	ingestCmd.Flags().Bool("yes", false, "Skip PDF cost-estimate confirmation prompt")
}
