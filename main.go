package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/ha-tui/ha-tui/internal/api"
	"github.com/ha-tui/ha-tui/internal/config"
	"github.com/ha-tui/ha-tui/internal/ui"
)

var version = "dev"

func main() {
	// Parse flags
	configPath := flag.String("config", "", "Path to config file (default: ~/.config/ha-tui/config.yaml)")
	showVersion := flag.Bool("version", false, "Show version")
	setup := flag.Bool("setup", false, "Run interactive setup")
	skipCheck := flag.Bool("skip-check", false, "Skip connection check at startup")
	flag.Parse()

	if *showVersion {
		fmt.Printf("ha-tui version %s\n", version)
		os.Exit(0)
	}

	// Determine config path
	cfgPath := *configPath
	if cfgPath == "" {
		var err error
		cfgPath, err = config.DefaultConfigPath()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}

	// Check if setup is needed
	if *setup || !config.Exists(cfgPath) {
		if err := runSetup(cfgPath); err != nil {
			fmt.Fprintf(os.Stderr, "Setup failed: %v\n", err)
			os.Exit(1)
		}
	}

	// Load config
	cfg, err := config.Load(cfgPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		fmt.Fprintf(os.Stderr, "Run 'ha-tui --setup' to create a config file.\n")
		os.Exit(1)
	}

	// Check connection to Home Assistant (unless skipped)
	if !*skipCheck {
		if err := checkConnection(cfg); err != nil {
			os.Exit(1)
		}
	}

	// Create and run the app
	app := ui.NewApp(cfg)
	p := tea.NewProgram(app, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func runSetup(cfgPath string) error {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Home Assistant TUI Setup")
	fmt.Println("========================")
	fmt.Println()

	// Get existing config or defaults
	cfg := config.Default()
	if config.Exists(cfgPath) {
		existing, err := config.Load(cfgPath)
		if err == nil {
			cfg = existing
		}
	}

	// URL
	fmt.Printf("Home Assistant URL [%s]: ", cfg.URL)
	url, _ := reader.ReadString('\n')
	url = strings.TrimSpace(url)
	if url != "" {
		cfg.URL = url
	}

	// Token
	fmt.Println()
	fmt.Println("You need a Long-Lived Access Token from Home Assistant.")
	fmt.Println("Go to your HA profile page -> Security -> Long-Lived Access Tokens -> Create Token")
	fmt.Println()
	fmt.Printf("TIP: For better security, set the %s environment variable instead.\n", config.TokenEnvVar)
	fmt.Println()

	// Check if token is already set via environment
	if envToken := os.Getenv(config.TokenEnvVar); envToken != "" {
		fmt.Printf("Token detected from %s environment variable.\n", config.TokenEnvVar)
	} else {
		tokenPrompt := "Access Token"
		if cfg.Token != "" {
			tokenPrompt += " [keep existing]"
		}
		fmt.Printf("%s: ", tokenPrompt)
		token, _ := reader.ReadString('\n')
		token = strings.TrimSpace(token)
		if token != "" {
			cfg.Token = token
		}
	}

	// Final check - token could come from env var or config
	if cfg.Token == "" && os.Getenv(config.TokenEnvVar) == "" {
		return fmt.Errorf("access token is required (provide here or set %s env var)", config.TokenEnvVar)
	}

	// Refresh interval
	fmt.Println()
	fmt.Printf("Auto-refresh interval in seconds (0 to disable) [%d]: ", cfg.RefreshInterval)
	refreshStr, _ := reader.ReadString('\n')
	refreshStr = strings.TrimSpace(refreshStr)
	if refreshStr != "" {
		if interval, err := strconv.Atoi(refreshStr); err == nil {
			cfg.RefreshInterval = interval
		} else {
			fmt.Printf("Warning: '%s' is not a valid number, keeping default (%d seconds)\n", refreshStr, cfg.RefreshInterval)
		}
	}

	// Save config
	if err := cfg.Save(cfgPath); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println()
	fmt.Printf("Config saved to %s\n", cfgPath)
	fmt.Println("You can now run ha-tui to start the application.")
	fmt.Println()

	return nil
}

// checkConnection verifies connectivity to Home Assistant
func checkConnection(cfg *config.Config) error {
	fmt.Print("Connecting to Home Assistant... ")

	client := api.NewClient(cfg)
	if err := client.CheckConnection(); err != nil {
		fmt.Println("FAILED")
		fmt.Fprintln(os.Stderr)

		// Provide helpful error messages based on error type
		switch {
		case api.IsAuthError(err):
			fmt.Fprintln(os.Stderr, "Authentication failed. Please check your access token.")
			fmt.Fprintln(os.Stderr, "You can generate a new token in Home Assistant:")
			fmt.Fprintln(os.Stderr, "  Profile -> Security -> Long-Lived Access Tokens")
		case api.IsConnectionError(err):
			fmt.Fprintf(os.Stderr, "Could not connect to Home Assistant at %s\n", cfg.URL)
			fmt.Fprintln(os.Stderr, "Please verify:")
			fmt.Fprintln(os.Stderr, "  - The URL is correct")
			fmt.Fprintln(os.Stderr, "  - Home Assistant is running")
			fmt.Fprintln(os.Stderr, "  - Your network connection is working")
		case api.IsUnavailableError(err):
			fmt.Fprintln(os.Stderr, "Home Assistant is temporarily unavailable.")
			fmt.Fprintln(os.Stderr, "Please try again in a moment.")
		default:
			fmt.Fprintf(os.Stderr, "Connection error: %v\n", err)
		}

		fmt.Fprintln(os.Stderr)
		fmt.Fprintln(os.Stderr, "Use --skip-check to bypass this check (not recommended).")
		return err
	}

	fmt.Println("OK")
	return nil
}
