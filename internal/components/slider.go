package components

import (
	"fmt"
	"strings"

	lipgloss "charm.land/lipgloss/v2"
	"github.com/prashantkoirala465/luminux/internal/theme"
)

// Unicode block characters for smooth slider rendering (8 levels per cell).
var blocks = []rune{' ', '▏', '▎', '▍', '▌', '▋', '▊', '▉', '█'}

// SliderModel represents a brightness or volume slider.
type SliderModel struct {
	Label   string
	Tag     string // e.g., "Built-in", "DDC", "Gamma"
	Value   int    // 0–100
	Focused bool
	Width   int    // total width in cells for the bar
	Error   string // non-empty shows error state
	Muted   bool   // for audio slider
}

// View renders the slider using the given theme.
func (s SliderModel) View(t theme.Theme) string {
	// Label style
	labelStyle := lipgloss.NewStyle().
		Foreground(t.TextPrimary).
		Bold(s.Focused)

	// Tag style
	tagStyle := lipgloss.NewStyle().
		Foreground(t.TextMuted).
		Italic(true)

	// Value text
	valueStyle := lipgloss.NewStyle().
		Foreground(t.ValueText).
		Bold(true)

	// Error style
	errorStyle := lipgloss.NewStyle().
		Foreground(t.Error).
		Italic(true)

	// Focus indicator
	indicator := "  "
	if s.Focused {
		indicator = lipgloss.NewStyle().
			Foreground(t.Accent).
			Render("▸ ")
	}

	// Header line: indicator + label + tag
	header := indicator + labelStyle.Render(s.Label)
	if s.Tag != "" {
		header += " " + tagStyle.Render("("+s.Tag+")")
	}

	// Error state
	if s.Error != "" {
		header += " " + errorStyle.Render(s.Error)
	}

	// Value display
	valStr := fmt.Sprintf("%3d%%", s.Value)
	if s.Muted {
		valStr = "MUTE"
		valueStyle = valueStyle.Foreground(t.Warning)
	}

	// Render the bar
	barWidth := s.Width
	if barWidth <= 0 {
		barWidth = 30
	}

	bar := renderBar(s.Value, barWidth, s.Focused, s.Muted, t)

	// Compose: "  ▸ Label (tag)\n    [████████░░░░░░] 72%"
	padding := "    "
	barLine := padding + bar + " " + valueStyle.Render(valStr)

	return header + "\n" + barLine
}

func renderBar(percent int, width int, focused bool, muted bool, t theme.Theme) string {
	fillColor := t.SliderFill
	trackColor := t.SliderTrack

	if muted {
		fillColor = t.TextMuted
	}

	if focused {
		// Subtle brightness boost on focus — use accent for bracket
	}

	// Calculate fill: width cells, each has 8 sub-positions
	totalUnits := width * 8
	filledUnits := totalUnits * percent / 100

	var bar strings.Builder
	for i := 0; i < width; i++ {
		cellStart := i * 8
		cellEnd := cellStart + 8

		if filledUnits >= cellEnd {
			// Fully filled cell
			bar.WriteRune('█')
		} else if filledUnits <= cellStart {
			// Empty cell
			bar.WriteRune(' ')
		} else {
			// Partial cell
			level := filledUnits - cellStart
			bar.WriteRune(blocks[level])
		}
	}

	barStr := bar.String()

	// Style the filled and empty parts
	fillStyle := lipgloss.NewStyle().Foreground(fillColor).Background(trackColor)

	// Wrap in brackets
	bracketStyle := lipgloss.NewStyle().Foreground(t.Border)
	if focused {
		bracketStyle = bracketStyle.Foreground(t.Accent)
	}

	return bracketStyle.Render("[") + fillStyle.Render(barStr) + bracketStyle.Render("]")
}
