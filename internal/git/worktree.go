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

	if createBranch && branch != "" {
		branchRef := fmt.Sprintf("refs/heads/%s", branch)
		checkCmd := exec.Command("git", "rev-parse", "--verify", "--quiet", branchRef)
		checkCmd.Dir = wm.repo.path
		if err := checkCmd.Run(); err == nil {
			// Branch already exists; reuse it instead of creating a new one
			createBranch = false
		} else {
			// If the command failed for reasons other than "not found", surface the error
			if _, ok := err.(*exec.ExitError); !ok {
				return fmt.Errorf("failed to check branch existence: %w", err)
			}
		}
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

// ListAvailableBranches returns local branches that do not currently have an associated worktree
func (wm *WorktreeManager) ListAvailableBranches() ([]string, error) {
	worktrees, err := wm.List()
	if err != nil {
		return nil, fmt.Errorf("failed to list worktrees: %w", err)
	}

	inUse := make(map[string]struct{}, len(worktrees))
	for _, wt := range worktrees {
		if wt.Branch != "" {
			inUse[wt.Branch] = struct{}{}
		}
	}

	cmd := exec.Command("git", "for-each-ref", "--format=%(refname:short)", "refs/heads")
	cmd.Dir = wm.repo.path

	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list branches: %w", err)
	}

	scanner := bufio.NewScanner(bytes.NewReader(output))
	var branches []string
	for scanner.Scan() {
		name := strings.TrimSpace(scanner.Text())
		if name == "" {
			continue
		}
		if _, used := inUse[name]; used {
			continue
		}
		branches = append(branches, name)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("failed to parse branch list: %w", err)
	}

	return branches, nil
}

// Remove removes a worktree by path
// If deleteBranch is true, also deletes the associated branch (unless it's a protected branch like main/master)
func (wm *WorktreeManager) Remove(path string, force bool, deleteBranch bool) error {
	// Get branch name before removing worktree
	var branchName string
	if deleteBranch {
		worktrees, err := wm.List()
		if err != nil {
			return fmt.Errorf("failed to list worktrees: %w", err)
		}

		// Find the worktree with matching path
		// Use EvalSymlinks to resolve symlinks (e.g., /tmp -> /private/tmp on macOS)
		absPath, err := filepath.Abs(path)
		if err != nil {
			return fmt.Errorf("failed to get absolute path: %w", err)
		}
		realPath, err := filepath.EvalSymlinks(absPath)
		if err != nil {
			// If EvalSymlinks fails (e.g., path doesn't exist), use absPath
			realPath = absPath
		}

		for _, wt := range worktrees {
			wtAbsPath, err := filepath.Abs(wt.Path)
			if err != nil {
				continue
			}
			wtRealPath, err := filepath.EvalSymlinks(wtAbsPath)
			if err != nil {
				// If EvalSymlinks fails, use wtAbsPath
				wtRealPath = wtAbsPath
			}
			if wtRealPath == realPath && wt.Branch != "" {
				branchName = wt.Branch
				break
			}
		}
	}

	// Remove worktree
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

	// Delete branch if requested and it's not a protected branch
	if deleteBranch && branchName != "" {
		if err := wm.deleteBranchIfSafe(branchName); err != nil {
			// Log the error but don't fail the operation since worktree was already removed
			fmt.Fprintf(os.Stderr, "Warning: failed to delete branch %s: %v\n", branchName, err)
		}
	}

	return nil
}

// deleteBranchIfSafe deletes a branch if it's not a protected branch
func (wm *WorktreeManager) deleteBranchIfSafe(branchName string) error {
	// Don't delete protected branches
	protectedBranches := []string{"main", "master", "develop", "development"}
	for _, protected := range protectedBranches {
		if branchName == protected {
			return fmt.Errorf("cannot delete protected branch: %s", branchName)
		}
	}

	// Try to delete the branch (force delete to handle unmerged branches)
	cmd := exec.Command("git", "branch", "-D", branchName)
	cmd.Dir = wm.repo.path

	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to delete branch: %w\n%s", err, output)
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
