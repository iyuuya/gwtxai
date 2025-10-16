package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Config holds the application configuration
type Config struct {
	General  GeneralConfig  `toml:"general"`
	Worktree WorktreeConfig `toml:"worktree"`
	Tmux     TmuxConfig     `toml:"tmux"`
	TUI      TUIConfig      `toml:"tui"`
}

// GeneralConfig holds general application settings
type GeneralConfig struct {
	// DefaultBasePath is the default base path for new worktrees
	DefaultBasePath string `toml:"default_base_path"`
}

// WorktreeConfig holds worktree-specific settings
type WorktreeConfig struct {
	// AutoCreateBranch determines whether to create a new branch if it doesn't exist
	AutoCreateBranch bool `toml:"auto_create_branch"`
	// DefaultBranchPrefix is the prefix to use for new branch names
	DefaultBranchPrefix string `toml:"default_branch_prefix"`
	// BasePath is the base directory where worktrees will be created
	BasePath string `toml:"base_path"`
	// DirectoryFormat is the format for worktree directory names
	// Supported placeholders: {branch}, {timestamp}
	DirectoryFormat string `toml:"directory_format"`
}

// TmuxConfig holds tmux-specific settings
type TmuxConfig struct {
	// AutoCreate determines whether to automatically create tmux sessions for new worktrees
	AutoCreate bool `toml:"auto_create"`
	// Shell is the shell to use in tmux sessions
	Shell string `toml:"shell"`
	// DetachOnCreate determines whether to create sessions in detached mode
	DetachOnCreate bool `toml:"detach_on_create"`
}

// TUIConfig holds TUI-specific settings
type TUIConfig struct {
	// DefaultView is the default view to show in the TUI (worktrees or tmux)
	DefaultView string `toml:"default_view"`
}

// DefaultConfig returns a Config with sensible default values
func DefaultConfig() *Config {
	return &Config{
		General: GeneralConfig{
			DefaultBasePath: "",
		},
		Worktree: WorktreeConfig{
			AutoCreateBranch:    true,
			DefaultBranchPrefix: "",
			BasePath:            "",
			DirectoryFormat:     "{branch}",
		},
		Tmux: TmuxConfig{
			AutoCreate:     false,
			Shell:          "",
			DetachOnCreate: true,
		},
		TUI: TUIConfig{
			DefaultView: "worktrees",
		},
	}
}

// Load loads configuration from the standard config file location
// (~/.config/gwtxai/config.toml) and merges it with default values
func Load() (*Config, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return nil, fmt.Errorf("failed to get config path: %w", err)
	}

	return LoadFrom(configPath)
}

// LoadFrom loads configuration from the specified path
func LoadFrom(path string) (*Config, error) {
	// Start with default config
	cfg := DefaultConfig()

	// Check if config file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// Config file doesn't exist, return default config
		return cfg, nil
	}

	// Read and parse config file
	if _, err := toml.DecodeFile(path, cfg); err != nil {
		return nil, fmt.Errorf("failed to decode config file: %w", err)
	}

	return cfg, nil
}

// Save saves the current configuration to the standard config file location
func (c *Config) Save() error {
	configPath, err := GetConfigPath()
	if err != nil {
		return fmt.Errorf("failed to get config path: %w", err)
	}

	return c.SaveTo(configPath)
}

// SaveTo saves the current configuration to the specified path
func (c *Config) SaveTo(path string) error {
	// Ensure config directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	// Create config file
	f, err := os.Create(path)
	if err != nil {
		return fmt.Errorf("failed to create config file: %w", err)
	}
	defer f.Close()

	// Encode config to TOML
	encoder := toml.NewEncoder(f)
	if err := encoder.Encode(c); err != nil {
		return fmt.Errorf("failed to encode config: %w", err)
	}

	return nil
}

// GetConfigPath returns the standard configuration file path
// (~/.config/gwtxai/config.toml)
func GetConfigPath() (string, error) {
	// Get user's config directory
	configDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("failed to get user config directory: %w", err)
	}

	// Build config path
	return filepath.Join(configDir, "gwtxai", "config.toml"), nil
}
