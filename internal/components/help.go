package components

import (
	"strings"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/prashantkoirala465/luminux/internal/theme"
)

// HelpModel holds help overlay state.
type HelpModel struct {
	Visible bool
	VimMode bool
	Width   int
	Height  int
}

// View renders the help overlay centered in the terminal.
func (h HelpModel) View(t theme.Theme) string {
	if !h.Visible {
		return ""
	}

	titleStyle := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	keyStyle := lipgloss.NewStyle().
		Foreground(t.Accent).
		Width(14)

	descStyle := lipgloss.NewStyle().
		Foreground(t.TextSecondary)

	var b strings.Builder
	b.WriteString(titleStyle.Render("Keyboard Shortcuts"))
	b.WriteString("\n\n")

	var bindings []struct{ key, desc string }

	if h.VimMode {
		bindings = []struct{ key, desc string }{
			{"j / k", "Navigate controls"},
			{"h / l", "Adjust by 1%"},
			{"H / L", "Adjust by 10%"},
			{"0-9", "Quick set (×10%)"},
			{"m", "Toggle mute"},
			{"Tab", "Cycle section"},
			{"t", "Cycle theme"},
			{"r", "Re-scan displays"},
			{"?", "Toggle this help"},
			{"q", "Quit"},
		}
	} else {
		bindings = []struct{ key, desc string }{
			{"↑ / ↓", "Navigate controls"},
			{"← / →", "Adjust by 1%"},
			{"Shift+←/→", "Adjust by 10%"},
			{"0-9", "Quick set (×10%)"},
			{"m", "Toggle mute"},
			{"Tab", "Cycle section"},
			{"t", "Cycle theme"},
			{"r", "Re-scan displays"},
			{"?", "Toggle this help"},
			{"q", "Quit"},
		}
	}

	for _, kb := range bindings {
		b.WriteString(keyStyle.Render(kb.key) + descStyle.Render(kb.desc) + "\n")
	}

	content := b.String()

	boxStyle := lipgloss.NewStyle().
		Background(t.BgSecondary).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Accent).
		Padding(1, 2).
		Width(40)

	box := boxStyle.Render(content)

	// Center in the available space
	return lipgloss.Place(h.Width, h.Height, lipgloss.Center, lipgloss.Center, box,
		lipgloss.WithWhitespaceStyle(lipgloss.NewStyle().Background(t.BgPrimary)),
	)
}
