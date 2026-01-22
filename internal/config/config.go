package config

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// TokenEnvVar is the environment variable name for the Home Assistant token
const TokenEnvVar = "HA_TOKEN"

// TokenSource indicates where the token was loaded from
type TokenSource int

const (
	TokenSourceNone TokenSource = iota
	TokenSourceFile
	TokenSourceEnv
)

// Config holds the application configuration
type Config struct {
	URL             string      `yaml:"url"`
	Token           string      `yaml:"token,omitempty"`
	RefreshInterval int         `yaml:"refresh_interval"` // in seconds, 0 to disable
	tokenSource     TokenSource // not serialized, tracks where token came from
}

// DefaultConfigPath returns the default config file path
func DefaultConfigPath() (string, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(homeDir, ".config", "ha-tui", "config.yaml"), nil
}

// Load reads the configuration from the specified file path
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// Track token source from file
	if cfg.Token != "" {
		cfg.tokenSource = TokenSourceFile
	}

	// Check for environment variable token (takes precedence)
	if envToken := os.Getenv(TokenEnvVar); envToken != "" {
		cfg.Token = envToken
		cfg.tokenSource = TokenSourceEnv
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// LoadDefault loads the configuration from the default path
func LoadDefault() (*Config, error) {
	path, err := DefaultConfigPath()
	if err != nil {
		return nil, err
	}
	return Load(path)
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if c.URL == "" {
		return fmt.Errorf("url is required")
	}
	if err := validateURL(c.URL); err != nil {
		return err
	}
	if c.Token == "" {
		return fmt.Errorf("token is required (set %s env var or add to config file)", TokenEnvVar)
	}
	if c.RefreshInterval < 0 {
		return fmt.Errorf("refresh_interval must be >= 0")
	}
	return nil
}

// validateURL checks if the URL is valid and has an acceptable scheme
func validateURL(rawURL string) error {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL: %w", err)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("URL scheme must be http or https, got: %s", parsed.Scheme)
	}
	if parsed.Host == "" {
		return fmt.Errorf("URL must have a host")
	}
	return nil
}

// TokenSource returns where the token was loaded from
func (c *Config) TokenSourceType() TokenSource {
	return c.tokenSource
}

// IsTokenFromEnv returns true if the token was loaded from environment variable
func (c *Config) IsTokenFromEnv() bool {
	return c.tokenSource == TokenSourceEnv
}

// Save writes the configuration to the specified file path
func (c *Config) Save(path string) error {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Create a copy for saving - don't save token if it came from env var
	saveConfig := &Config{
		URL:             c.URL,
		RefreshInterval: c.RefreshInterval,
	}
	if c.tokenSource != TokenSourceEnv {
		saveConfig.Token = c.Token
	}

	data, err := yaml.Marshal(saveConfig)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// Exists checks if a config file exists at the given path
func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// ExistsDefault checks if a config file exists at the default path
func ExistsDefault() bool {
	path, err := DefaultConfigPath()
	if err != nil {
		return false
	}
	return Exists(path)
}

// Default returns a Config with default values
func Default() *Config {
	return &Config{
		URL:             "http://homeassistant.local:8123",
		Token:           "",
		RefreshInterval: 5,
	}
}
