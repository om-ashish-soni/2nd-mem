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

// askCmd represents the ask command
var askCmd = &cobra.Command{
	Use:   "ask [query]",
	Short: "Query the knowledge base with natural language",
	Long: `Ask questions about your knowledge base in natural language.
The agent will navigate the hierarchy and synthesize answers from relevant files.

Examples:
  secondmem ask "what do I know about transformers?"
  secondmem ask --cite "how does attention work?"`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Println("Error: must provide a query")
			os.Exit(1)
		}

		query := args[0]
		cite, _ := cmd.Flags().GetBool("cite")

		answer, sources, err := agent.Ask(query, cite)
		if err != nil {
			fmt.Printf("Query failed: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(answer)
		if cite && len(sources) > 0 {
			fmt.Println("\nSources:")
			for _, src := range sources {
				fmt.Printf("- %s\n", src)
			}
		}
	},
}

func init() {
	rootCmd.AddCommand(askCmd)

	askCmd.Flags().Bool("cite", false, "Show source files used in the answer")
}
