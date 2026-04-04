package cmd

import (
	"os"

	"secondmem/agent"

	"github.com/spf13/cobra"
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "secondmem",
	Short: "Markdown-native, agent-first knowledge database CLI",
	Long: `secondmem is a CLI tool for maintaining a markdown-native knowledge base.
It ingests content from various sources (text, PDF, ZIP) and organizes it into
a structured hierarchy that agents can navigate and query efficiently.

Core Commands:
  init          Initialize a new knowledge base
  ingest        Add new content to the knowledge base
  ask           Query the knowledge base with natural language
  rebalance     Maintain KB structure (split, merge, validate)
  tree          Visualize the knowledge hierarchy
  stats         Show KB statistics
  validate      Check link integrity

Auth Commands:
  auth openai   Configure OpenAI API key
  auth groq     Configure Groq API key
  auth anthropic Configure Anthropic API key
  auth switch   Switch active LLM provider
  auth status   Show current auth status

Examples:
  secondmem init                              # Initialize knowledge base
  secondmem ingest article.txt                # Add a text file
  secondmem ingest "Notes about AI"           # Add direct string
  secondmem ingest document.pdf               # Extract and ingest PDF
  secondmem ask "what do I know about PMF?"   # Query the KB
  secondmem rebalance --dry-run               # Preview maintenance operations
  secondmem tree --depth 3                    # Visualize hierarchy`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().String("log-level", "info", "Log level: debug, info, warn, error")
	rootCmd.PersistentPreRun = func(cmd *cobra.Command, args []string) {
		logLevel, _ := cmd.Flags().GetString("log-level")
		agent.InitLogger(agent.ParseLogLevel(logLevel))
	}
}
