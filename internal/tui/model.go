package tui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/iyuuya/gwtxai/internal/git"
	"github.com/iyuuya/gwtxai/internal/tmux"
)

// ViewMode represents the current view in the TUI
type ViewMode int

const (
	ViewWorktrees ViewMode = iota
	ViewTmux
)

// Model represents the main TUI model
type Model struct {
	worktreeManager *git.WorktreeManager
	tmuxManager     *tmux.Manager
	mode            ViewMode
	worktreeList    list.Model
	tmuxList        list.Model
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
func New(wm *git.WorktreeManager, tm *tmux.Manager) Model {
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

	return Model{
		worktreeManager: wm,
		tmuxManager:     tm,
		mode:            ViewWorktrees,
		worktreeList:    worktreeList,
		tmuxList:        tmuxList,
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
	if m.mode == ViewWorktrees {
		content = m.worktreeList.View()
	} else {
		content = m.tmuxList.View()
	}

	// Help text
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	help := helpStyle.Render("\ntab: switch view • d: delete • a: attach (tmux) • q: quit")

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

func (m Model) handleAttach() tea.Cmd {
	selected := m.tmuxList.SelectedItem()
	if selected != nil {
		if item, ok := selected.(tmuxItem); ok {
			return func() tea.Msg {
				if m.tmuxManager.IsInsideTmux() {
					if err := m.tmuxManager.SwitchSession(item.name); err != nil {
						return errMsg{err}
					}
				} else {
					if err := m.tmuxManager.AttachSession(item.name); err != nil {
						return errMsg{err}
					}
				}
				return tea.Quit()
			}
		}
	}
	return nil
}
