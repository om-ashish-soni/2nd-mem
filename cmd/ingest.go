/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/fsnotify/fsnotify"
	"secondmem/agent"
	"secondmem/parsers"

	"github.com/spf13/cobra"
)

// ingestCmd represents the ingest command
var ingestCmd = &cobra.Command{
	Use:   "ingest [file|string]",
	Short: "Ingest content into the knowledge base",
	Long: `Ingest new content into the secondmem knowledge base.

The content can be provided as a file path or direct string.

Examples:
  secondmem ingest article.txt
  secondmem ingest "Some notes about AI"`,
	Run: func(cmd *cobra.Command, args []string) {
		watchDir, _ := cmd.Flags().GetString("watch")
		if watchDir != "" {
			// Start watching
			watcher, err := fsnotify.NewWatcher()
			if err != nil {
				fmt.Printf("Error creating watcher: %v\n", err)
				os.Exit(1)
			}
			defer watcher.Close()

			err = watcher.Add(watchDir)
			if err != nil {
				fmt.Printf("Error watching directory: %v\n", err)
				os.Exit(1)
			}

			fmt.Printf("Watching %s for new files...\n", watchDir)

			for {
				select {
				case event, ok := <-watcher.Events:
					if !ok {
						return
					}
					if event.Has(fsnotify.Create) || event.Has(fsnotify.Write) {
						ext := strings.ToLower(filepath.Ext(event.Name))
						if ext == ".txt" || ext == ".pdf" || ext == ".zip" {
							fmt.Printf("New file: %s\n", event.Name)
							// Ingest it
							content := ""
							sourceType := ""
							switch ext {
							case ".txt":
								data, err := os.ReadFile(event.Name)
								if err != nil {
									fmt.Printf("Error reading file: %v\n", err)
									continue
								}
								content = string(data)
								sourceType = "watch:txt"
							case ".pdf":
								content, err = parsers.ParsePDF(event.Name)
								if err != nil {
									fmt.Printf("Error parsing PDF: %v\n", err)
									continue
								}
								sourceType = "watch:pdf"
							case ".zip":
								// For ZIP, ingest all
								err = parsers.IngestZIP(event.Name, func(text, src string) error {
									return agent.Ingest(text, "watch:"+src)
								})
								if err != nil {
									fmt.Printf("Error ingesting ZIP: %v\n", err)
								} else {
									fmt.Println("ZIP ingested from watch")
								}
								continue
							}
							if content != "" {
								if err := agent.Ingest(content, sourceType); err != nil {
									fmt.Printf("Ingest failed: %v\n", err)
								} else {
									fmt.Println("Ingested successfully")
								}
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

		// Original logic
		if len(args) == 0 {
			fmt.Println("Error: must provide content file or string")
			os.Exit(1)
		}

		input := args[0]
		var content, sourceType string
		var err error

		// Check if input is a file
		if _, statErr := os.Stat(input); statErr == nil {
			// It's a file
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
				content, err = parsers.ParsePDF(input)
				if err != nil {
					fmt.Printf("Error parsing PDF: %v\n", err)
					os.Exit(1)
				}
				sourceType = "pdf"
			case ".zip":
				err = parsers.IngestZIP(input, func(text, src string) error {
					return agent.Ingest(text, src)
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
			// Treat as direct string
			content = input
			sourceType = "direct"
		}

		if err := agent.Ingest(content, sourceType); err != nil {
			fmt.Printf("Ingest failed: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Ingest completed successfully")
	},
}

func init() {
	rootCmd.AddCommand(ingestCmd)

	ingestCmd.Flags().String("watch", "", "Watch folder for new files and ingest them")
}
