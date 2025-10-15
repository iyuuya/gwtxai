package git

import (
	"fmt"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// Repository wraps go-git repository with worktree management capabilities
type Repository struct {
	repo *git.Repository
	path string
}

// OpenRepository opens an existing git repository at the given path
func OpenRepository(path string) (*Repository, error) {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open repository: %w", err)
	}

	return &Repository{
		repo: repo,
		path: path,
	}, nil
}

// CloneRepository clones a repository from the given URL to the target path
func CloneRepository(url, path string) (*Repository, error) {
	repo, err := git.PlainClone(path, false, &git.CloneOptions{
		URL:      url,
		Progress: nil,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to clone repository: %w", err)
	}

	return &Repository{
		repo: repo,
		path: path,
	}, nil
}

// GetWorktree returns the main worktree of the repository
func (r *Repository) GetWorktree() (*git.Worktree, error) {
	wt, err := r.repo.Worktree()
	if err != nil {
		return nil, fmt.Errorf("failed to get worktree: %w", err)
	}
	return wt, nil
}

// Head returns the current HEAD reference
func (r *Repository) Head() (*plumbing.Reference, error) {
	ref, err := r.repo.Head()
	if err != nil {
		return nil, fmt.Errorf("failed to get HEAD: %w", err)
	}
	return ref, nil
}

// Path returns the repository path
func (r *Repository) Path() string {
	return r.path
}

// Raw returns the underlying go-git repository
func (r *Repository) Raw() *git.Repository {
	return r.repo
}
