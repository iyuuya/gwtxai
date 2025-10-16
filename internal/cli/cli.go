package cli

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/iyuuya/gwtxai/internal/config"
	"github.com/iyuuya/gwtxai/internal/git"
	"github.com/iyuuya/gwtxai/internal/tmux"
	"github.com/iyuuya/gwtxai/internal/tui"
)

// CLI handles command-line interface operations
type CLI struct {
	repo   *git.Repository
	wm     *git.WorktreeManager
	tm     *tmux.Manager
	config *config.Config
}

// New creates a new CLI instance
func New() (*CLI, error) {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("failed to load config: %w", err)
	}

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
		repo:   repo,
		wm:     git.NewWorktreeManager(repo),
		tm:     tmux.NewManager(),
		config: cfg,
	}, nil
}

// Run executes the CLI with the given arguments
func (c *CLI) Run(args []string) error {
	if len(args) < 1 {
		// No arguments - launch TUI
		return c.runTUI()
	}

	command := args[0]
	switch command {
	case "help", "-h", "--help":
		return c.showUsage()
	case "tui":
		return c.runTUI()
	case "list":
		return c.listWorktrees()
	case "add":
		if len(args) < 3 {
			return fmt.Errorf("usage: gwtxai add <path> <branch> [--tmux]")
		}
		withTmux := len(args) > 3 && args[3] == "--tmux"
		return c.addWorktree(args[1], args[2], withTmux)
	case "remove":
		if len(args) < 2 {
			return fmt.Errorf("usage: gwtxai remove <name>")
		}
		return c.removeWorktree(args[1])
	case "prune":
		return c.pruneWorktrees()
	case "tmux":
		return c.handleTmuxCommand(args[1:])
	default:
		return fmt.Errorf("unknown command: %s", command)
	}
}

func (c *CLI) runTUI() error {
	m := tui.New(c.wm, c.tm, c.config)
	p := tea.NewProgram(m, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("failed to run TUI: %w", err)
	}

	return nil
}

func (c *CLI) showUsage() error {
	fmt.Println("gwtxai - Git Worktree Manager with Tmux Integration")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  gwtxai                             Launch interactive TUI (default)")
	fmt.Println("  gwtxai tui                         Launch interactive TUI")
	fmt.Println("  gwtxai list                        List all worktrees")
	fmt.Println("  gwtxai add <path> <branch> [--tmux] Add a new worktree (optionally with tmux session)")
	fmt.Println("  gwtxai remove <name>               Remove a worktree")
	fmt.Println("  gwtxai prune                       Prune deleted worktrees")
	fmt.Println()
	fmt.Println("Tmux commands:")
	fmt.Println("  gwtxai tmux list                   List all tmux sessions")
	fmt.Println("  gwtxai tmux attach <worktree>      Attach to tmux session for worktree")
	fmt.Println("  gwtxai tmux create <worktree>      Create tmux session for existing worktree")
	fmt.Println("  gwtxai tmux kill <worktree>        Kill tmux session for worktree")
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

func (c *CLI) addWorktree(path, branch string, withTmux bool) error {
	fmt.Printf("Creating worktree at %s for branch %s...\n", path, branch)

	// Use config for auto-create branch setting
	err := c.wm.Add(path, branch, c.config.Worktree.AutoCreateBranch)
	if err != nil {
		return fmt.Errorf("failed to add worktree: %w", err)
	}

	fmt.Printf("Worktree created successfully at %s\n", path)

	// Create tmux session if requested via flag or config
	shouldCreateTmux := withTmux || c.config.Tmux.AutoCreate
	if shouldCreateTmux {
		if !c.tm.IsTmuxAvailable() {
			fmt.Println("Warning: tmux is not available, skipping session creation")
			return nil
		}

		absPath, err := filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("failed to get absolute path: %w", err)
		}

		sessionName := c.tm.GenerateSessionName(absPath)

		// Check if session already exists
		exists, err := c.tm.SessionExists(sessionName)
		if err != nil {
			return fmt.Errorf("failed to check session: %w", err)
		}

		if exists {
			fmt.Printf("Tmux session '%s' already exists\n", sessionName)
		} else {
			fmt.Printf("Creating tmux session '%s'...\n", sessionName)
			// Use config for detach setting
			if err := c.tm.CreateSession(sessionName, absPath, c.config.Tmux.DetachOnCreate); err != nil {
				return fmt.Errorf("failed to create tmux session: %w", err)
			}
			fmt.Printf("Tmux session created. Attach with: tmux attach -t %s\n", sessionName)
		}
	}

	return nil
}

func (c *CLI) removeWorktree(name string) error {
	fmt.Printf("Removing worktree %s...\n", name)

	// Use config to determine if branch should also be deleted
	deleteBranch := c.config.Worktree.DeleteBranchWithWorktree
	err := c.wm.Remove(name, false, deleteBranch)
	if err != nil {
		return fmt.Errorf("failed to remove worktree: %w", err)
	}

	if deleteBranch {
		fmt.Println("Worktree and associated branch removed successfully")
	} else {
		fmt.Println("Worktree removed successfully")
	}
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

func (c *CLI) handleTmuxCommand(args []string) error {
	if !c.tm.IsTmuxAvailable() {
		return fmt.Errorf("tmux is not installed or not available")
	}

	if len(args) < 1 {
		return fmt.Errorf("usage: gwtxai tmux <list|attach|create|kill> [args...]")
	}

	subcommand := args[0]
	switch subcommand {
	case "list":
		return c.listTmuxSessions()
	case "attach":
		if len(args) < 2 {
			return fmt.Errorf("usage: gwtxai tmux attach <worktree-path>")
		}
		return c.attachTmuxSession(args[1])
	case "create":
		if len(args) < 2 {
			return fmt.Errorf("usage: gwtxai tmux create <worktree-path>")
		}
		return c.createTmuxSession(args[1])
	case "kill":
		if len(args) < 2 {
			return fmt.Errorf("usage: gwtxai tmux kill <worktree-path>")
		}
		return c.killTmuxSession(args[1])
	default:
		return fmt.Errorf("unknown tmux subcommand: %s", subcommand)
	}
}

func (c *CLI) listTmuxSessions() error {
	sessions, err := c.tm.ListSessions()
	if err != nil {
		return fmt.Errorf("failed to list tmux sessions: %w", err)
	}

	if len(sessions) == 0 {
		fmt.Println("No tmux sessions found")
		return nil
	}

	fmt.Printf("Found %d tmux session(s):\n", len(sessions))
	for _, session := range sessions {
		attached := ""
		if session.Attached {
			attached = " (attached)"
		}
		fmt.Printf("  %s%s\n", session.Name, attached)
		fmt.Printf("    Path: %s\n", session.Path)
		fmt.Printf("    Windows: %d\n", session.Windows)
	}

	return nil
}

func (c *CLI) attachTmuxSession(worktreePath string) error {
	absPath, err := filepath.Abs(worktreePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	sessionName := c.tm.GenerateSessionName(absPath)

	exists, err := c.tm.SessionExists(sessionName)
	if err != nil {
		return fmt.Errorf("failed to check session: %w", err)
	}

	if !exists {
		return fmt.Errorf("tmux session '%s' does not exist. Create it with: gwtxai tmux create %s", sessionName, worktreePath)
	}

	fmt.Printf("Attaching to tmux session '%s'...\n", sessionName)

	// Check if we're inside tmux
	if c.tm.IsInsideTmux() {
		return c.tm.SwitchSession(sessionName)
	}

	return c.tm.AttachSession(sessionName)
}

func (c *CLI) createTmuxSession(worktreePath string) error {
	absPath, err := filepath.Abs(worktreePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Verify the worktree exists
	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		return fmt.Errorf("worktree does not exist at %s", absPath)
	}

	sessionName := c.tm.GenerateSessionName(absPath)

	exists, err := c.tm.SessionExists(sessionName)
	if err != nil {
		return fmt.Errorf("failed to check session: %w", err)
	}

	if exists {
		return fmt.Errorf("tmux session '%s' already exists", sessionName)
	}

	fmt.Printf("Creating tmux session '%s' for worktree at %s...\n", sessionName, absPath)

	// Use config for detach setting
	if err := c.tm.CreateSession(sessionName, absPath, c.config.Tmux.DetachOnCreate); err != nil {
		return fmt.Errorf("failed to create tmux session: %w", err)
	}

	fmt.Printf("Tmux session created. Attach with: tmux attach -t %s\n", sessionName)
	return nil
}

func (c *CLI) killTmuxSession(worktreePath string) error {
	absPath, err := filepath.Abs(worktreePath)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	sessionName := c.tm.GenerateSessionName(absPath)

	exists, err := c.tm.SessionExists(sessionName)
	if err != nil {
		return fmt.Errorf("failed to check session: %w", err)
	}

	if !exists {
		return fmt.Errorf("tmux session '%s' does not exist", sessionName)
	}

	fmt.Printf("Killing tmux session '%s'...\n", sessionName)

	if err := c.tm.KillSession(sessionName); err != nil {
		return fmt.Errorf("failed to kill tmux session: %w", err)
	}

	fmt.Println("Tmux session killed successfully")
	return nil
}
