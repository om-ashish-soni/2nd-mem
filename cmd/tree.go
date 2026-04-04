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

// treeCmd represents the tree command
var treeCmd = &cobra.Command{
	Use:   "tree",
	Short: "Display the knowledge base hierarchy as a tree",
	Long:  `Print an ASCII tree representation of the knowledge base structure.`,
	Run: func(cmd *cobra.Command, args []string) {
		depth, _ := cmd.Flags().GetInt("depth")

		tree, err := agent.Tree(depth)
		if err != nil {
			fmt.Printf("Tree failed: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(tree)
	},
}

func init() {
	rootCmd.AddCommand(treeCmd)

	treeCmd.Flags().Int("depth", 0, "Maximum depth to display (0 for unlimited)")
}
