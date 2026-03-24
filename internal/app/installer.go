package app

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/prashantkoirala465/luminux/internal/system"
	"github.com/prashantkoirala465/luminux/internal/theme"
)

// InstallMsg is sent when a dependency install completes.
type InstallMsg struct {
	Name  string
	Error error
}

// InstallerModel handles the dependency check and install screen.
type InstallerModel struct {
	Deps            []system.Dependency
	Installing      string // currently installing
	Errors          []string
	Done            bool
	NoBrew          bool
	PermissionError bool // true if brightness fails with permissions issue
	Width           int
	Height          int
}

// NewInstaller checks deps and returns the installer model.
func NewInstaller() InstallerModel {
	deps := system.CheckDeps()
	allInstalled := true
	for _, d := range deps {
		if !d.Installed {
			allInstalled = false
			break
		}
	}

	if allInstalled {
		return InstallerModel{Deps: deps, Done: true}
	}

	if !system.HasBrew() {
		return InstallerModel{Deps: deps, NoBrew: true}
	}

	return InstallerModel{Deps: deps}
}

// StartInstalls returns commands to install all missing dependencies.
func (m InstallerModel) StartInstalls() tea.Cmd {
	var cmds []tea.Cmd
	for _, d := range m.Deps {
		if !d.Installed {
			dep := d // capture
			cmds = append(cmds, func() tea.Msg {
				_, err := system.InstallDep(dep.BrewPackage)
				return InstallMsg{Name: dep.Name, Error: err}
			})
		}
	}
	if len(cmds) == 0 {
		return nil
	}
	return tea.Batch(cmds...)
}

// Update handles install completion messages.
func (m *InstallerModel) Update(msg InstallMsg) {
	for i := range m.Deps {
		if m.Deps[i].Name == msg.Name {
			if msg.Error != nil {
				m.Errors = append(m.Errors, fmt.Sprintf("Failed to install %s: %v", msg.Name, msg.Error))
			} else {
				m.Deps[i].Installed = true
			}
			break
		}
	}

	// Check if all done
	allInstalled := true
	for _, d := range m.Deps {
		if !d.Installed {
			allInstalled = false
			break
		}
	}
	m.Done = allInstalled
}

// View renders the installer screen.
func (m InstallerModel) View(t theme.Theme) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	var b strings.Builder
	b.WriteString(titleStyle.Render("LUMINUX"))
	b.WriteString("\n\n")

	if m.PermissionError {
		warnStyle := lipgloss.NewStyle().Foreground(t.Warning).Bold(true)
		b.WriteString(warnStyle.Render("Accessibility Permission Required"))
		b.WriteString("\n\n")
		b.WriteString("Luminux needs Accessibility access to control brightness.\n\n")
		b.WriteString("Please grant access to your terminal app in:\n")
		b.WriteString("  System Settings → Privacy & Security → Accessibility\n\n")
		b.WriteString("Then restart Luminux. Press q to quit.")
		return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, b.String())
	}

	if m.NoBrew {
		errStyle := lipgloss.NewStyle().Foreground(t.Error)
		b.WriteString(errStyle.Render("Homebrew is not installed."))
		b.WriteString("\n\n")
		b.WriteString("Please install the following tools manually:\n\n")
		for _, d := range m.Deps {
			if !d.Installed {
				b.WriteString(fmt.Sprintf("  brew install %s\n", d.BrewPackage))
			}
		}
		b.WriteString("\nThen restart Luminux. Press q to quit.")
		return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, b.String())
	}

	checkStyle := lipgloss.NewStyle().Foreground(t.Success)
	pendingStyle := lipgloss.NewStyle().Foreground(t.Warning)

	b.WriteString("Checking dependencies...\n\n")
	for _, d := range m.Deps {
		if d.Installed {
			b.WriteString(checkStyle.Render("  ✓ ") + d.Name + "\n")
		} else {
			b.WriteString(pendingStyle.Render("  ⟳ ") + d.Name + " (installing...)\n")
		}
	}

	for _, e := range m.Errors {
		errStyle := lipgloss.NewStyle().Foreground(t.Error)
		b.WriteString("\n" + errStyle.Render(e))
	}

	return lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, b.String())
}
