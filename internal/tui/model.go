package tui

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/iyuuya/gwtxai/internal/config"
	"github.com/iyuuya/gwtxai/internal/git"
	"github.com/iyuuya/gwtxai/internal/tmux"
)

// ViewMode represents the current view in the TUI
type ViewMode int

const (
	ViewWorktrees ViewMode = iota
	ViewTmux
	ViewCreateWorktree
)

// Model represents the main TUI model
type Model struct {
	worktreeManager *git.WorktreeManager
	tmuxManager     *tmux.Manager
	config          *config.Config
	mode            ViewMode
	worktreeList    list.Model
	tmuxList        list.Model
	branchInput     textinput.Model
	width           int
	height          int
	keyMap          keyMap
	err             error
}

// keyMap defines key bindings
type keyMap struct {
	Up     key.Binding
	Down   key.Binding
	Enter  key.Binding
	Tab    key.Binding
	Delete key.Binding
	Create key.Binding
	Attach key.Binding
	Quit   key.Binding
	Help   key.Binding
}

var defaultKeyMap = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "switch view"),
	),
	Delete: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "delete"),
	),
	Create: key.NewBinding(
		key.WithKeys("c"),
		key.WithHelp("c", "create"),
	),
	Attach: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "attach"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
}

// New creates a new TUI model
func New(wm *git.WorktreeManager, tm *tmux.Manager, cfg *config.Config) Model {
	// Create worktree list
	worktreeList := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	worktreeList.Title = "Worktrees"
	worktreeList.SetShowStatusBar(false)
	worktreeList.SetFilteringEnabled(false)

	// Create tmux list
	tmuxList := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	tmuxList.Title = "Tmux Sessions"
	tmuxList.SetShowStatusBar(false)
	tmuxList.SetFilteringEnabled(false)

	// Create text input for branch name
	ti := textinput.New()
	ti.Placeholder = "feature/my-branch"
	ti.Focus()
	ti.CharLimit = 100
	ti.Width = 50

	return Model{
		worktreeManager: wm,
		tmuxManager:     tm,
		config:          cfg,
		mode:            ViewWorktrees,
		worktreeList:    worktreeList,
		tmuxList:        tmuxList,
		branchInput:     ti,
		keyMap:          defaultKeyMap,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.loadWorktrees,
		m.loadTmuxSessions,
	)
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle create worktree mode separately
		if m.mode == ViewCreateWorktree {
			switch msg.Type {
			case tea.KeyEsc, tea.KeyCtrlC:
				// Cancel creation and return to worktree list
				m.mode = ViewWorktrees
				m.branchInput.SetValue("")
				m.err = nil
				return m, nil
			case tea.KeyEnter:
				// Create worktree
				return m, m.handleCreateWorktree()
			default:
				// Update text input
				var cmd tea.Cmd
				m.branchInput, cmd = m.branchInput.Update(msg)
				return m, cmd
			}
		}

		// Normal mode key handling
		switch {
		case key.Matches(msg, m.keyMap.Quit):
			return m, tea.Quit

		case key.Matches(msg, m.keyMap.Tab):
			// Switch between views
			if m.mode == ViewWorktrees {
				m.mode = ViewTmux
			} else {
				m.mode = ViewWorktrees
			}
			return m, nil

		case key.Matches(msg, m.keyMap.Enter):
			return m, m.handleEnter()

		case key.Matches(msg, m.keyMap.Create):
			// Enter create mode
			if m.mode == ViewWorktrees {
				m.mode = ViewCreateWorktree
				m.branchInput.SetValue("")
				m.branchInput.Focus()
				m.err = nil
				return m, nil
			}

		case key.Matches(msg, m.keyMap.Delete):
			return m, m.handleDelete()

		case key.Matches(msg, m.keyMap.Attach):
			if m.mode == ViewTmux {
				return m, m.handleAttach()
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.worktreeList.SetSize(msg.Width, msg.Height-4)
		m.tmuxList.SetSize(msg.Width, msg.Height-4)
		return m, nil

	case worktreesLoadedMsg:
		m.worktreeList.SetItems(msg.items)
		return m, nil

	case tmuxSessionsLoadedMsg:
		m.tmuxList.SetItems(msg.items)
		return m, nil

	case errMsg:
		m.err = msg.err
		return m, nil

	case reloadMsg:
		// Reload both worktrees and tmux sessions after returning from tmux
		return m, tea.Batch(m.loadWorktrees, m.loadTmuxSessions)

	case worktreeCreatedMsg:
		// Worktree created, now attach to tmux session
		m.mode = ViewWorktrees
		return m, m.attachToWorktree(msg.path)
	}

	// Update the appropriate list
	var cmd tea.Cmd
	if m.mode == ViewWorktrees {
		m.worktreeList, cmd = m.worktreeList.Update(msg)
	} else {
		m.tmuxList, cmd = m.tmuxList.Update(msg)
	}

	return m, cmd
}

// View renders the model
func (m Model) View() string {
	if m.err != nil {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("9")).
			Render(fmt.Sprintf("Error: %v\n\nPress q to quit", m.err))
	}

	var content string
	if m.mode == ViewCreateWorktree {
		// Create worktree view
		titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("6"))
		title := titleStyle.Render("Create New Worktree\n\n")

		label := "Branch name: "
		input := m.branchInput.View()

		helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
		help := helpStyle.Render("\nenter: create • esc: cancel")

		return title + label + input + help
	} else if m.mode == ViewWorktrees {
		content = m.worktreeList.View()
	} else {
		content = m.tmuxList.View()
	}

	// Help text
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	help := helpStyle.Render("\nenter: start session • c: create • tab: switch view • d: delete • a: attach (tmux) • q: quit")

	return content + help
}

// Message types
type worktreesLoadedMsg struct {
	items []list.Item
}

type tmuxSessionsLoadedMsg struct {
	items []list.Item
}

type errMsg struct {
	err error
}

type reloadMsg struct{}

// Commands
func (m Model) loadWorktrees() tea.Msg {
	worktrees, err := m.worktreeManager.List()
	if err != nil {
		return errMsg{err}
	}

	items := make([]list.Item, len(worktrees))
	for i, wt := range worktrees {
		items[i] = worktreeItem{
			path:   wt.Path,
			branch: wt.Branch,
			hash:   wt.Hash,
			isMain: wt.IsMain,
		}
	}

	return worktreesLoadedMsg{items}
}

func (m Model) loadTmuxSessions() tea.Msg {
	if !m.tmuxManager.IsTmuxAvailable() {
		return nil
	}

	sessions, err := m.tmuxManager.ListSessions()
	if err != nil {
		return errMsg{err}
	}

	items := make([]list.Item, len(sessions))
	for i, s := range sessions {
		items[i] = tmuxItem{
			name:     s.Name,
			path:     s.Path,
			windows:  s.Windows,
			attached: s.Attached,
		}
	}

	return tmuxSessionsLoadedMsg{items}
}

func (m Model) handleDelete() tea.Cmd {
	if m.mode == ViewWorktrees {
		selected := m.worktreeList.SelectedItem()
		if selected != nil {
			if item, ok := selected.(worktreeItem); ok {
				if item.isMain {
					return func() tea.Msg {
						return errMsg{fmt.Errorf("cannot delete main worktree")}
					}
				}
				// Delete worktree
				return func() tea.Msg {
					if err := m.worktreeManager.Remove(item.path, false); err != nil {
						return errMsg{err}
					}
					return m.loadWorktrees()
				}
			}
		}
	} else if m.mode == ViewTmux {
		selected := m.tmuxList.SelectedItem()
		if selected != nil {
			if item, ok := selected.(tmuxItem); ok {
				// Kill tmux session
				return func() tea.Msg {
					if err := m.tmuxManager.KillSession(item.name); err != nil {
						return errMsg{err}
					}
					return m.loadTmuxSessions()
				}
			}
		}
	}
	return nil
}

func (m Model) handleEnter() tea.Cmd {
	if m.mode == ViewWorktrees {
		// Handle worktree selection - create/attach tmux session
		selected := m.worktreeList.SelectedItem()
		if selected == nil {
			return nil
		}

		item, ok := selected.(worktreeItem)
		if !ok {
			return nil
		}

		// Check if tmux is available
		if !m.tmuxManager.IsTmuxAvailable() {
			return func() tea.Msg {
				return errMsg{fmt.Errorf("tmux is not available")}
			}
		}

		// Get absolute path
		absPath, err := filepath.Abs(item.path)
		if err != nil {
			return func() tea.Msg {
				return errMsg{fmt.Errorf("failed to get absolute path: %w", err)}
			}
		}

		// Generate session name
		sessionName := m.tmuxManager.GenerateSessionName(absPath)

		// Check if session exists
		exists, err := m.tmuxManager.SessionExists(sessionName)
		if err != nil {
			return func() tea.Msg {
				return errMsg{fmt.Errorf("failed to check session: %w", err)}
			}
		}

		// Create session if it doesn't exist
		if !exists {
			if err := m.tmuxManager.CreateSession(sessionName, absPath, true); err != nil {
				return func() tea.Msg {
					return errMsg{fmt.Errorf("failed to create session: %w", err)}
				}
			}
		}

		// Attach to session using tea.ExecProcess
		c := exec.Command("tmux", "attach-session", "-t", sessionName)
		return tea.ExecProcess(c, func(err error) tea.Msg {
			if err != nil {
				return errMsg{fmt.Errorf("failed to attach to session: %w", err)}
			}
			// Return reload message to refresh lists
			return reloadMsg{}
		})
	} else if m.mode == ViewTmux {
		// For tmux view, same as attach
		return m.handleAttach()
	}
	return nil
}

func (m Model) handleAttach() tea.Cmd {
	selected := m.tmuxList.SelectedItem()
	if selected == nil {
		return nil
	}

	item, ok := selected.(tmuxItem)
	if !ok {
		return nil
	}

	c := exec.Command("tmux", "attach-session", "-t", item.name)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		if err != nil {
			return errMsg{fmt.Errorf("failed to attach to session: %w", err)}
		}
		// Return reload message to refresh lists
		return reloadMsg{}
	})
}

type worktreeCreatedMsg struct {
	path string
}

func (m Model) handleCreateWorktree() tea.Cmd {
	branchName := strings.TrimSpace(m.branchInput.Value())
	if branchName == "" {
		return func() tea.Msg {
			return errMsg{fmt.Errorf("branch name cannot be empty")}
		}
	}

	// Generate worktree path using config
	worktreePath, err := m.generateWorktreePath(branchName)
	if err != nil {
		return func() tea.Msg {
			return errMsg{fmt.Errorf("failed to generate path: %w", err)}
		}
	}

	// Create worktree in background
	return func() tea.Msg {
		if err := m.worktreeManager.Add(worktreePath, branchName, m.config.Worktree.AutoCreateBranch); err != nil {
			return errMsg{fmt.Errorf("failed to create worktree: %w", err)}
		}
		return worktreeCreatedMsg{path: worktreePath}
	}
}

func (m Model) attachToWorktree(worktreePath string) tea.Cmd {
	// Check if tmux is available
	if !m.tmuxManager.IsTmuxAvailable() {
		return tea.Batch(m.loadWorktrees, m.loadTmuxSessions)
	}

	// Get absolute path
	absPath, err := filepath.Abs(worktreePath)
	if err != nil {
		return func() tea.Msg {
			return errMsg{fmt.Errorf("failed to get absolute path: %w", err)}
		}
	}

	// Generate session name
	sessionName := m.tmuxManager.GenerateSessionName(absPath)

	// Create tmux session
	if err := m.tmuxManager.CreateSession(sessionName, absPath, true); err != nil {
		return func() tea.Msg {
			return errMsg{fmt.Errorf("failed to create tmux session: %w", err)}
		}
	}

	// Attach to session using tea.ExecProcess
	c := exec.Command("tmux", "attach-session", "-t", sessionName)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		if err != nil {
			return errMsg{fmt.Errorf("failed to attach to session: %w", err)}
		}
		// Return reload message to refresh lists
		return reloadMsg{}
	})
}

// generateWorktreePath generates the worktree path based on config settings
func (m Model) generateWorktreePath(branchName string) (string, error) {
	// Get base path
	basePath := m.config.Worktree.BasePath
	if basePath == "" {
		// Use parent of current repo
		cwd, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("failed to get current directory: %w", err)
		}
		basePath = filepath.Dir(cwd)
	}

	// Expand home directory if present
	if strings.HasPrefix(basePath, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("failed to get home directory: %w", err)
		}
		basePath = filepath.Join(home, basePath[2:])
	}

	// Get directory format
	format := m.config.Worktree.DirectoryFormat
	if format == "" {
		format = "{branch}"
	}

	// Sanitize branch name for filesystem (replace slashes with dashes)
	sanitizedBranch := strings.ReplaceAll(branchName, "/", "-")

	// Replace placeholders
	dirName := format
	dirName = strings.ReplaceAll(dirName, "{branch}", sanitizedBranch)

	// Add timestamp if requested
	if strings.Contains(dirName, "{timestamp}") {
		timestamp := time.Now().Format("20060102-150405")
		dirName = strings.ReplaceAll(dirName, "{timestamp}", timestamp)
	}

	return filepath.Join(basePath, dirName), nil
}
