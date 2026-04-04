/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"syscall"

	"golang.org/x/term"

	"secondmem/config"

	"github.com/spf13/cobra"
)

// authCmd represents the auth command
var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication for LLM providers",
	Long: `Manage authentication for different LLM providers.

Supported providers: openai, anthropic, groq, github (copilot)

Examples:
  secondmem auth openai     # Set OpenAI API key
  secondmem auth status     # Show current provider and masked key
  secondmem auth switch     # Switch active provider`,
}

var authOpenAICmd = &cobra.Command{
	Use:   "openai",
	Short: "Set OpenAI API key",
	Long:  `Prompt for OpenAI API key and save it to config`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := loadOrCreateConfig()
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		fmt.Print("Enter OpenAI API key: ")
		apiKey, err := readPassword()
		if err != nil {
			fmt.Printf("Error reading API key: %v\n", err)
			os.Exit(1)
		}

		cfg.OpenAI.APIKey = strings.TrimSpace(apiKey)
		cfg.Model.Provider = "openai"

		if err := config.SaveConfig(config.GetConfigPath(), cfg); err != nil {
			fmt.Printf("Error saving config: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("OpenAI API key saved. Provider set to openai.")
	},
}

var authGroqCmd = &cobra.Command{
	Use:   "groq",
	Short: "Set Groq API key",
	Long:  `Prompt for Groq API key and save it to config`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := loadOrCreateConfig()
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		fmt.Print("Enter Groq API key: ")
		apiKey, err := readPassword()
		if err != nil {
			fmt.Printf("Error reading API key: %v\n", err)
			os.Exit(1)
		}

		cfg.Groq.APIKey = strings.TrimSpace(apiKey)
		cfg.Model.Provider = "groq"

		if err := config.SaveConfig(config.GetConfigPath(), cfg); err != nil {
			fmt.Printf("Error saving config: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Groq API key saved. Provider set to groq.")
	},
}

var authAnthropicCmd = &cobra.Command{
	Use:   "anthropic",
	Short: "Set Anthropic API key",
	Long:  `Prompt for Anthropic API key and save it to config`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := loadOrCreateConfig()
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		fmt.Print("Enter Anthropic API key: ")
		apiKey, err := readPassword()
		if err != nil {
			fmt.Printf("Error reading API key: %v\n", err)
			os.Exit(1)
		}

		cfg.Anthropic.APIKey = strings.TrimSpace(apiKey)
		cfg.Model.Provider = "anthropic"

		if err := config.SaveConfig(config.GetConfigPath(), cfg); err != nil {
			fmt.Printf("Error saving config: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("Anthropic API key saved. Provider set to anthropic.")
	},
}

var authGithubCmd = &cobra.Command{
	Use:   "github",
	Short: "Set GitHub Copilot token",
	Long:  `Prompt for GitHub Copilot token and save it to config`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := loadOrCreateConfig()
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		fmt.Print("Enter GitHub Copilot token: ")
		token, err := readPassword()
		if err != nil {
			fmt.Printf("Error reading token: %v\n", err)
			os.Exit(1)
		}

		cfg.Copilot.Token = strings.TrimSpace(token)
		cfg.Model.Provider = "copilot"

		if err := config.SaveConfig(config.GetConfigPath(), cfg); err != nil {
			fmt.Printf("Error saving config: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("GitHub Copilot token saved. Provider set to copilot.")
	},
}

var authSwitchCmd = &cobra.Command{
	Use:   "switch",
	Short: "Switch active LLM provider",
	Long:  `Interactively select a new active LLM provider`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig(config.GetConfigPath())
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		providers := []string{"openai", "anthropic", "groq", "copilot"}
		fmt.Println("Available providers:")
		for i, p := range providers {
			status := ""
			if p == cfg.Model.Provider {
				status = " (current)"
			}
			fmt.Printf("%d. %s%s\n", i+1, p, status)
		}

		fmt.Print("Select provider (1-4): ")
		var choice int
		fmt.Scanf("%d", &choice)
		if choice < 1 || choice > 4 {
			fmt.Println("Invalid choice")
			os.Exit(1)
		}

		selected := providers[choice-1]
		cfg.Model.Provider = selected

		if err := config.SaveConfig(config.GetConfigPath(), cfg); err != nil {
			fmt.Printf("Error saving config: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Switched to provider: %s\n", selected)
	},
}

var authStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show authentication status",
	Long:  `Show the current active provider and masked API key`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig(config.GetConfigPath())
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Active provider: %s\n", cfg.Model.Provider)

		switch cfg.Model.Provider {
		case "openai":
			if cfg.OpenAI.APIKey != "" {
				masked := maskKey(cfg.OpenAI.APIKey)
				fmt.Printf("OpenAI API key: %s\n", masked)
			} else {
				fmt.Println("OpenAI API key: not set")
			}
		case "anthropic":
			if cfg.Anthropic.APIKey != "" {
				masked := maskKey(cfg.Anthropic.APIKey)
				fmt.Printf("Anthropic API key: %s\n", masked)
			} else {
				fmt.Println("Anthropic API key: not set")
			}
		case "groq":
			if cfg.Groq.APIKey != "" {
				masked := maskKey(cfg.Groq.APIKey)
				fmt.Printf("Groq API key: %s\n", masked)
			} else {
				fmt.Println("Groq API key: not set")
			}
		case "copilot":
			if cfg.Copilot.Token != "" {
				masked := maskKey(cfg.Copilot.Token)
				fmt.Printf("GitHub Copilot token: %s\n", masked)
			} else {
				fmt.Println("GitHub Copilot token: not set")
			}
		default:
			fmt.Println("Provider not configured")
		}
	},
}

func init() {
	rootCmd.AddCommand(authCmd)

	authCmd.AddCommand(authOpenAICmd)
	authCmd.AddCommand(authAnthropicCmd)
	authCmd.AddCommand(authGroqCmd)
	authCmd.AddCommand(authGithubCmd)
	authCmd.AddCommand(authSwitchCmd)
	authCmd.AddCommand(authStatusCmd)
}

func loadOrCreateConfig() (*config.Config, error) {
	cfgPath := config.GetConfigPath()
	cfg, err := config.LoadConfig(cfgPath)
	if err != nil {
		// If config doesn't exist, create default
		cfg = &config.Config{
			Model: config.ModelConfig{Provider: "openai"},
			OpenAI: config.OpenAIConfig{
				Model: "gpt-4o",
			},
			Anthropic: config.AnthropicConfig{
				Model: "claude-sonnet-4-5",
			},
			Groq: config.GroqConfig{
				Model: "llama-3.3-70b-versatile",
			},
			Knowledge: config.KnowledgeConfig{
				Path:         "~/.secondmem/knowledge",
				MaxFileLines: 1116,
			},
		}
	}
	return cfg, nil
}

func readPassword() (string, error) {
	// Try to read from stdin without echo
	fd := int(syscall.Stdin)
	oldState, err := term.GetState(fd)
	if err != nil {
		// Fallback to regular input
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			return scanner.Text(), nil
		}
		return "", scanner.Err()
	}
	defer term.Restore(fd, oldState)

	fmt.Print("")
	bytePassword, err := term.ReadPassword(fd)
	if err != nil {
		return "", err
	}
	fmt.Println() // Print newline after password input
	return string(bytePassword), nil
}

func maskKey(key string) string {
	if len(key) <= 8 {
		return strings.Repeat("*", len(key))
	}
	return key[:4] + strings.Repeat("*", len(key)-8) + key[len(key)-4:]
}
