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

// validateCmd represents the validate command
var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate knowledge base integrity",
	Long:  `Check that all hierarchy.md files have valid links and structure.`,
	Run: func(cmd *cobra.Command, args []string) {
		issues, err := agent.Validate()
		if err != nil {
			fmt.Printf("Validate failed: %v\n", err)
			os.Exit(1)
		}

		if len(issues) == 0 {
			fmt.Println("Knowledge base is valid.")
		} else {
			fmt.Println("Validation issues found:")
			for _, issue := range issues {
				fmt.Printf("- %s\n", issue)
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
