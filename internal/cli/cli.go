package cli

import (
	"fmt"
	"os"

	"github.com/iyuuya/gwtxai/internal/git"
)

// CLI handles command-line interface operations
type CLI struct {
	repo *git.Repository
	wm   *git.WorktreeManager
}

// New creates a new CLI instance
func New() (*CLI, error) {
	// Try to open repository in current directory
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("failed to get current directory: %w", err)
	}

	repo, err := git.OpenRepository(cwd)
	if err != nil {
		return nil, fmt.Errorf("not a git repository: %w", err)
	}

	return &CLI{
		repo: repo,
		wm:   git.NewWorktreeManager(repo),
	}, nil
}

// Run executes the CLI with the given arguments
func (c *CLI) Run(args []string) error {
	if len(args) < 1 {
		return c.showUsage()
	}

	command := args[0]
	switch command {
	case "list":
		return c.listWorktrees()
	case "add":
		if len(args) < 3 {
			return fmt.Errorf("usage: gwtxai add <path> <branch>")
		}
		return c.addWorktree(args[1], args[2])
	case "remove":
		if len(args) < 2 {
			return fmt.Errorf("usage: gwtxai remove <name>")
		}
		return c.removeWorktree(args[1])
	case "prune":
		return c.pruneWorktrees()
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
}

func (c *CLI) showUsage() error {
	fmt.Println("gwtxai - Git Worktree Manager")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  gwtxai list                    List all worktrees")
	fmt.Println("  gwtxai add <path> <branch>     Add a new worktree")
	fmt.Println("  gwtxai remove <name>           Remove a worktree")
	fmt.Println("  gwtxai prune                   Prune deleted worktrees")
	return nil
}

func (c *CLI) listWorktrees() error {
	worktrees, err := c.wm.List()
	if err != nil {
		return fmt.Errorf("failed to list worktrees: %w", err)
	}

	if len(worktrees) == 0 {
		fmt.Println("No worktrees found")
		return nil
	}

	fmt.Printf("Found %d worktree(s):\n", len(worktrees))
	for _, wt := range worktrees {
		main := ""
		if wt.IsMain {
			main = " (main)"
		}
		fmt.Printf("  %s%s\n", wt.Path, main)
		if wt.Branch != "" {
			fmt.Printf("    Branch: %s\n", wt.Branch)
		}
		fmt.Printf("    Commit: %s\n", wt.Hash[:8])
	}

	return nil
}

func (c *CLI) addWorktree(path, branch string) error {
	fmt.Printf("Creating worktree at %s for branch %s...\n", path, branch)

	err := c.wm.Add(path, branch, true)
	if err != nil {
		return fmt.Errorf("failed to add worktree: %w", err)
	}

	fmt.Printf("Worktree created successfully at %s\n", path)
	return nil
}

func (c *CLI) removeWorktree(name string) error {
	fmt.Printf("Removing worktree %s...\n", name)

	err := c.wm.Remove(name, false)
	if err != nil {
		return fmt.Errorf("failed to remove worktree: %w", err)
	}

	fmt.Println("Worktree removed successfully")
	return nil
}

func (c *CLI) pruneWorktrees() error {
	fmt.Println("Pruning deleted worktrees...")

	err := c.wm.Prune()
	if err != nil {
		return fmt.Errorf("failed to prune worktrees: %w", err)
	}

	fmt.Println("Pruning completed successfully")
	return nil
}
