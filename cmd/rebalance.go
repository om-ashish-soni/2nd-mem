package cmd

import (
	"fmt"
	"os"

	"secondmem/agent"

	"github.com/spf13/cobra"
)

var rebalanceCmd = &cobra.Command{
	Use:   "rebalance",
	Short: "Manually trigger knowledge base rebalance",
	Long: `Run maintenance operations on the knowledge base to maintain structure and quality.

Rebalance performs 7 checks:
  1. File Size - Files exceeding max lines are split by theme
  2. Orphaned Files - Files not referenced in any hierarchy.md
  3. Dead Links - Broken links in hierarchy.md files
  4. Cross-Reference Integrity - Broken cross-references between files
  5. Hierarchy Completeness - All files listed in their hierarchy.md
  6. Merge Candidates - Files with >70% semantic overlap
  7. Root Hierarchy Sync - All topic dirs listed in root hierarchy.md

Use --dry-run to preview changes without applying them.

Examples:
  secondmem rebalance              # Run full rebalance
  secondmem rebalance --dry-run    # Preview what would change`,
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
