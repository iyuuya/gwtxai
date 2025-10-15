# gwtxai - Git Worktree Manager with Tmux Integration

A command-line tool for managing Git worktrees with seamless tmux session integration and an interactive TUI powered by Bubble Tea.

## What is Git Worktree?

Git worktrees allow you to have multiple working directories (checkouts) of the same repository at the same time. This is useful for:

- Working on multiple branches simultaneously
- Running tests on one branch while developing on another
- Reviewing pull requests without stashing your current work
- Maintaining separate environments for different features

## Features

### Interactive TUI
- Beautiful terminal user interface powered by Bubble Tea
- Switch between worktree and tmux session views with Tab
- Delete worktrees/sessions with a single key press
- Attach to tmux sessions interactively
- Real-time status updates

### Worktree Management
- List all worktrees in a repository
- Create new worktrees for branches
- Remove existing worktrees
- Prune deleted worktrees from git metadata

### Tmux Integration
- Automatically create tmux sessions for new worktrees
- List all tmux sessions
- Attach to or switch between tmux sessions
- Kill tmux sessions associated with worktrees

## Installation

```bash
go install github.com/iyuuya/gwtxai@latest
```

Or build from source:

```bash
git clone https://github.com/iyuuya/gwtxai.git
cd gwtxai
go build -o gwtxai
```

## Usage

### Interactive TUI (Default)

Simply run `gwtxai` without arguments to launch the interactive TUI:

```bash
gwtxai
# or explicitly
gwtxai tui
```

**TUI Key Bindings:**
- `Tab` - Switch between Worktrees and Tmux Sessions views
- `↑/k` - Move up
- `↓/j` - Move down
- `d` - Delete selected worktree or kill selected tmux session
- `a` - Attach to selected tmux session (tmux view only)
- `q` - Quit

### List all worktrees

```bash
gwtxai list
```

Example output:
```
Found 2 worktree(s):
  /path/to/repo (main)
    Branch: main
    Commit: 1e243708
  /path/to/repo-feature
    Branch: feature-branch
    Commit: abc12345
```

### Add a new worktree

```bash
# Create a new worktree with a new branch
gwtxai add ../my-feature feature-branch

# Create a new worktree and automatically create a tmux session
gwtxai add ../my-feature feature-branch --tmux
```

This creates a new worktree at `../my-feature` with a new branch called `feature-branch`. The `--tmux` flag automatically creates a tmux session for the new worktree.

### Remove a worktree

```bash
gwtxai remove /path/to/worktree
```

### Prune deleted worktrees

If you manually delete a worktree directory, use this command to clean up the git metadata:

```bash
gwtxai prune
```

## Tmux Commands

### List tmux sessions

```bash
gwtxai tmux list
```

Example output:
```
Found 2 tmux session(s):
  my-feature (attached)
    Path: /path/to/my-feature
    Windows: 1
  main
    Path: /path/to/repo
    Windows: 3
```

### Create a tmux session for an existing worktree

```bash
gwtxai tmux create /path/to/worktree
```

### Attach to a tmux session

```bash
# Attach to session (from outside tmux)
gwtxai tmux attach /path/to/worktree

# Switch to session (from inside tmux)
gwtxai tmux attach /path/to/worktree
```

The tool automatically detects if you're inside tmux and uses the appropriate command (attach vs switch-client).

### Kill a tmux session

```bash
gwtxai tmux kill /path/to/worktree
```

## Architecture

gwtxai uses a hybrid approach for maximum compatibility and functionality:

- **go-git** library for repository operations (opening, cloning, reading refs)
- **Native git commands** for worktree management (since go-git doesn't expose worktree APIs)
- **Native tmux commands** for session management via `os/exec`

This provides the best of both worlds: the power of go-git for Go integration and the reliability of native commands for worktree and tmux operations.

## Requirements

- Go 1.25.2 or later (for building)
- Git installed and available in PATH
- Tmux installed and available in PATH (optional, for tmux features)

## License

MIT
