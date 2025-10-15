# gwtxai - Git Worktree Manager

A command-line tool for managing Git worktrees with a user-friendly interface.

## What is Git Worktree?

Git worktrees allow you to have multiple working directories (checkouts) of the same repository at the same time. This is useful for:

- Working on multiple branches simultaneously
- Running tests on one branch while developing on another
- Reviewing pull requests without stashing your current work
- Maintaining separate environments for different features

## Features

- List all worktrees in a repository
- Create new worktrees for branches
- Remove existing worktrees
- Prune deleted worktrees from git metadata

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
```

This creates a new worktree at `../my-feature` with a new branch called `feature-branch`.

### Remove a worktree

```bash
gwtxai remove /path/to/worktree
```

### Prune deleted worktrees

If you manually delete a worktree directory, use this command to clean up the git metadata:

```bash
gwtxai prune
```

## Architecture

gwtxai uses a hybrid approach:

- **go-git** library for repository operations (opening, cloning, reading refs)
- **Native git commands** for worktree management (since go-git doesn't expose worktree APIs)

This provides the best of both worlds: the power of go-git for Go integration and the reliability of native git commands for worktree operations.

## Requirements

- Go 1.25.2 or later
- Git installed and available in PATH

## License

MIT
