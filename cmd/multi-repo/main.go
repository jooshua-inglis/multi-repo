package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/user/multi-repo/internal/git"
	"github.com/user/multi-repo/internal/tui"
)

var version = "0.1.0"

func main() {
	showHelp := flag.Bool("help", false, "Show help message")
	showVersion := flag.Bool("version", false, "Show version")
	flag.Parse()

	if *showHelp {
		printUsage()
		os.Exit(0)
	}

	if *showVersion {
		fmt.Printf("multi-repo version %s\n", version)
		os.Exit(0)
	}

	// Get the directory to scan for repos
	dir := "."
	if flag.NArg() > 0 {
		dir = flag.Arg(0)
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error resolving path: %v\n", err)
		os.Exit(1)
	}

	// Check if the directory itself is a git repo
	manager := git.NewManager()

	gitDir := filepath.Join(absDir, ".git")
	if _, err := os.Stat(gitDir); err == nil {
		// Single repo mode - check parent directory for sibling repos
		parentDir := filepath.Dir(absDir)
		if err := manager.DiscoverRepos(parentDir); err != nil {
			fmt.Fprintf(os.Stderr, "Error discovering repos: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Multi-repo mode - scan directory for repos
		if err := manager.DiscoverRepos(absDir); err != nil {
			fmt.Fprintf(os.Stderr, "Error discovering repos: %v\n", err)
			os.Exit(1)
		}
	}

	if len(manager.Repos) == 0 {
		fmt.Println("No git repositories found in", absDir)
		fmt.Println("\nUsage: multi-repo [directory]")
		fmt.Println("  The directory should contain multiple git repositories as subdirectories")
		os.Exit(1)
	}

	// Create and run the TUI
	model := tui.NewModel(manager)
	p := tea.NewProgram(model, tea.WithAltScreen())

	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Printf(`multi-repo - Manage multiple git repositories from a single TUI

Usage:
  multi-repo [options] [directory]

Options:
  -help      Show this help message
  -version   Show version information

Arguments:
  directory  Path to a directory containing git repositories (default: current directory)

Keybindings:
  j/k, ↑/↓   Navigate through repositories
  space      Toggle repository selection
  a          Select all repositories
  n          Deselect all repositories
  b          Show branches (checkout existing branch)
  B          Create new branch across selected repos
  c          Commit changes across selected repos
  p          Pull changes in selected repos
  P          Push changes in selected repos
  r          Refresh repository status
  q          Quit

Examples:
  multi-repo                    # Scan current directory for repos
  multi-repo ~/projects         # Scan ~/projects for repos
  multi-repo ~/projects/myrepo  # Scan parent directory (sibling repos)
`)
}
