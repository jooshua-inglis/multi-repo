package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Repo represents a git repository
type Repo struct {
	Name   string
	Path   string
	Branch string
	Status string
	Dirty  bool
}

// Manager handles multiple git repositories
type Manager struct {
	Repos []*Repo
}

// NewManager creates a new repository manager
func NewManager() *Manager {
	return &Manager{
		Repos: make([]*Repo, 0),
	}
}

// DiscoverRepos finds all git repositories in the given directory
func (m *Manager) DiscoverRepos(rootPath string) error {
	entries, err := os.ReadDir(rootPath)
	if err != nil {
		return fmt.Errorf("failed to read directory: %w", err)
	}

	m.Repos = make([]*Repo, 0)

	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}

		repoPath := filepath.Join(rootPath, entry.Name())
		gitDir := filepath.Join(repoPath, ".git")

		if _, err := os.Stat(gitDir); err == nil {
			repo := &Repo{
				Name: entry.Name(),
				Path: repoPath,
			}
			repo.Refresh()
			m.Repos = append(m.Repos, repo)
		}
	}

	return nil
}

// AddRepo adds a repository to the manager
func (m *Manager) AddRepo(path string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("failed to get absolute path: %w", err)
	}

	gitDir := filepath.Join(absPath, ".git")
	if _, err := os.Stat(gitDir); os.IsNotExist(err) {
		return fmt.Errorf("not a git repository: %s", path)
	}

	repo := &Repo{
		Name: filepath.Base(absPath),
		Path: absPath,
	}
	repo.Refresh()
	m.Repos = append(m.Repos, repo)
	return nil
}

// Refresh updates the repository status
func (r *Repo) Refresh() error {
	branch, err := r.runGit("rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		r.Branch = "unknown"
	} else {
		r.Branch = strings.TrimSpace(branch)
	}

	status, err := r.runGit("status", "--porcelain")
	if err != nil {
		r.Status = "error"
		r.Dirty = false
	} else {
		r.Dirty = len(strings.TrimSpace(status)) > 0
		if r.Dirty {
			lines := strings.Split(strings.TrimSpace(status), "\n")
			r.Status = fmt.Sprintf("%d changes", len(lines))
		} else {
			r.Status = "clean"
		}
	}

	return nil
}

// GetBranches returns all local branches
func (r *Repo) GetBranches() ([]string, error) {
	output, err := r.runGit("branch", "--format=%(refname:short)")
	if err != nil {
		return nil, err
	}

	branches := strings.Split(strings.TrimSpace(output), "\n")
	result := make([]string, 0, len(branches))
	for _, b := range branches {
		if b = strings.TrimSpace(b); b != "" {
			result = append(result, b)
		}
	}
	return result, nil
}

// Checkout switches to the specified branch
func (r *Repo) Checkout(branch string) error {
	_, err := r.runGit("checkout", branch)
	if err != nil {
		return fmt.Errorf("checkout failed: %w", err)
	}
	return r.Refresh()
}

// CreateBranch creates a new branch and optionally checks it out
func (r *Repo) CreateBranch(name string, checkout bool) error {
	if checkout {
		_, err := r.runGit("checkout", "-b", name)
		if err != nil {
			return fmt.Errorf("create branch failed: %w", err)
		}
	} else {
		_, err := r.runGit("branch", name)
		if err != nil {
			return fmt.Errorf("create branch failed: %w", err)
		}
	}
	return r.Refresh()
}

// Stage stages files for commit
func (r *Repo) Stage(files ...string) error {
	args := append([]string{"add"}, files...)
	_, err := r.runGit(args...)
	if err != nil {
		return fmt.Errorf("stage failed: %w", err)
	}
	return r.Refresh()
}

// StageAll stages all changes
func (r *Repo) StageAll() error {
	return r.Stage("-A")
}

// Commit creates a commit with the given message
func (r *Repo) Commit(message string) error {
	_, err := r.runGit("commit", "-m", message)
	if err != nil {
		return fmt.Errorf("commit failed: %w", err)
	}
	return r.Refresh()
}

// Pull pulls changes from remote
func (r *Repo) Pull() error {
	_, err := r.runGit("pull")
	if err != nil {
		return fmt.Errorf("pull failed: %w", err)
	}
	return r.Refresh()
}

// Push pushes changes to remote
func (r *Repo) Push() error {
	_, err := r.runGit("push")
	if err != nil {
		return fmt.Errorf("push failed: %w", err)
	}
	return nil
}

// GetStatusDetails returns detailed status information
func (r *Repo) GetStatusDetails() (string, error) {
	return r.runGit("status", "--short")
}

// GetLog returns recent commit log
func (r *Repo) GetLog(count int) (string, error) {
	return r.runGit("log", fmt.Sprintf("-n%d", count), "--oneline")
}

// runGit executes a git command in the repository directory
func (r *Repo) runGit(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.Path

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return "", fmt.Errorf("%s: %s", err, stderr.String())
	}

	return stdout.String(), nil
}
