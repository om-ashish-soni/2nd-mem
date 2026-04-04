package cmd

import (
	"fmt"
	"os"

	"secondmem/agent"

	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show knowledge base statistics",
	Long: `Display statistics about the knowledge base including file counts, line counts,
and topic breakdown.

Shows:
  - Total topics (directories)
  - Total content files
  - Total lines across all files
  - Last ingested date
  - Last rebalanced date
  - Per-topic file count breakdown

Examples:
  secondmem stats`,
	Run: func(cmd *cobra.Command, args []string) {
		stats, err := agent.Stats()
		if err != nil {
			fmt.Printf("Stats failed: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Knowledge Base Statistics\n")
		fmt.Printf("========================\n")
		fmt.Printf("Total topics: %d\n", stats.TotalTopics)
		fmt.Printf("Total files: %d\n", stats.TotalFiles)
		fmt.Printf("Total lines: %d\n", stats.TotalLines)
		fmt.Printf("Last ingested: %s\n", stats.LastIngested)
		fmt.Printf("Last rebalanced: %s\n", stats.LastRebalanced)
		fmt.Printf("\nTopic Breakdown:\n")
		for topic, count := range stats.TopicBreakdown {
			fmt.Printf("- %s: %d files\n", topic, count)
		}
	},
}

func init() {
	rootCmd.AddCommand(statsCmd)
}
