package components

import (
	lipgloss "charm.land/lipgloss/v2"
	"github.com/prashantkoirala465/luminux/internal/theme"
)

// StatusBarModel holds status bar state.
type StatusBarModel struct {
	Width     int
	VimMode   bool
	Section   Section
	ThemeName string
}

// View renders the status bar.
func (s StatusBarModel) View(t theme.Theme) string {
	barStyle := lipgloss.NewStyle().
		Background(t.BgSecondary).
		Foreground(t.TextMuted).
		Width(s.Width).
		Padding(0, 1)

	keyStyle := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	sepStyle := lipgloss.NewStyle().
		Foreground(t.Border)

	sep := sepStyle.Render(" · ")

	var hints string
	if s.VimMode {
		hints = keyStyle.Render("q") + " quit" + sep +
			keyStyle.Render("j/k") + " navigate" + sep +
			keyStyle.Render("h/l") + " adjust" + sep +
			keyStyle.Render("tab") + " section" + sep +
			keyStyle.Render("t") + " theme" + sep +
			keyStyle.Render("?") + " help"
	} else {
		hints = keyStyle.Render("q") + " quit" + sep +
			keyStyle.Render("↑↓") + " navigate" + sep +
			keyStyle.Render("←→") + " adjust" + sep +
			keyStyle.Render("tab") + " section" + sep +
			keyStyle.Render("t") + " theme" + sep +
			keyStyle.Render("?") + " help"
	}

	// Right-aligned theme indicator
	modeTag := "VIM"
	if !s.VimMode {
		modeTag = "STD"
	}

	modeStyle := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	themeStyle := lipgloss.NewStyle().
		Foreground(t.TextMuted).
		Italic(true)

	right := modeStyle.Render(modeTag) + " " + themeStyle.Render(s.ThemeName)

	// Calculate spacing
	hintsWidth := lipgloss.Width(hints)
	rightWidth := lipgloss.Width(right)
	gap := s.Width - hintsWidth - rightWidth - 2 // 2 for padding
	if gap < 1 {
		gap = 1
	}
	spacer := lipgloss.NewStyle().Width(gap).Render("")

	return barStyle.Render(hints + spacer + right)
}
