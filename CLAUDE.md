# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

`gwtxai` (Git Worktree AI) is a Go CLI application for managing Git worktrees. It provides a user-friendly interface to the `git worktree` feature, combining go-git for repository access with native git commands for worktree operations.

## Commands

### Build
```bash
go build -o gwtxai
```

### Run
```bash
# List all worktrees
./gwtxai list

# Add a new worktree
./gwtxai add <path> <branch>

# Remove a worktree
./gwtxai remove <path>

# Prune deleted worktrees
./gwtxai prune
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
  - `cli.go`: CLI commands (list, add, remove, prune)
- `internal/git/`: Git integration layer
  - `repository.go`: Repository wrapper using go-git for repository operations
  - `worktree.go`: Worktree manager using native git commands via `os/exec`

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

### Why Hybrid Approach?
- go-git excels at repository-level operations (clone, open, read refs)
- Git worktree feature is not exposed in go-git's API
- Using native git commands for worktrees is reliable and well-tested
- Hybrid approach provides best of both worlds

## Code Style

### Indentation
- Go files (*.go, go.mod, go.sum): tabs with width 4
- Other files: 2 spaces
- Always insert final newline and trim trailing whitespace
