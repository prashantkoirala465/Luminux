package components

import (
	"strings"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/prashantkoirala465/luminux/internal/theme"
)

// Section represents a sidebar navigation item.
type Section int

const (
	SectionDisplays Section = iota
	SectionAudio
	SectionSettings
)

var sectionNames = []string{"Displays", "Audio", "Settings"}
var sectionIcons = []string{"◐", "♪", "⚙"}

// SidebarModel holds the sidebar state.
type SidebarModel struct {
	Active Section
	Width  int
}

// NewSidebar creates a sidebar with default width.
func NewSidebar() SidebarModel {
	return SidebarModel{
		Active: SectionDisplays,
		Width:  18,
	}
}

// View renders the sidebar.
func (s SidebarModel) View(t theme.Theme, height int, collapsed bool) string {
	titleStyle := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true).
		Padding(0, 1)

	activeStyle := lipgloss.NewStyle().
		Foreground(t.Accent).
		Background(t.BgTertiary).
		Bold(true).
		Padding(0, 1)

	inactiveStyle := lipgloss.NewStyle().
		Foreground(t.TextSecondary).
		Padding(0, 1)

	containerStyle := lipgloss.NewStyle().
		Background(t.BgSecondary).
		Border(lipgloss.NormalBorder(), false, true, false, false).
		BorderForeground(t.Border).
		Width(s.Width).
		Height(height)

	var b strings.Builder

	if collapsed {
		// Icons only mode for narrow terminals
		b.WriteString("\n")
		for i, icon := range sectionIcons {
			if Section(i) == s.Active {
				b.WriteString(activeStyle.Render(icon))
			} else {
				b.WriteString(inactiveStyle.Render(icon))
			}
			b.WriteString("\n\n")
		}
		containerStyle = containerStyle.Width(4)
		return containerStyle.Render(b.String())
	}

	// Title
	b.WriteString(titleStyle.Render("LUMINUX"))
	b.WriteString("\n\n")

	// Section items
	for i, name := range sectionNames {
		icon := sectionIcons[i]
		label := icon + " " + name
		if Section(i) == s.Active {
			b.WriteString(activeStyle.Render(label))
		} else {
			b.WriteString(inactiveStyle.Render(label))
		}
		b.WriteString("\n")
	}

	return containerStyle.Render(b.String())
}
