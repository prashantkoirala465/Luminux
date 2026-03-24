package theme

var All = []Theme{
	TokyoNight,
	RosePine,
	CatppuccinMocha,
	Nord,
	Dracula,
	GruvboxDark,
}

func ThemeByName(name string) Theme {
	for _, t := range All {
		if t.Name == name {
			return t
		}
	}
	return TokyoNight
}

func NextTheme(current string) Theme {
	for i, t := range All {
		if t.Name == current {
			return All[(i+1)%len(All)]
		}
	}
	return All[0]
}

var TokyoNight = Theme{
	Name: "tokyo-night", BgPrimary: Hex("#1a1b26"), BgSecondary: Hex("#24283b"),
	BgTertiary: Hex("#414868"), Border: Hex("#3b4261"), TextPrimary: Hex("#c0caf5"),
	TextSecondary: Hex("#a9b1d6"), TextMuted: Hex("#565f89"), Accent: Hex("#7aa2f7"),
	SliderFill: Hex("#ff9e64"), SliderTrack: Hex("#3b4261"), ValueText: Hex("#9ece6a"),
	Success: Hex("#9ece6a"), Warning: Hex("#e0af68"), Error: Hex("#f7768e"),
}

var RosePine = Theme{
	Name: "rose-pine", BgPrimary: Hex("#191724"), BgSecondary: Hex("#1f1d2e"),
	BgTertiary: Hex("#26233a"), Border: Hex("#26233a"), TextPrimary: Hex("#e0def4"),
	TextSecondary: Hex("#908caa"), TextMuted: Hex("#6e6a86"), Accent: Hex("#c4a7e7"),
	SliderFill: Hex("#f6c177"), SliderTrack: Hex("#26233a"), ValueText: Hex("#9ccfd8"),
	Success: Hex("#9ccfd8"), Warning: Hex("#f6c177"), Error: Hex("#eb6f92"),
}

var CatppuccinMocha = Theme{
	Name: "catppuccin-mocha", BgPrimary: Hex("#1e1e2e"), BgSecondary: Hex("#313244"),
	BgTertiary: Hex("#45475a"), Border: Hex("#45475a"), TextPrimary: Hex("#cdd6f4"),
	TextSecondary: Hex("#bac2de"), TextMuted: Hex("#6c7086"), Accent: Hex("#89b4fa"),
	SliderFill: Hex("#fab387"), SliderTrack: Hex("#45475a"), ValueText: Hex("#a6e3a1"),
	Success: Hex("#a6e3a1"), Warning: Hex("#f9e2af"), Error: Hex("#f38ba8"),
}

var Nord = Theme{
	Name: "nord", BgPrimary: Hex("#2e3440"), BgSecondary: Hex("#3b4252"),
	BgTertiary: Hex("#434c5e"), Border: Hex("#434c5e"), TextPrimary: Hex("#d8dee9"),
	TextSecondary: Hex("#e5e9f0"), TextMuted: Hex("#4c566a"), Accent: Hex("#81a1c1"),
	SliderFill: Hex("#ebcb8b"), SliderTrack: Hex("#434c5e"), ValueText: Hex("#a3be8c"),
	Success: Hex("#a3be8c"), Warning: Hex("#ebcb8b"), Error: Hex("#bf616a"),
}

var Dracula = Theme{
	Name: "dracula", BgPrimary: Hex("#282a36"), BgSecondary: Hex("#44475a"),
	BgTertiary: Hex("#6272a4"), Border: Hex("#6272a4"), TextPrimary: Hex("#f8f8f2"),
	TextSecondary: Hex("#f8f8f2"), TextMuted: Hex("#6272a4"), Accent: Hex("#bd93f9"),
	SliderFill: Hex("#f1fa8c"), SliderTrack: Hex("#44475a"), ValueText: Hex("#50fa7b"),
	Success: Hex("#50fa7b"), Warning: Hex("#ffb86c"), Error: Hex("#ff5555"),
}

var GruvboxDark = Theme{
	Name: "gruvbox-dark", BgPrimary: Hex("#282828"), BgSecondary: Hex("#3c3836"),
	BgTertiary: Hex("#504945"), Border: Hex("#504945"), TextPrimary: Hex("#ebdbb2"),
	TextSecondary: Hex("#d5c4a1"), TextMuted: Hex("#665c54"), Accent: Hex("#83a598"),
	SliderFill: Hex("#fabd2f"), SliderTrack: Hex("#504945"), ValueText: Hex("#b8bb26"),
	Success: Hex("#b8bb26"), Warning: Hex("#fabd2f"), Error: Hex("#fb4934"),
}
