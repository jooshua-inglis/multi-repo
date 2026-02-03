package git

import (
	"fmt"
	"sync"
)

// BatchResult represents the result of a batch operation on a repository
type BatchResult struct {
	Repo    *Repo
	Success bool
	Message string
	Error   error
}

// BatchCheckout checks out the specified branch in all repositories
func (m *Manager) BatchCheckout(branch string) []BatchResult {
	return m.runBatch(func(r *Repo) BatchResult {
		err := r.Checkout(branch)
		if err != nil {
			return BatchResult{
				Repo:    r,
				Success: false,
				Message: fmt.Sprintf("Failed to checkout %s", branch),
				Error:   err,
			}
		}
		return BatchResult{
			Repo:    r,
			Success: true,
			Message: fmt.Sprintf("Checked out %s", branch),
		}
	})
}

// BatchCreateBranch creates a new branch in all repositories
func (m *Manager) BatchCreateBranch(name string, checkout bool) []BatchResult {
	return m.runBatch(func(r *Repo) BatchResult {
		err := r.CreateBranch(name, checkout)
		if err != nil {
			return BatchResult{
				Repo:    r,
				Success: false,
				Message: fmt.Sprintf("Failed to create branch %s", name),
				Error:   err,
			}
		}
		action := "Created"
		if checkout {
			action = "Created and checked out"
		}
		return BatchResult{
			Repo:    r,
			Success: true,
			Message: fmt.Sprintf("%s branch %s", action, name),
		}
	})
}

// BatchCommit commits all staged changes in all repositories with dirty status
func (m *Manager) BatchCommit(message string, stageAll bool) []BatchResult {
	return m.runBatch(func(r *Repo) BatchResult {
		if !r.Dirty {
			return BatchResult{
				Repo:    r,
				Success: true,
				Message: "No changes to commit",
			}
		}

		if stageAll {
			if err := r.StageAll(); err != nil {
				return BatchResult{
					Repo:    r,
					Success: false,
					Message: "Failed to stage changes",
					Error:   err,
				}
			}
		}

		err := r.Commit(message)
		if err != nil {
			return BatchResult{
				Repo:    r,
				Success: false,
				Message: "Failed to commit",
				Error:   err,
			}
		}
		return BatchResult{
			Repo:    r,
			Success: true,
			Message: "Committed changes",
		}
	})
}

// BatchPull pulls changes in all repositories
func (m *Manager) BatchPull() []BatchResult {
	return m.runBatch(func(r *Repo) BatchResult {
		err := r.Pull()
		if err != nil {
			return BatchResult{
				Repo:    r,
				Success: false,
				Message: "Failed to pull",
				Error:   err,
			}
		}
		return BatchResult{
			Repo:    r,
			Success: true,
			Message: "Pulled changes",
		}
	})
}

// BatchPush pushes changes in all repositories
func (m *Manager) BatchPush() []BatchResult {
	return m.runBatch(func(r *Repo) BatchResult {
		err := r.Push()
		if err != nil {
			return BatchResult{
				Repo:    r,
				Success: false,
				Message: "Failed to push",
				Error:   err,
			}
		}
		return BatchResult{
			Repo:    r,
			Success: true,
			Message: "Pushed changes",
		}
	})
}

// BatchRefresh refreshes the status of all repositories
func (m *Manager) BatchRefresh() []BatchResult {
	return m.runBatch(func(r *Repo) BatchResult {
		err := r.Refresh()
		if err != nil {
			return BatchResult{
				Repo:    r,
				Success: false,
				Message: "Failed to refresh",
				Error:   err,
			}
		}
		return BatchResult{
			Repo:    r,
			Success: true,
			Message: "Refreshed",
		}
	})
}

// runBatch executes an operation on all repositories concurrently
func (m *Manager) runBatch(op func(*Repo) BatchResult) []BatchResult {
	results := make([]BatchResult, len(m.Repos))
	var wg sync.WaitGroup

	for i, repo := range m.Repos {
		wg.Add(1)
		go func(idx int, r *Repo) {
			defer wg.Done()
			results[idx] = op(r)
		}(i, repo)
	}

	wg.Wait()
	return results
}

// GetSelectedRepos returns only selected repositories
func (m *Manager) GetSelectedRepos(indices []int) []*Repo {
	repos := make([]*Repo, 0, len(indices))
	for _, idx := range indices {
		if idx >= 0 && idx < len(m.Repos) {
			repos = append(repos, m.Repos[idx])
		}
	}
	return repos
}
