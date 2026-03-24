package theme

import "image/color"

// Theme defines the color palette for the entire UI.
// Every component reads colors from here — no hardcoded colors elsewhere.
type Theme struct {
	Name          string
	BgPrimary     color.Color
	BgSecondary   color.Color
	BgTertiary    color.Color
	Border        color.Color
	TextPrimary   color.Color
	TextSecondary color.Color
	TextMuted     color.Color
	Accent        color.Color
	SliderFill    color.Color
	SliderTrack   color.Color
	ValueText     color.Color
	Success       color.Color
	Warning       color.Color
	Error         color.Color
}

// Hex is a convenience for creating color.Color from hex strings.
func Hex(s string) color.Color {
	if len(s) == 7 && s[0] == '#' {
		r := hexByte(s[1], s[2])
		g := hexByte(s[3], s[4])
		b := hexByte(s[5], s[6])
		return color.RGBA{R: r, G: g, B: b, A: 255}
	}
	return color.Black
}

func hexByte(hi, lo byte) byte {
	return hexNibble(hi)<<4 | hexNibble(lo)
}

func hexNibble(b byte) byte {
	switch {
	case b >= '0' && b <= '9':
		return b - '0'
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10
	default:
		return 0
	}
}
