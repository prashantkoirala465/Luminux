package sections

import (
	"fmt"
	"image/color"
	"strings"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/prashantkoirala465/luminux/internal/config"
	"github.com/prashantkoirala465/luminux/internal/theme"
)

// SettingsModel manages the settings view.
type SettingsModel struct {
	FocusedIndex int // 0=theme, 1=input mode
	ConfigPath   string
}

// NewSettingsModel creates the settings section.
func NewSettingsModel(cfgPath string) SettingsModel {
	return SettingsModel{
		ConfigPath: cfgPath,
	}
}

// NavUp moves focus up.
func (m *SettingsModel) NavUp() {
	if m.FocusedIndex > 0 {
		m.FocusedIndex--
	}
}

// NavDown moves focus down.
func (m *SettingsModel) NavDown() {
	if m.FocusedIndex < 1 {
		m.FocusedIndex++
	}
}

// View renders the settings section.
func (m SettingsModel) View(t theme.Theme, cfg config.Config, width int) string {
	labelStyle := lipgloss.NewStyle().
		Foreground(t.TextSecondary).
		Width(14)

	valueStyle := lipgloss.NewStyle().
		Foreground(t.TextPrimary).
		Bold(true)

	focusIndicator := lipgloss.NewStyle().
		Foreground(t.Accent).
		Render("▸ ")

	dimIndicator := "  "

	mutedStyle := lipgloss.NewStyle().
		Foreground(t.TextMuted)

	var b strings.Builder

	// Theme setting
	ind := dimIndicator
	if m.FocusedIndex == 0 {
		ind = focusIndicator
	}
	b.WriteString(ind + labelStyle.Render("Theme") + valueStyle.Render(cfg.Theme))
	b.WriteString("\n")
	b.WriteString("    " + mutedStyle.Render("Press t to cycle themes"))
	b.WriteString("\n\n")

	// Input mode setting
	ind = dimIndicator
	if m.FocusedIndex == 1 {
		ind = focusIndicator
	}
	modeDisplay := "Vim (j/k/h/l)"
	if cfg.InputMode == "standard" {
		modeDisplay = "Standard (Arrow keys)"
	}
	b.WriteString(ind + labelStyle.Render("Input Mode") + valueStyle.Render(modeDisplay))
	b.WriteString("\n")
	b.WriteString("    " + mutedStyle.Render("Press ←/→ or h/l to switch"))
	b.WriteString("\n\n")

	// Config path (read-only)
	b.WriteString("  " + labelStyle.Render("Config") + mutedStyle.Render(m.ConfigPath))
	b.WriteString("\n\n")

	// Theme preview
	b.WriteString("  " + labelStyle.Render("Preview"))
	b.WriteString("\n")
	previewColors := []struct {
		name string
		c    color.Color
	}{
		{"Accent", t.Accent},
		{"Slider", t.SliderFill},
		{"Success", t.Success},
		{"Warning", t.Warning},
		{"Error", t.Error},
	}
	for _, pc := range previewColors {
		swatch := lipgloss.NewStyle().Background(pc.c).Render("  ")
		name := lipgloss.NewStyle().Foreground(t.TextSecondary).Render(fmt.Sprintf(" %s", pc.name))
		b.WriteString("    " + swatch + name + "\n")
	}

	return b.String()
}
