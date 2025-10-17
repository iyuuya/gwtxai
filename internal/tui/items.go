package tui

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

// worktreeItem represents a worktree in the list
type worktreeItem struct {
	path   string
	branch string
	hash   string
	isMain bool
}

func (i worktreeItem) Title() string {
	title := i.path
	if i.isMain {
		title += " (main)"
	}
	return title
}

func (i worktreeItem) Description() string {
	desc := ""
	if i.branch != "" {
		desc += fmt.Sprintf("Branch: %s • ", i.branch)
	}
	if len(i.hash) >= 8 {
		desc += fmt.Sprintf("Commit: %s", i.hash[:8])
	}
	return desc
}

func (i worktreeItem) FilterValue() string {
	return i.path
}

// branchItem represents a branch without an associated worktree
type branchItem struct {
	name string
}

func (i branchItem) Title() string {
	return i.name
}

func (i branchItem) Description() string {
	return ""
}

func (i branchItem) FilterValue() string {
	return i.name
}

// tmuxItem represents a tmux session in the list
type tmuxItem struct {
	name     string
	path     string
	windows  int
	attached bool
}

func (i tmuxItem) Title() string {
	title := i.name
	if i.attached {
		attachedStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("10"))
		title += attachedStyle.Render(" ●")
	}
	return title
}

func (i tmuxItem) Description() string {
	return fmt.Sprintf("Path: %s • Windows: %d", i.path, i.windows)
}

func (i tmuxItem) FilterValue() string {
	return i.name
}
