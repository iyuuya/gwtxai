# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`gwtxai` (Git Worktree AI) is a Go CLI application for managing Git worktrees with integrated tmux session management and an interactive TUI powered by Bubble Tea. It provides both command-line and interactive interfaces to the `git worktree` feature, combining go-git for repository access with native git and tmux commands for worktree and session operations.

## Commands

### Build
```bash
go build -o gwtxai
```

### Run
```bash
# Launch interactive TUI (default)
./gwtxai
./gwtxai tui

# List all worktrees
./gwtxai list

# Add a new worktree
./gwtxai add <path> <branch>

# Add a new worktree with tmux session
./gwtxai add <path> <branch> --tmux

# Remove a worktree
./gwtxai remove <path>

# Prune deleted worktrees
./gwtxai prune

# Tmux commands
./gwtxai tmux list
./gwtxai tmux create <worktree-path>
./gwtxai tmux attach <worktree-path>
./gwtxai tmux kill <worktree-path>
```

### Development
```bash
# Run from source
go run main.go list

# Run tests
go test ./...

# Format code
go fmt ./...

# Lint
go vet ./...
```

## Configuration

`gwtxai` supports configuration via a TOML file located at `~/.config/gwtxai/config.toml`.

### Configuration Setup
```bash
# Copy the example configuration file
cp config.example.toml ~/.config/gwtxai/config.toml

# Edit the configuration file
$EDITOR ~/.config/gwtxai/config.toml
```

### Configuration Options

**General Settings** (`[general]`):
- `default_base_path`: Default base path for new worktrees (empty means use current directory)

**Worktree Settings** (`[worktree]`):
- `auto_create_branch`: Automatically create a new branch if it doesn't exist (default: true)
- `default_branch_prefix`: Prefix to use for new branch names (e.g., "feature/")

**Tmux Settings** (`[tmux]`):
- `auto_create`: Automatically create tmux sessions when adding new worktrees (default: false)
- `shell`: Shell to use in tmux sessions (empty means use default shell)
- `detach_on_create`: Create sessions in detached mode (default: true)

**TUI Settings** (`[tui]`):
- `default_view`: Default view to show in the TUI - "worktrees" or "tmux" (default: "worktrees")

### Configuration Behavior
- If no config file exists, the application uses sensible defaults
- Config values override defaults but can be overridden by command-line flags
- The `--tmux` flag on `add` command takes precedence over `auto_create` config

## Code Architecture

### Package Structure

- `main.go`: Entry point using the `main()` → `realMain()` pattern for clean exit code handling
- `internal/cli/`: Command-line interface implementation
  - `cli.go`: CLI commands (list, add, remove, prune, tmux, tui) with config integration
- `internal/config/`: Configuration management
  - `config.go`: Config loading/saving with TOML support, defaults, and XDG config directory
- `internal/git/`: Git integration layer
  - `repository.go`: Repository wrapper using go-git for repository operations
  - `worktree.go`: Worktree manager using native git commands via `os/exec`
- `internal/tmux/`: Tmux integration layer
  - `tmux.go`: Tmux session manager using native tmux commands via `os/exec`
- `internal/tui/`: Interactive TUI powered by Bubble Tea
  - `model.go`: Main TUI model with Bubble Tea update loop
  - `items.go`: List item definitions for worktrees and tmux sessions

### Entry Point Pattern
The application uses a `main()` → `realMain()` pattern (main.go:10-32):
- `main()` calls `realMain()` and passes its return value to `os.Exit()`
- `realMain()` initializes the CLI and runs commands, returning exit codes
- Exit codes: `exitOK = 0`, `exitErr = 1`

### Git Integration Strategy

**Repository Operations** (internal/git/repository.go):
- Uses `go-git` library for repository access and metadata
- Provides `OpenRepository()` and `CloneRepository()` functions
- Wraps go-git's `*git.Repository` for higher-level operations

**Worktree Operations** (internal/git/worktree.go):
- Uses native `git worktree` commands via `os/exec`
- Parses porcelain output from `git worktree list --porcelain`
- Necessary because go-git v5 doesn't provide worktree management APIs

**Tmux Operations** (internal/tmux/tmux.go):
- Uses native `tmux` commands via `os/exec`
- Manages sessions, windows, and client operations
- Automatically detects if running inside tmux to choose appropriate commands
- Generates session names from worktree paths

**TUI Implementation** (internal/tui/):
- Built with Bubble Tea (github.com/charmbracelet/bubbletea)
- Uses Bubble Tea's Model-Update-View architecture
- List components from Bubbles library for worktree/tmux session display
- Lipgloss for terminal styling
- Supports keyboard navigation and interactive commands
- Launches by default when no CLI arguments provided

**Configuration System** (internal/config/config.go):
- Uses TOML format for human-readable configuration (github.com/BurntSushi/toml)
- Follows XDG Base Directory specification (~/.config/gwtxai/config.toml)
- Implements graceful fallback: config file → defaults → command-line flags
- Loads config at CLI initialization, making it available throughout the application
- Supports both general and feature-specific settings (worktree, tmux, tui)
- Automatically creates config directory structure when saving config

### Why Hybrid Approach?
- go-git excels at repository-level operations (clone, open, read refs)
- Git worktree feature is not exposed in go-git's API
- Tmux has no Go library, so native commands are the standard approach
- Bubble Tea provides excellent TUI framework with minimal dependencies
- Using native commands for worktrees and tmux is reliable and well-tested
- Hybrid approach provides best of both worlds: Go integration + native reliability

## Code Style

### Indentation
- Go files (*.go, go.mod, go.sum): tabs with width 4
- Other files: 2 spaces
- Always insert final newline and trim trailing whitespace
