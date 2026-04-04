/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"secondmem/agent"

	"github.com/spf13/cobra"
)

// statsCmd represents the stats command
var statsCmd = &cobra.Command{
	Use:   "stats",
	Short: "Show knowledge base statistics",
	Long:  `Display statistics about the knowledge base: file counts, line counts, topic breakdown.`,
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
