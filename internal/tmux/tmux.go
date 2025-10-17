package tmux

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Manager handles tmux session operations
type Manager struct{}

// NewManager creates a new tmux manager
func NewManager() *Manager {
	return &Manager{}
}

// SessionInfo contains information about a tmux session
type SessionInfo struct {
	Name     string
	Windows  int
	Attached bool
	Created  string
	Path     string
}

// IsTmuxAvailable checks if tmux is installed and available
func (m *Manager) IsTmuxAvailable() bool {
	cmd := exec.Command("tmux", "-V")
	return cmd.Run() == nil
}

// IsInsideTmux checks if the current process is running inside tmux
func (m *Manager) IsInsideTmux() bool {
	// Check if $TMUX environment variable is set
	// This is the most reliable way to detect if we're inside tmux
	return os.Getenv("TMUX") != ""
}

// ListSessions returns all tmux sessions
func (m *Manager) ListSessions() ([]*SessionInfo, error) {
	// Format: session_name:num_windows:attached:created:session_path
	cmd := exec.Command("tmux", "list-sessions", "-F", "#{session_name}:#{session_windows}:#{session_attached}:#{session_created}:#{session_path}")

	output, err := cmd.Output()
	if err != nil {
		// If there are no sessions, tmux returns an error
		if exitErr, ok := err.(*exec.ExitError); ok {
			if strings.Contains(string(exitErr.Stderr), "no server running") ||
				strings.Contains(string(exitErr.Stderr), "no sessions") {
				return []*SessionInfo{}, nil
			}
		}
		return nil, fmt.Errorf("failed to list sessions: %w", err)
	}

	return parseSessionList(output), nil
}

// SessionExists checks if a session with the given name exists
func (m *Manager) SessionExists(name string) (bool, error) {
	cmd := exec.Command("tmux", "has-session", "-t", name)
	err := cmd.Run()
	if err != nil {
		if _, ok := err.(*exec.ExitError); ok {
			return false, nil
		}
		return false, fmt.Errorf("failed to check session: %w", err)
	}
	return true, nil
}

// CreateSession creates a new tmux session
func (m *Manager) CreateSession(name, path string, detached bool) error {
	args := []string{"new-session"}
	if detached {
		args = append(args, "-d")
	}
	args = append(args, "-s", name, "-c", path)

	cmd := exec.Command("tmux", args...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to create session: %w\n%s", err, output)
	}

	return nil
}

// AttachSession attaches to an existing tmux session
func (m *Manager) AttachSession(name string) error {
	cmd := exec.Command("tmux", "attach-session", "-t", name)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to attach session: %w\n%s", err, output)
	}

	return nil
}

// SwitchSession switches to another session (when inside tmux)
func (m *Manager) SwitchSession(name string) error {
	cmd := exec.Command("tmux", "switch-client", "-t", name)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to switch session: %w\n%s", err, output)
	}

	return nil
}

// KillSession kills a tmux session
func (m *Manager) KillSession(name string) error {
	cmd := exec.Command("tmux", "kill-session", "-t", name)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to kill session: %w\n%s", err, output)
	}

	return nil
}

// CreateWindow creates a new window in a session
func (m *Manager) CreateWindow(session, name, path string) error {
	args := []string{"new-window", "-t", session, "-n", name, "-c", path}

	cmd := exec.Command("tmux", args...)
	if output, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("failed to create window: %w\n%s", err, output)
	}

	return nil
}

// GenerateSessionName generates a session name from a path
func (m *Manager) GenerateSessionName(path string) string {
	// Get the base directory name
	base := filepath.Base(path)

	// Replace invalid characters for tmux session names
	// tmux session names can contain most characters, but we'll sanitize for safety
	name := strings.ReplaceAll(base, ".", "_")
	name = strings.ReplaceAll(name, " ", "-")

	return name
}

// parseSessionList parses the output of 'tmux list-sessions'
func parseSessionList(output []byte) []*SessionInfo {
	var sessions []*SessionInfo

	lines := bytes.Split(output, []byte("\n"))
	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		parts := strings.Split(string(line), ":")
		if len(parts) < 5 {
			continue
		}

		sessions = append(sessions, &SessionInfo{
			Name:     parts[0],
			Windows:  parseIntOrZero(parts[1]),
			Attached: parts[2] == "1",
			Created:  parts[3],
			Path:     parts[4],
		})
	}

	return sessions
}

// parseIntOrZero parses an integer or returns 0 on error
func parseIntOrZero(s string) int {
	var n int
	fmt.Sscanf(s, "%d", &n)
	return n
}
