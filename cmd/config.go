/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"

	"secondmem/config"

	"github.com/spf13/cobra"
)

// configCmd represents the config command
var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage secondmem configuration",
	Long:  `View and modify configuration settings like model, provider, etc.`,
}

var configSetCmd = &cobra.Command{
	Use:   "set [key] [value]",
	Short: "Set a configuration value",
	Long:  `Set configuration values. Examples: set model gpt-4, set provider openai`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 2 {
			fmt.Println("Usage: secondmem config set [key] [value]")
			os.Exit(1)
		}

		key := args[0]
		value := args[1]

		cfg, err := config.LoadConfig(config.GetConfigPath())
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		switch key {
		case "model":
			switch cfg.Model.Provider {
			case "openai":
				cfg.OpenAI.Model = value
			case "anthropic":
				cfg.Anthropic.Model = value
			case "groq":
				cfg.Groq.Model = value
			default:
				fmt.Printf("Model change not supported for provider %s\n", cfg.Model.Provider)
				os.Exit(1)
			}
		case "provider":
			cfg.Model.Provider = value
		case "pdf.tiny_max_pages":
			fmt.Sscanf(value, "%d", &cfg.PDF.TinyMaxPages)
		case "pdf.medium_max_pages":
			fmt.Sscanf(value, "%d", &cfg.PDF.MediumMaxPages)
		case "pdf.pages_per_chunk":
			fmt.Sscanf(value, "%d", &cfg.PDF.PagesPerChunk)
		case "pdf.section_word_limit":
			fmt.Sscanf(value, "%d", &cfg.PDF.SectionWordLimit)
		default:
			fmt.Printf("Unknown key: %s\n", key)
			os.Exit(1)
		}

		if err := config.SaveConfig(config.GetConfigPath(), cfg); err != nil {
			fmt.Printf("Error saving config: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Set %s to %s\n", key, value)
	},
}

var configGetCmd = &cobra.Command{
	Use:   "get [key]",
	Short: "Get a configuration value",
	Long:  `Get configuration values. Examples: get model, get provider`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			fmt.Println("Usage: secondmem config get [key]")
			os.Exit(1)
		}

		key := args[0]

		cfg, err := config.LoadConfig(config.GetConfigPath())
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		switch key {
		case "model":
			var model string
			switch cfg.Model.Provider {
			case "openai":
				model = cfg.OpenAI.Model
			case "anthropic":
				model = cfg.Anthropic.Model
			case "groq":
				model = cfg.Groq.Model
			default:
				model = "unknown"
			}
			fmt.Printf("Model: %s\n", model)
		case "provider":
			fmt.Printf("Provider: %s\n", cfg.Model.Provider)
		case "pdf.tiny_max_pages":
			fmt.Printf("pdf.tiny_max_pages: %d\n", cfg.PDF.TinyMaxPages)
		case "pdf.medium_max_pages":
			fmt.Printf("pdf.medium_max_pages: %d\n", cfg.PDF.MediumMaxPages)
		case "pdf.pages_per_chunk":
			fmt.Printf("pdf.pages_per_chunk: %d\n", cfg.PDF.PagesPerChunk)
		case "pdf.section_word_limit":
			fmt.Printf("pdf.section_word_limit: %d\n", cfg.PDF.SectionWordLimit)
		default:
			fmt.Printf("Unknown key: %s\n", key)
			os.Exit(1)
		}
	},
}

func init() {
	rootCmd.AddCommand(configCmd)

	configCmd.AddCommand(configSetCmd)
	configCmd.AddCommand(configGetCmd)
}
