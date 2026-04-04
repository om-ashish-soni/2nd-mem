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

// rebalanceCmd represents the rebalance command
var rebalanceCmd = &cobra.Command{
	Use:   "rebalance",
	Short: "Manually trigger knowledge base rebalance",
	Long: `Run rebalance operations on the knowledge base to maintain structure.
This includes checking file sizes, validating links, and merging duplicates.

Use --dry-run to see what would be changed without applying.`,
	Run: func(cmd *cobra.Command, args []string) {
		dryRun, _ := cmd.Flags().GetBool("dry-run")

		results, err := agent.Rebalance(dryRun)
		if err != nil {
			fmt.Printf("Rebalance failed: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Rebalance completed.")
		for _, result := range results {
			fmt.Println(result)
		}
	},
}

func init() {
	rootCmd.AddCommand(rebalanceCmd)

	rebalanceCmd.Flags().Bool("dry-run", false, "Show what would be changed without applying")
}
