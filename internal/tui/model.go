package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/user/multi-repo/internal/git"
)

// View represents different screens in the TUI
type View int

const (
	ViewMain View = iota
	ViewBranches
	ViewCommit
	ViewResults
)

// Model is the main TUI model
type Model struct {
	manager      *git.Manager
	cursor       int
	selected     map[int]bool
	view         View
	width        int
	height       int
	input        textinput.Model
	inputActive  bool
	inputAction  string
	results      []git.BatchResult
	message      string
	messageStyle string
	branches     []string
	branchCursor int
}

// NewModel creates a new TUI model
func NewModel(manager *git.Manager) Model {
	ti := textinput.New()
	ti.Placeholder = "Enter text..."
	ti.CharLimit = 256
	ti.Width = 50

	return Model{
		manager:  manager,
		selected: make(map[int]bool),
		view:     ViewMain,
		input:    ti,
	}
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		// Handle input mode
		if m.inputActive {
			return m.handleInputMode(msg)
		}

		// Handle view-specific keys
		switch m.view {
		case ViewMain:
			return m.handleMainView(msg)
		case ViewBranches:
			return m.handleBranchView(msg)
		case ViewResults:
			return m.handleResultsView(msg)
		}
	}

	return m, nil
}

func (m Model) handleMainView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}

	case "down", "j":
		if m.cursor < len(m.manager.Repos)-1 {
			m.cursor++
		}

	case " ":
		// Toggle selection
		m.selected[m.cursor] = !m.selected[m.cursor]

	case "a":
		// Select all
		for i := range m.manager.Repos {
			m.selected[i] = true
		}

	case "n":
		// Deselect all
		m.selected = make(map[int]bool)

	case "r":
		// Refresh all repos
		m.manager.BatchRefresh()
		m.message = "Refreshed all repositories"
		m.messageStyle = "success"

	case "b":
		// Show branches view
		if len(m.getSelectedIndices()) == 0 && len(m.manager.Repos) > 0 {
			// If nothing selected, use current repo
			m.selected[m.cursor] = true
		}
		m.loadBranches()
		m.view = ViewBranches
		m.branchCursor = 0

	case "c":
		// Commit view - start input for commit message
		if len(m.getSelectedIndices()) == 0 {
			m.selected[m.cursor] = true
		}
		m.inputAction = "commit"
		m.input.Placeholder = "Enter commit message..."
		m.input.SetValue("")
		m.input.Focus()
		m.inputActive = true

	case "B":
		// Create new branch
		if len(m.getSelectedIndices()) == 0 {
			m.selected[m.cursor] = true
		}
		m.inputAction = "branch"
		m.input.Placeholder = "Enter new branch name..."
		m.input.SetValue("")
		m.input.Focus()
		m.inputActive = true

	case "p":
		// Pull all selected repos
		indices := m.getSelectedIndices()
		if len(indices) == 0 {
			indices = []int{m.cursor}
		}
		m.results = m.runOnSelected(indices, func(r *git.Repo) git.BatchResult {
			err := r.Pull()
			if err != nil {
				return git.BatchResult{Repo: r, Success: false, Error: err, Message: "Pull failed"}
			}
			return git.BatchResult{Repo: r, Success: true, Message: "Pulled successfully"}
		})
		m.view = ViewResults

	case "P":
		// Push all selected repos
		indices := m.getSelectedIndices()
		if len(indices) == 0 {
			indices = []int{m.cursor}
		}
		m.results = m.runOnSelected(indices, func(r *git.Repo) git.BatchResult {
			err := r.Push()
			if err != nil {
				return git.BatchResult{Repo: r, Success: false, Error: err, Message: "Push failed"}
			}
			return git.BatchResult{Repo: r, Success: true, Message: "Pushed successfully"}
		})
		m.view = ViewResults

	case "?":
		// Toggle help (could expand this)
		m.message = "Press 'q' to quit, 'b' for branches, 'c' for commit, 'B' for new branch"
		m.messageStyle = "info"
	}

	return m, nil
}

func (m Model) handleBranchView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc":
		m.view = ViewMain

	case "up", "k":
		if m.branchCursor > 0 {
			m.branchCursor--
		}

	case "down", "j":
		if m.branchCursor < len(m.branches)-1 {
			m.branchCursor++
		}

	case "enter":
		// Checkout selected branch
		if len(m.branches) > 0 {
			branch := m.branches[m.branchCursor]
			indices := m.getSelectedIndices()
			m.results = m.runOnSelected(indices, func(r *git.Repo) git.BatchResult {
				err := r.Checkout(branch)
				if err != nil {
					return git.BatchResult{Repo: r, Success: false, Error: err, Message: fmt.Sprintf("Failed to checkout %s", branch)}
				}
				return git.BatchResult{Repo: r, Success: true, Message: fmt.Sprintf("Checked out %s", branch)}
			})
			m.view = ViewResults
		}
	}

	return m, nil
}

func (m Model) handleResultsView(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "esc", "enter":
		m.view = ViewMain
		m.selected = make(map[int]bool)
	}

	return m, nil
}

func (m Model) handleInputMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.inputActive = false
		m.input.Blur()
		return m, nil

	case "enter":
		value := m.input.Value()
		m.inputActive = false
		m.input.Blur()

		if value == "" {
			return m, nil
		}

		indices := m.getSelectedIndices()

		switch m.inputAction {
		case "commit":
			m.results = m.runOnSelected(indices, func(r *git.Repo) git.BatchResult {
				if !r.Dirty {
					return git.BatchResult{Repo: r, Success: true, Message: "No changes to commit"}
				}
				if err := r.StageAll(); err != nil {
					return git.BatchResult{Repo: r, Success: false, Error: err, Message: "Failed to stage"}
				}
				if err := r.Commit(value); err != nil {
					return git.BatchResult{Repo: r, Success: false, Error: err, Message: "Failed to commit"}
				}
				return git.BatchResult{Repo: r, Success: true, Message: "Committed"}
			})
			m.view = ViewResults

		case "branch":
			m.results = m.runOnSelected(indices, func(r *git.Repo) git.BatchResult {
				if err := r.CreateBranch(value, true); err != nil {
					return git.BatchResult{Repo: r, Success: false, Error: err, Message: fmt.Sprintf("Failed to create branch %s", value)}
				}
				return git.BatchResult{Repo: r, Success: true, Message: fmt.Sprintf("Created and checked out %s", value)}
			})
			m.view = ViewResults
		}

		return m, nil
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m *Model) loadBranches() {
	branchSet := make(map[string]bool)
	for _, repo := range m.manager.Repos {
		branches, err := repo.GetBranches()
		if err == nil {
			for _, b := range branches {
				branchSet[b] = true
			}
		}
	}

	m.branches = make([]string, 0, len(branchSet))
	for b := range branchSet {
		m.branches = append(m.branches, b)
	}
}

func (m Model) getSelectedIndices() []int {
	indices := make([]int, 0)
	for i, selected := range m.selected {
		if selected {
			indices = append(indices, i)
		}
	}
	return indices
}

func (m Model) runOnSelected(indices []int, op func(*git.Repo) git.BatchResult) []git.BatchResult {
	results := make([]git.BatchResult, len(indices))
	for i, idx := range indices {
		if idx >= 0 && idx < len(m.manager.Repos) {
			results[i] = op(m.manager.Repos[idx])
		}
	}
	return results
}

// View renders the TUI
func (m Model) View() string {
	var b strings.Builder

	switch m.view {
	case ViewMain:
		b.WriteString(m.renderMainView())
	case ViewBranches:
		b.WriteString(m.renderBranchView())
	case ViewResults:
		b.WriteString(m.renderResultsView())
	}

	// Render input if active
	if m.inputActive {
		b.WriteString("\n\n")
		b.WriteString(inputStyle.Render(m.input.View()))
	}

	// Render message if present
	if m.message != "" && !m.inputActive {
		b.WriteString("\n\n")
		switch m.messageStyle {
		case "error":
			b.WriteString(errorStyle.Render(m.message))
		case "success":
			b.WriteString(successStyle.Render(m.message))
		default:
			b.WriteString(m.message)
		}
	}

	return b.String()
}

func (m Model) renderMainView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Multi-Repo Manager"))
	b.WriteString("\n\n")

	if len(m.manager.Repos) == 0 {
		b.WriteString("No repositories found.\n")
		b.WriteString(helpStyle.Render("Run with a directory containing git repos"))
		return b.String()
	}

	// Header
	header := fmt.Sprintf("  %-20s %-20s %-15s", "Repository", "Branch", "Status")
	b.WriteString(headerStyle.Render(header))
	b.WriteString("\n")

	// Repository list
	for i, repo := range m.manager.Repos {
		cursor := "  "
		if i == m.cursor {
			cursor = "> "
		}

		checkbox := "[ ]"
		if m.selected[i] {
			checkbox = "[x]"
		}

		status := repo.Status
		var statusStyled string
		if repo.Dirty {
			statusStyled = dirtyStyle.Render(status)
		} else {
			statusStyled = cleanStyle.Render(status)
		}

		line := fmt.Sprintf("%s%s %-17s %-20s %s",
			cursor,
			checkbox,
			truncate(repo.Name, 17),
			branchStyle.Render(truncate(repo.Branch, 20)),
			statusStyled,
		)

		if i == m.cursor {
			b.WriteString(selectedStyle.Render(line))
		} else {
			b.WriteString(normalStyle.Render(line))
		}
		b.WriteString("\n")
	}

	// Help
	help := []string{
		"j/k: navigate",
		"space: select",
		"a/n: all/none",
		"b: branches",
		"B: new branch",
		"c: commit",
		"p/P: pull/push",
		"r: refresh",
		"q: quit",
	}
	b.WriteString("\n")
	b.WriteString(helpStyle.Render(strings.Join(help, " | ")))

	return b.String()
}

func (m Model) renderBranchView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Select Branch"))
	b.WriteString("\n\n")

	if len(m.branches) == 0 {
		b.WriteString("No branches found.\n")
	} else {
		for i, branch := range m.branches {
			cursor := "  "
			if i == m.branchCursor {
				cursor = "> "
			}

			line := fmt.Sprintf("%s%s", cursor, branch)
			if i == m.branchCursor {
				b.WriteString(selectedStyle.Render(line))
			} else {
				b.WriteString(branchStyle.Render(line))
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("enter: checkout | esc: back"))

	return b.String()
}

func (m Model) renderResultsView() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("Results"))
	b.WriteString("\n\n")

	for _, result := range m.results {
		icon := "✓"
		style := successStyle
		if !result.Success {
			icon = "✗"
			style = errorStyle
		}

		line := fmt.Sprintf("%s %-20s %s", icon, result.Repo.Name, result.Message)
		b.WriteString(style.Render(line))

		if result.Error != nil {
			b.WriteString("\n")
			b.WriteString(errorStyle.Render(fmt.Sprintf("  Error: %v", result.Error)))
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(helpStyle.Render("enter/esc: back to main"))

	return b.String()
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
