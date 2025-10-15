package git

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// WorktreeManager provides high-level worktree management operations
// Uses native git commands for worktree management since go-git doesn't support worktrees directly
type WorktreeManager struct {
	repo *Repository
}

// NewWorktreeManager creates a new worktree manager for the given repository
func NewWorktreeManager(repo *Repository) *WorktreeManager {
	return &WorktreeManager{
		repo: repo,
	}
}

// WorktreeInfo contains information about a worktree
type WorktreeInfo struct {
	Path   string
	Branch string
	Hash   string
	IsMain bool
}

// List returns all worktrees in the repository
func (wm *WorktreeManager) List() ([]*WorktreeInfo, error) {
	cmd := exec.Command("git", "worktree", "list", "--porcelain")
	cmd.Dir = wm.repo.path

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list worktrees: %w", err)
	}

	return parseWorktreeList(output), nil
}

// Add creates a new worktree at the specified path for the given branch
func (wm *WorktreeManager) Add(path, branch string, createBranch bool) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	// Check if path already exists
	if _, err := os.Stat(absPath); err == nil {
		return fmt.Errorf("path already exists: %s", absPath)
	}

	args := []string{"worktree", "add"}
	if createBranch {
		args = append(args, "-b", branch)
	}
	args = append(args, absPath)
	if !createBranch {
		args = append(args, branch)
	}

	cmd := exec.Command("git", args...)
	cmd.Dir = wm.repo.path

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to create worktree: %w\n%s", err, output)
	}

	return nil
}

// Remove removes a worktree by path
func (wm *WorktreeManager) Remove(path string, force bool) error {
	args := []string{"worktree", "remove"}
	if force {
		args = append(args, "--force")
	}
	args = append(args, path)

	cmd := exec.Command("git", args...)
	cmd.Dir = wm.repo.path

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to remove worktree: %w\n%s", err, output)
	}

	return nil
}

// Prune removes worktree information for deleted directories
func (wm *WorktreeManager) Prune() error {
	cmd := exec.Command("git", "worktree", "prune")
	cmd.Dir = wm.repo.path

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to prune worktrees: %w\n%s", err, output)
	}

	return nil
}

// parseWorktreeList parses the output of 'git worktree list --porcelain'
func parseWorktreeList(output []byte) []*WorktreeInfo {
	var worktrees []*WorktreeInfo
	var current *WorktreeInfo

	scanner := bufio.NewScanner(bytes.NewReader(output))
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			if current != nil {
				worktrees = append(worktrees, current)
				current = nil
			}
			continue
		}

		parts := strings.SplitN(line, " ", 2)
		if len(parts) < 2 {
			continue
		}

		key, value := parts[0], parts[1]

		switch key {
		case "worktree":
			current = &WorktreeInfo{
				Path: value,
			}
		case "HEAD":
			if current != nil {
				current.Hash = value
			}
		case "branch":
			if current != nil {
				// Branch comes as refs/heads/branch-name
				current.Branch = strings.TrimPrefix(value, "refs/heads/")
			}
		case "bare":
			if current != nil {
				current.IsMain = false
			}
		}
	}

	// Don't forget the last worktree if there's no trailing empty line
	if current != nil {
		worktrees = append(worktrees, current)
	}

	// Mark the first worktree as main (it's the repository itself)
	if len(worktrees) > 0 {
		worktrees[0].IsMain = true
	}

	return worktrees
}
