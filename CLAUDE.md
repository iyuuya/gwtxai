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

## Code Architecture

### Package Structure

- `main.go`: Entry point using the `main()` → `realMain()` pattern for clean exit code handling
- `internal/cli/`: Command-line interface implementation
  - `cli.go`: CLI commands (list, add, remove, prune, tmux, tui)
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
