package tui

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/rebuild-any-project/rebuild/internal/demo"
)

// Run 启动 TUI 界面
func Run(dataDir string) error {
	runner := demo.NewRunner(dataDir)
	model := NewModel(runner)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("TUI error: %w", err)
	}

	return nil
}

// RunWithRunner 使用指定的 runner 启动 TUI
func RunWithRunner(runner *demo.Runner) error {
	model := NewModel(runner)

	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("TUI error: %w", err)
	}

	return nil
}

// MustRun 启动 TUI，失败时退出程序
func MustRun(dataDir string) {
	if err := Run(dataDir); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
