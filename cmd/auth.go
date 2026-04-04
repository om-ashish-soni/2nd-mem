/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"golang.org/x/term"

	"secondmem/config"
	"secondmem/providers"

	"github.com/spf13/cobra"
)

// VSCode OAuth client ID — used for device flow (same as aider, copilot-cli, etc.)
const vscodeClientID = "Iv1.b507a08c87ecfe98"

// authCmd represents the auth command
var authCmd = &cobra.Command{
	Use:   "auth",
	Short: "Manage authentication for LLM providers",
	Long: `Manage authentication for different LLM providers.

Supported providers: openai, anthropic, groq, copilot

Examples:
  secondmem auth openai           # Set OpenAI API key
  secondmem auth copilot --pat    # Set GitHub Copilot via PAT
  secondmem auth status           # Show current provider and masked key
  secondmem auth switch           # Switch active provider`,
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

// authGithubCmd — legacy command, kept for backward compatibility.
// Delegates to the new auth copilot --pat flow.
var authGithubCmd = &cobra.Command{
	Use:    "github",
	Short:  "Set GitHub Copilot token (legacy — use 'auth copilot --pat' instead)",
	Long:   `Prompt for GitHub Copilot token and save it to config. This is a legacy command; prefer 'secondmem auth copilot --pat'.`,
	Hidden: true,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := loadOrCreateConfig()
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		fmt.Print("Enter GitHub Copilot token (fine-grained PAT with Copilot Requests permission): ")
		token, err := readPassword()
		if err != nil {
			fmt.Printf("Error reading token: %v\n", err)
			os.Exit(1)
		}

		token = strings.TrimSpace(token)
		if token == "" {
			fmt.Println("Error: token cannot be empty")
			os.Exit(1)
		}

		fmt.Println("Validating token...")
		subscription, err := providers.ValidateGitHubToken(token)
		if err != nil {
			Warn("Token validation warning: %v", err)
			fmt.Println("Proceeding anyway (token may still work at runtime)...")
		} else {
			Success("Token valid")
			Success("Copilot subscription verified: %s", subscription)
		}

		cfg.Copilot.Mode = "pat"
		cfg.Copilot.GitHubToken = token
		cfg.Copilot.Model = "claude-sonnet-4-5"
		cfg.Model.Provider = "copilot"

		if err := config.SaveConfig(config.GetConfigPath(), cfg); err != nil {
			fmt.Printf("Error saving config: %v\n", err)
			os.Exit(1)
		}

		Success("Saved to ~/.secondmem/config.toml")
		fmt.Println("GitHub Copilot token saved. Provider set to copilot (pat mode).")
	},
}

// ─── SECONDMEM-019/019b/019d: New "auth copilot" command with --pat, --device, --model, --list-models ───

var copilotPAT bool
var copilotDevice bool
var copilotModel string
var copilotListModels bool

var authCopilotCmd = &cobra.Command{
	Use:   "copilot",
	Short: "Authenticate with GitHub Copilot as an LLM provider",
	Long: `Authenticate with GitHub Copilot to use it as an LLM backend.

Two modes are available:
  --pat     Official fine-grained PAT with "Copilot Requests" permission (recommended)
  --device  OAuth device flow using VSCode's client ID (unofficial — use at your own risk)

Examples:
  secondmem auth copilot --pat                    # PAT mode (official)
  secondmem auth copilot --pat --model gpt-4o     # PAT with specific model
  secondmem auth copilot --device                 # Device flow (unofficial)
  secondmem auth copilot --list-models            # List available models`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if copilotListModels {
			return copilotListModelsCmd(cmd, args)
		}
		if copilotDevice {
			return copilotDeviceFlowCmd(cmd, args)
		}
		// Default to PAT mode if neither flag is set
		return copilotPATFlowCmd(cmd, args)
	},
}

func init() {
	authCopilotCmd.Flags().BoolVar(&copilotPAT, "pat", false, "Authenticate using a fine-grained GitHub PAT (official)")
	authCopilotCmd.Flags().BoolVar(&copilotDevice, "device", false, "Authenticate using OAuth device flow (unofficial — may violate ToS)")
	authCopilotCmd.Flags().StringVar(&copilotModel, "model", "", "Set the Copilot model (default: claude-sonnet-4-5)")
	authCopilotCmd.Flags().BoolVar(&copilotListModels, "list-models", false, "List available Copilot models for your subscription")
}

// copilotPATFlowCmd implements SECONDMEM-019: Official PAT mode
func copilotPATFlowCmd(cmd *cobra.Command, args []string) error {
	cfg, err := loadOrCreateConfig()
	if err != nil {
		return fmt.Errorf("error loading config: %w", err)
	}

	fmt.Println("Enter your GitHub fine-grained PAT (needs \"Copilot Requests\" permission):")
	token, err := readPassword()
	if err != nil {
		return fmt.Errorf("error reading token: %w", err)
	}

	token = strings.TrimSpace(token)
	if token == "" {
		return fmt.Errorf("token cannot be empty")
	}

	fmt.Println("Validating token...")
	subscription, err := providers.ValidateGitHubToken(token)
	if err != nil {
		Warn("Token validation warning: %v", err)
		fmt.Println("Proceeding anyway (token may still work at runtime)...")
	} else {
		Success("Token valid")
		Success("Copilot subscription verified: %s", subscription)
	}

	model := copilotModel
	if model == "" {
		model = "claude-sonnet-4-5"
	}

	cfg.Copilot.Mode = "pat"
	cfg.Copilot.GitHubToken = token
	cfg.Copilot.Model = model
	cfg.Model.Provider = "copilot"

	if err := config.SaveConfig(config.GetConfigPath(), cfg); err != nil {
		return fmt.Errorf("error saving config: %w", err)
	}

	Success("Saved to ~/.secondmem/config.toml")
	fmt.Printf("Provider: copilot (pat mode) | model: %s\n", model)
	return nil
}

// copilotDeviceFlowCmd implements SECONDMEM-019b: Device flow mode (unofficial)
func copilotDeviceFlowCmd(cmd *cobra.Command, args []string) error {
	// Show disclaimer
	fmt.Println("! WARNING: This uses GitHub's internal Copilot API via the VSCode OAuth app.")
	fmt.Println("! This is not officially supported for third-party tools and may violate")
	fmt.Println("! GitHub's Terms of Service. Proceed at your own risk.")
	fmt.Print("Continue? [y/N]: ")

	reader := bufio.NewReader(os.Stdin)
	confirm, _ := reader.ReadString('\n')
	confirm = strings.TrimSpace(strings.ToLower(confirm))
	if confirm != "y" && confirm != "yes" {
		fmt.Println("Aborted.")
		return nil
	}

	// Step 1: Request device code
	fmt.Println("\nRequesting device code...")
	deviceCode, userCode, verificationURI, interval, expiresIn, err := requestDeviceCode()
	if err != nil {
		return fmt.Errorf("failed to request device code: %w", err)
	}

	// Step 2: Show user code
	fmt.Printf("\nOpen this URL in your browser: %s\n", verificationURI)
	fmt.Printf("Enter code: %s\n", userCode)

	// Try to copy to clipboard
	if err := copyToClipboard(userCode); err != nil {
		fmt.Printf("(Clipboard copy failed: %v — please copy the code manually)\n", err)
	} else {
		fmt.Println("(Code copied to clipboard — paste it on the GitHub page)")
	}

	// Try to open browser
	go func() {
		openBrowser(verificationURI)
	}()

	// Step 3: Poll for OAuth token
	fmt.Println("\nWaiting for GitHub authorization...")
	deadline := time.Now().Add(time.Duration(expiresIn) * time.Second)
	pollInterval := time.Duration(interval) * time.Second
	if pollInterval < time.Second {
		pollInterval = time.Second
	}

	var oauthToken string
	for time.Now().Before(deadline) {
		time.Sleep(pollInterval)

		tokenResp, err := pollDeviceToken(deviceCode)
		if err == nil {
			oauthToken = tokenResp
			break
		}

		// Check for specific error types
		errStr := err.Error()
		if strings.Contains(errStr, "authorization_pending") {
			// Expected — keep polling
			continue
		} else if strings.Contains(errStr, "slow_down") {
			// GitHub is rate-limiting — increase interval
			pollInterval += time.Second
			continue
		} else if strings.Contains(errStr, "expired_token") {
			return fmt.Errorf("device code expired — please try again")
		} else if strings.Contains(errStr, "access_denied") {
			return fmt.Errorf("authorization denied by user")
		}
		// Other errors — keep trying until deadline
	}

	if oauthToken == "" {
		return fmt.Errorf("authorization timed out — please try again")
	}

	// Step 4: Validate token and check Copilot subscription
	Success("Authenticated")
	subscription, err := providers.ValidateGitHubToken(oauthToken)
	if err != nil {
		Warn("Could not verify Copilot subscription: %v", err)
		fmt.Println("Proceeding anyway...")
	} else {
		Success("Copilot subscription verified: %s", subscription)
	}

	model := copilotModel
	if model == "" {
		model = "claude-sonnet-4-5"
	}

	cfg, err := loadOrCreateConfig()
	if err != nil {
		return fmt.Errorf("error loading config: %w", err)
	}

	cfg.Copilot.Mode = "device"
	cfg.Copilot.GitHubToken = oauthToken
	cfg.Copilot.Model = model
	cfg.Model.Provider = "copilot"

	if err := config.SaveConfig(config.GetConfigPath(), cfg); err != nil {
		return fmt.Errorf("error saving config: %w", err)
	}

	Success("Saved to ~/.secondmem/config.toml")
	fmt.Printf("Provider: copilot (device-flow mode) | model: %s\n", model)
	return nil
}

// copilotListModelsCmd implements SECONDMEM-019d: List available models
func copilotListModelsCmd(cmd *cobra.Command, args []string) error {
	cfg, err := config.LoadConfig(config.GetConfigPath())
	if err != nil {
		return fmt.Errorf("error loading config: %w", err)
	}

	if cfg.Copilot.GitHubToken == "" {
		return fmt.Errorf("no GitHub token configured — run 'secondmem auth copilot --pat' first")
	}

	// Get a session token to query the models endpoint
	tm := providers.NewCopilotTokenManager(cfg.Copilot.GitHubToken)
	sessionToken, err := tm.GetSessionToken()
	if err != nil {
		return fmt.Errorf("failed to get session token: %w", err)
	}

	// Query models endpoint
	req, err := http.NewRequest("GET", "https://api.githubcopilot.com/models", nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+sessionToken)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to fetch models: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("models endpoint returned HTTP %d: %s", resp.StatusCode, string(body))
	}

	var models []map[string]interface{}
	if err := json.Unmarshal(body, &models); err != nil {
		// Try single object response
		var wrapper map[string]interface{}
		if err2 := json.Unmarshal(body, &wrapper); err2 == nil {
			if data, ok := wrapper["data"].([]interface{}); ok {
				fmt.Printf("Available Copilot models (%d):\n", len(data))
				for i, m := range data {
					if mm, ok := m.(map[string]interface{}); ok {
						name := mm["name"]
						fmt.Printf("  %d. %s\n", i+1, name)
					}
				}
				return nil
			}
		}
		return fmt.Errorf("failed to parse models response: %w", err)
	}

	fmt.Printf("Available Copilot models (%d):\n", len(models))
	for i, m := range models {
		name := m["name"]
		fmt.Printf("  %d. %s\n", i+1, name)
	}

	return nil
}

// ─── Device Flow Helper Functions ───

type deviceCodeResponse struct {
	DeviceCode      string `json:"device_code"`
	UserCode        string `json:"user_code"`
	VerificationURI string `json:"verification_uri"`
	ExpiresIn       int    `json:"expires_in"`
	Interval        int    `json:"interval"`
}

func requestDeviceCode() (deviceCode, userCode, verificationURI string, interval, expiresIn int, err error) {
	data := url.Values{}
	data.Set("client_id", vscodeClientID)
	data.Set("scope", "read:user")

	req, err := http.NewRequest("POST", "https://github.com/login/device/code", strings.NewReader(data.Encode()))
	if err != nil {
		return "", "", "", 0, 0, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", "", "", 0, 0, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", "", "", 0, 0, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", "", "", 0, 0, fmt.Errorf("device code request failed (HTTP %d): %s", resp.StatusCode, string(body))
	}

	var dcResp deviceCodeResponse
	if err := json.Unmarshal(body, &dcResp); err != nil {
		return "", "", "", 0, 0, fmt.Errorf("failed to parse response: %w", err)
	}

	return dcResp.DeviceCode, dcResp.UserCode, dcResp.VerificationURI, dcResp.Interval, dcResp.ExpiresIn, nil
}

func pollDeviceToken(deviceCode string) (string, error) {
	data := url.Values{}
	data.Set("client_id", vscodeClientID)
	data.Set("device_code", deviceCode)
	data.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")

	resp, err := http.PostForm("https://github.com/login/oauth/access_token", data)
	if err != nil {
		return "", fmt.Errorf("poll request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read poll response: %w", err)
	}

	// GitHub returns URL-encoded form data, not JSON, for this endpoint
	vals, err := url.ParseQuery(string(body))
	if err != nil {
		return "", fmt.Errorf("failed to parse poll response: %w", err)
	}

	if errMsg := vals.Get("error"); errMsg != "" {
		desc := vals.Get("error_description")
		if desc != "" {
			return "", fmt.Errorf("%s: %s", errMsg, desc)
		}
		return "", fmt.Errorf("%s", errMsg)
	}

	accessToken := vals.Get("access_token")
	if accessToken == "" {
		return "", fmt.Errorf("no access_token in response")
	}

	return accessToken, nil
}

// openBrowser attempts to open a URL in the default browser.
func openBrowser(url string) error {
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "linux":
		cmd = "xdg-open"
		args = []string{url}
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", url}
	default:
		return fmt.Errorf("unsupported platform for browser: %s", runtime.GOOS)
	}

	c := exec.Command(cmd, args...)
	return c.Start()
}

// copyToClipboard copies text to the system clipboard using OS-specific commands.
func copyToClipboard(text string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("pbcopy")
	case "linux":
		// Try wl-clipboard first (Wayland), then xclip (X11), then xsel
		for _, c := range []string{"wlcopy", "xclip", "xsel"} {
			if _, err := exec.LookPath(c); err == nil {
				if c == "xclip" {
					cmd = exec.Command("xclip", "-selection", "clipboard")
				} else if c == "xsel" {
					cmd = exec.Command("xsel", "--clipboard", "--input")
				} else {
					cmd = exec.Command("wl-copy")
				}
				break
			}
		}
		if cmd == nil {
			return fmt.Errorf("no clipboard utility found (install wl-clipboard, xclip, or xsel)")
		}
	case "windows":
		cmd = exec.Command("clip")
	default:
		return fmt.Errorf("unsupported platform for clipboard: %s", runtime.GOOS)
	}

	cmd.Stdin = strings.NewReader(text)
	return cmd.Run()
}

// ─── End Device Flow Helpers ───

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
			if cfg.Copilot.GitHubToken != "" {
				masked := maskKey(cfg.Copilot.GitHubToken)
				mode := cfg.Copilot.Mode
				if mode == "" {
					mode = "unknown"
				}
				model := cfg.Copilot.Model
				if model == "" {
					model = "claude-sonnet-4-5"
				}
				fmt.Printf("GitHub Copilot: %s (mode: %s, model: %s)\n", masked, mode, model)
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
	authCmd.AddCommand(authCopilotCmd)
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
			Copilot: config.CopilotConfig{
				Model: "claude-sonnet-4-5",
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
	fd := int(os.Stdin.Fd())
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
