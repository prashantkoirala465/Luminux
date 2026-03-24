package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/prashantkoirala/luminux/internal/theme"
)

type model struct {
	currentTheme theme.Theme
}

func (m model) Init() tea.Cmd {
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "q" {
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m model) View() tea.View {
	return tea.NewView(fmt.Sprintf("Luminux — Theme: %s\n\nPress q to quit.", m.currentTheme.Name))
}

func main() {
	m := model{currentTheme: theme.TokyoNight}
	p := tea.NewProgram(m)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
