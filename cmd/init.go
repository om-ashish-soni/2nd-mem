/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"secondmem/graph"

	"github.com/spf13/cobra"
)

// initCmd represents the init command
var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize the secondmem knowledge base",
	Long: `Initialize the secondmem knowledge base by creating the necessary directory structure
and configuration files at ~/.secondmem/ (or custom path).

This creates:
- ~/.secondmem/skill.md (agent constitution)
- ~/.secondmem/config.toml (provider configuration)
- ~/.secondmem/knowledge/ (knowledge base root)
- ~/.secondmem/knowledge/hierarchy.md (root table of contents)
- ~/.secondmem/logs/ (operation logs)`,
	Run: func(cmd *cobra.Command, args []string) {
		path, _ := cmd.Flags().GetString("path")
		if path == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				fmt.Printf("Error getting home directory: %v\n", err)
				os.Exit(1)
			}
			path = filepath.Join(home, ".secondmem")
		}

		// Check if the KB has already been initialized
		// (check for key files, not just directory existence)
		skillPath := filepath.Join(path, "skill.md")
		configPath := filepath.Join(path, "config.toml")
		hierarchyPath := filepath.Join(path, "knowledge", "hierarchy.md")

		if _, skillErr := os.Stat(skillPath); skillErr == nil {
			fmt.Printf("Error: %s already exists\n", path)
			os.Exit(1)
		}
		if _, configErr := os.Stat(configPath); configErr == nil {
			fmt.Printf("Error: %s already exists\n", path)
			os.Exit(1)
		}
		if _, hierarchyErr := os.Stat(hierarchyPath); hierarchyErr == nil {
			fmt.Printf("Error: %s already exists\n", path)
			os.Exit(1)
		}

		// Create directories
		dirs := []string{path, filepath.Join(path, "knowledge"), filepath.Join(path, "logs")}
		for _, dir := range dirs {
			if err := os.MkdirAll(dir, 0755); err != nil {
				fmt.Printf("Error creating directory %s: %v\n", dir, err)
				os.Exit(1)
			}
		}

		// Copy skill.md
		skillSrc := "skill.md"
		// Try multiple locations
		if _, err := os.Stat(skillSrc); os.IsNotExist(err) {
			// Try from project root if running from a test directory
			skillSrc = filepath.Join(filepath.Dir(os.Args[0]), "..", "skill.md")
			if _, err := os.Stat(skillSrc); os.IsNotExist(err) {
				// Try absolute path from cwd parent
				cwd, _ := os.Getwd()
				skillSrc = filepath.Join(filepath.Dir(cwd), "skill.md")
				if _, err := os.Stat(skillSrc); os.IsNotExist(err) {
					// Last resort: try executable's directory
					execPath, execErr := os.Executable()
					if execErr == nil {
						skillSrc = filepath.Join(filepath.Dir(execPath), "skill.md")
					}
				}
			}
		}
		skillDst := filepath.Join(path, "skill.md")
		if err := copyFile(skillSrc, skillDst); err != nil {
			fmt.Printf("Error copying skill.md: %v\n", err)
			os.Exit(1)
		}

		// Create config.toml
		configContent := `[model]
provider = "openai"

[openai]
api_key = ""
model = "gpt-4o"

[knowledge]
path = "~/.secondmem/knowledge"
max_file_lines = 1116
`
		if err := os.WriteFile(configPath, []byte(configContent), 0644); err != nil {
			fmt.Printf("Error creating config.toml: %v\n", err)
			os.Exit(1)
		}

		// Create root hierarchy.md
		hierarchyContent := `# secondmem Knowledge Base

## Summary
Total topics: 0
Total files: 0
Last ingested: Never
Last rebalanced: Never

## Topic Directories

## Recent Ingests

## Last Updated
2026-04-04
`
		if err := os.WriteFile(hierarchyPath, []byte(hierarchyContent), 0644); err != nil {
			fmt.Printf("Error creating hierarchy.md: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Initialized secondmem at %s\n", path)

		// Create graph.db
		graphPath := filepath.Join(path, "graph.db")
		g, err := graph.Open(graphPath)
		if err != nil {
			fmt.Printf("Warning: failed to create graph.db: %v\n", err)
		} else {
			defer g.Close()
			fmt.Printf("Created knowledge graph at %s\n", graphPath)
		}
	},
}

func copyFile(src, dst string) error {
	data, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	return os.WriteFile(dst, data, 0644)
}

func init() {
	rootCmd.AddCommand(initCmd)

	// Here you will define your flags and configuration settings.

	initCmd.Flags().String("path", "", "Custom path for secondmem directory (default: ~/.secondmem)")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// initCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
