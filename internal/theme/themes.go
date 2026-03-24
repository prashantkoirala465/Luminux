package theme

var All = []Theme{
	TokyoNight,
	RosePine,
	CatppuccinMocha,
	CatppuccinLatte,
	CatppuccinFrappe,
	CatppuccinMacchiato,
	Nord,
	Dracula,
	GruvboxDark,
	GruvboxLight,
	OneDark,
	OneLight,
	SolarizedDark,
	SolarizedLight,
	Kanagawa,
	Everforest,
	Nightfox,
	Synthwave84,
	AyuDark,
	AyuMirage,
	AyuLight,
	Moonlight,
	Vesper,
	Oxocarbon,
	Palenight,
	SnazzyLight,
	Horizon,
	Andromeda,
	Poimandres,
	TokyoNightLight,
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

// --- Dark themes ---

var TokyoNight = Theme{
	Name: "tokyo-night", BgPrimary: Hex("#1a1b26"), BgSecondary: Hex("#24283b"),
	BgTertiary: Hex("#414868"), Border: Hex("#3b4261"), TextPrimary: Hex("#c0caf5"),
	TextSecondary: Hex("#a9b1d6"), TextMuted: Hex("#565f89"), Accent: Hex("#7aa2f7"),
	SliderFill: Hex("#ff9e64"), SliderTrack: Hex("#3b4261"), ValueText: Hex("#9ece6a"),
	Success: Hex("#9ece6a"), Warning: Hex("#e0af68"), Error: Hex("#f7768e"),
}

var TokyoNightLight = Theme{
	Name: "tokyo-night-light", BgPrimary: Hex("#d5d6db"), BgSecondary: Hex("#cbccd1"),
	BgTertiary: Hex("#c0c1c6"), Border: Hex("#b4b5b9"), TextPrimary: Hex("#343b58"),
	TextSecondary: Hex("#4c505e"), TextMuted: Hex("#9699a3"), Accent: Hex("#34548a"),
	SliderFill: Hex("#965027"), SliderTrack: Hex("#b4b5b9"), ValueText: Hex("#485e30"),
	Success: Hex("#485e30"), Warning: Hex("#8f5e15"), Error: Hex("#8c4351"),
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

var CatppuccinLatte = Theme{
	Name: "catppuccin-latte", BgPrimary: Hex("#eff1f5"), BgSecondary: Hex("#e6e9ef"),
	BgTertiary: Hex("#ccd0da"), Border: Hex("#bcc0cc"), TextPrimary: Hex("#4c4f69"),
	TextSecondary: Hex("#5c5f77"), TextMuted: Hex("#9ca0b0"), Accent: Hex("#1e66f5"),
	SliderFill: Hex("#fe640b"), SliderTrack: Hex("#bcc0cc"), ValueText: Hex("#40a02b"),
	Success: Hex("#40a02b"), Warning: Hex("#df8e1d"), Error: Hex("#d20f39"),
}

var CatppuccinFrappe = Theme{
	Name: "catppuccin-frappe", BgPrimary: Hex("#303446"), BgSecondary: Hex("#292c3c"),
	BgTertiary: Hex("#414559"), Border: Hex("#414559"), TextPrimary: Hex("#c6d0f5"),
	TextSecondary: Hex("#b5bfe2"), TextMuted: Hex("#737994"), Accent: Hex("#8caaee"),
	SliderFill: Hex("#ef9f76"), SliderTrack: Hex("#414559"), ValueText: Hex("#a6d189"),
	Success: Hex("#a6d189"), Warning: Hex("#e5c890"), Error: Hex("#e78284"),
}

var CatppuccinMacchiato = Theme{
	Name: "catppuccin-macchiato", BgPrimary: Hex("#24273a"), BgSecondary: Hex("#1e2030"),
	BgTertiary: Hex("#363a4f"), Border: Hex("#363a4f"), TextPrimary: Hex("#cad3f5"),
	TextSecondary: Hex("#b8c0e0"), TextMuted: Hex("#6e738d"), Accent: Hex("#8aadf4"),
	SliderFill: Hex("#f5a97f"), SliderTrack: Hex("#363a4f"), ValueText: Hex("#a6da95"),
	Success: Hex("#a6da95"), Warning: Hex("#eed49f"), Error: Hex("#ed8796"),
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

var GruvboxLight = Theme{
	Name: "gruvbox-light", BgPrimary: Hex("#fbf1c7"), BgSecondary: Hex("#ebdbb2"),
	BgTertiary: Hex("#d5c4a1"), Border: Hex("#bdae93"), TextPrimary: Hex("#3c3836"),
	TextSecondary: Hex("#504945"), TextMuted: Hex("#928374"), Accent: Hex("#076678"),
	SliderFill: Hex("#b57614"), SliderTrack: Hex("#bdae93"), ValueText: Hex("#79740e"),
	Success: Hex("#79740e"), Warning: Hex("#b57614"), Error: Hex("#9d0006"),
}

var OneDark = Theme{
	Name: "one-dark", BgPrimary: Hex("#282c34"), BgSecondary: Hex("#21252b"),
	BgTertiary: Hex("#2c313a"), Border: Hex("#3e4452"), TextPrimary: Hex("#abb2bf"),
	TextSecondary: Hex("#828997"), TextMuted: Hex("#5c6370"), Accent: Hex("#61afef"),
	SliderFill: Hex("#d19a66"), SliderTrack: Hex("#3e4452"), ValueText: Hex("#98c379"),
	Success: Hex("#98c379"), Warning: Hex("#e5c07b"), Error: Hex("#e06c75"),
}

var OneLight = Theme{
	Name: "one-light", BgPrimary: Hex("#fafafa"), BgSecondary: Hex("#f0f0f0"),
	BgTertiary: Hex("#e5e5e6"), Border: Hex("#d3d3d4"), TextPrimary: Hex("#383a42"),
	TextSecondary: Hex("#696c77"), TextMuted: Hex("#a0a1a7"), Accent: Hex("#4078f2"),
	SliderFill: Hex("#986801"), SliderTrack: Hex("#d3d3d4"), ValueText: Hex("#50a14f"),
	Success: Hex("#50a14f"), Warning: Hex("#c18401"), Error: Hex("#e45649"),
}

var SolarizedDark = Theme{
	Name: "solarized-dark", BgPrimary: Hex("#002b36"), BgSecondary: Hex("#073642"),
	BgTertiary: Hex("#073642"), Border: Hex("#586e75"), TextPrimary: Hex("#839496"),
	TextSecondary: Hex("#93a1a1"), TextMuted: Hex("#586e75"), Accent: Hex("#268bd2"),
	SliderFill: Hex("#b58900"), SliderTrack: Hex("#073642"), ValueText: Hex("#859900"),
	Success: Hex("#859900"), Warning: Hex("#b58900"), Error: Hex("#dc322f"),
}

var SolarizedLight = Theme{
	Name: "solarized-light", BgPrimary: Hex("#fdf6e3"), BgSecondary: Hex("#eee8d5"),
	BgTertiary: Hex("#eee8d5"), Border: Hex("#93a1a1"), TextPrimary: Hex("#657b83"),
	TextSecondary: Hex("#586e75"), TextMuted: Hex("#93a1a1"), Accent: Hex("#268bd2"),
	SliderFill: Hex("#b58900"), SliderTrack: Hex("#93a1a1"), ValueText: Hex("#859900"),
	Success: Hex("#859900"), Warning: Hex("#b58900"), Error: Hex("#dc322f"),
}

var Kanagawa = Theme{
	Name: "kanagawa", BgPrimary: Hex("#1f1f28"), BgSecondary: Hex("#2a2a37"),
	BgTertiary: Hex("#363646"), Border: Hex("#54546d"), TextPrimary: Hex("#dcd7ba"),
	TextSecondary: Hex("#c8c093"), TextMuted: Hex("#727169"), Accent: Hex("#7e9cd8"),
	SliderFill: Hex("#e6c384"), SliderTrack: Hex("#54546d"), ValueText: Hex("#98bb6c"),
	Success: Hex("#98bb6c"), Warning: Hex("#ff9e3b"), Error: Hex("#c34043"),
}

var Everforest = Theme{
	Name: "everforest", BgPrimary: Hex("#2d353b"), BgSecondary: Hex("#343f44"),
	BgTertiary: Hex("#3d484d"), Border: Hex("#475258"), TextPrimary: Hex("#d3c6aa"),
	TextSecondary: Hex("#9da9a0"), TextMuted: Hex("#7a8478"), Accent: Hex("#7fbbb3"),
	SliderFill: Hex("#dbbc7f"), SliderTrack: Hex("#475258"), ValueText: Hex("#a7c080"),
	Success: Hex("#a7c080"), Warning: Hex("#dbbc7f"), Error: Hex("#e67e80"),
}

var Nightfox = Theme{
	Name: "nightfox", BgPrimary: Hex("#192330"), BgSecondary: Hex("#212e3f"),
	BgTertiary: Hex("#29394f"), Border: Hex("#39506d"), TextPrimary: Hex("#cdcecf"),
	TextSecondary: Hex("#aeafb0"), TextMuted: Hex("#71839b"), Accent: Hex("#719cd6"),
	SliderFill: Hex("#dbc074"), SliderTrack: Hex("#39506d"), ValueText: Hex("#81b29a"),
	Success: Hex("#81b29a"), Warning: Hex("#dbc074"), Error: Hex("#c94f6d"),
}

var Synthwave84 = Theme{
	Name: "synthwave-84", BgPrimary: Hex("#262335"), BgSecondary: Hex("#2a2139"),
	BgTertiary: Hex("#34294f"), Border: Hex("#495495"), TextPrimary: Hex("#ffffff"),
	TextSecondary: Hex("#bbbbbb"), TextMuted: Hex("#848bbd"), Accent: Hex("#ff7edb"),
	SliderFill: Hex("#fede5d"), SliderTrack: Hex("#495495"), ValueText: Hex("#72f1b8"),
	Success: Hex("#72f1b8"), Warning: Hex("#fede5d"), Error: Hex("#fe4450"),
}

var AyuDark = Theme{
	Name: "ayu-dark", BgPrimary: Hex("#0d1017"), BgSecondary: Hex("#131721"),
	BgTertiary: Hex("#1a1f29"), Border: Hex("#2d333b"), TextPrimary: Hex("#bfbdb6"),
	TextSecondary: Hex("#9a9a9a"), TextMuted: Hex("#636a72"), Accent: Hex("#e6b450"),
	SliderFill: Hex("#ffb454"), SliderTrack: Hex("#2d333b"), ValueText: Hex("#aad94c"),
	Success: Hex("#aad94c"), Warning: Hex("#ffb454"), Error: Hex("#d95757"),
}

var AyuMirage = Theme{
	Name: "ayu-mirage", BgPrimary: Hex("#1f2430"), BgSecondary: Hex("#242936"),
	BgTertiary: Hex("#2a303c"), Border: Hex("#3d4455"), TextPrimary: Hex("#cbccc6"),
	TextSecondary: Hex("#a6a7a8"), TextMuted: Hex("#707a8c"), Accent: Hex("#ffcc66"),
	SliderFill: Hex("#ffa759"), SliderTrack: Hex("#3d4455"), ValueText: Hex("#bae67e"),
	Success: Hex("#bae67e"), Warning: Hex("#ffd580"), Error: Hex("#f28779"),
}

var AyuLight = Theme{
	Name: "ayu-light", BgPrimary: Hex("#fcfcfc"), BgSecondary: Hex("#f3f4f5"),
	BgTertiary: Hex("#e7e8e9"), Border: Hex("#d3d4d5"), TextPrimary: Hex("#5c6166"),
	TextSecondary: Hex("#787b80"), TextMuted: Hex("#abb0b6"), Accent: Hex("#f2ae49"),
	SliderFill: Hex("#fa8d3e"), SliderTrack: Hex("#d3d4d5"), ValueText: Hex("#86b300"),
	Success: Hex("#86b300"), Warning: Hex("#f2ae49"), Error: Hex("#e65050"),
}

var Moonlight = Theme{
	Name: "moonlight", BgPrimary: Hex("#222436"), BgSecondary: Hex("#1e2030"),
	BgTertiary: Hex("#2f334d"), Border: Hex("#444a73"), TextPrimary: Hex("#c8d3f5"),
	TextSecondary: Hex("#b4c2f0"), TextMuted: Hex("#636da6"), Accent: Hex("#82aaff"),
	SliderFill: Hex("#ffc777"), SliderTrack: Hex("#444a73"), ValueText: Hex("#c3e88d"),
	Success: Hex("#c3e88d"), Warning: Hex("#ffc777"), Error: Hex("#ff757f"),
}

var Vesper = Theme{
	Name: "vesper", BgPrimary: Hex("#101010"), BgSecondary: Hex("#1a1a1a"),
	BgTertiary: Hex("#232323"), Border: Hex("#333333"), TextPrimary: Hex("#b7b7b7"),
	TextSecondary: Hex("#8b8b8b"), TextMuted: Hex("#555555"), Accent: Hex("#ffc799"),
	SliderFill: Hex("#ffc799"), SliderTrack: Hex("#333333"), ValueText: Hex("#99ffe4"),
	Success: Hex("#99ffe4"), Warning: Hex("#ffc799"), Error: Hex("#ff6f6f"),
}

var Oxocarbon = Theme{
	Name: "oxocarbon", BgPrimary: Hex("#161616"), BgSecondary: Hex("#262626"),
	BgTertiary: Hex("#393939"), Border: Hex("#525252"), TextPrimary: Hex("#f2f4f8"),
	TextSecondary: Hex("#dde1e6"), TextMuted: Hex("#697077"), Accent: Hex("#78a9ff"),
	SliderFill: Hex("#be95ff"), SliderTrack: Hex("#525252"), ValueText: Hex("#42be65"),
	Success: Hex("#42be65"), Warning: Hex("#be95ff"), Error: Hex("#ee5396"),
}

var Palenight = Theme{
	Name: "palenight", BgPrimary: Hex("#292d3e"), BgSecondary: Hex("#1b1e2b"),
	BgTertiary: Hex("#34324a"), Border: Hex("#4e4f6e"), TextPrimary: Hex("#a6accd"),
	TextSecondary: Hex("#959dcb"), TextMuted: Hex("#676e95"), Accent: Hex("#82aaff"),
	SliderFill: Hex("#ffcb6b"), SliderTrack: Hex("#4e4f6e"), ValueText: Hex("#c3e88d"),
	Success: Hex("#c3e88d"), Warning: Hex("#ffcb6b"), Error: Hex("#f07178"),
}

var SnazzyLight = Theme{
	Name: "snazzy-light", BgPrimary: Hex("#f9f9f9"), BgSecondary: Hex("#f0f0f0"),
	BgTertiary: Hex("#e5e5e5"), Border: Hex("#c8c8c8"), TextPrimary: Hex("#565869"),
	TextSecondary: Hex("#75778b"), TextMuted: Hex("#a1a3b0"), Accent: Hex("#2a7bde"),
	SliderFill: Hex("#e2760b"), SliderTrack: Hex("#c8c8c8"), ValueText: Hex("#29a143"),
	Success: Hex("#29a143"), Warning: Hex("#e2760b"), Error: Hex("#d92d20"),
}

var Horizon = Theme{
	Name: "horizon", BgPrimary: Hex("#1c1e26"), BgSecondary: Hex("#232530"),
	BgTertiary: Hex("#2e303e"), Border: Hex("#3d405b"), TextPrimary: Hex("#d5d8da"),
	TextSecondary: Hex("#bbbbbb"), TextMuted: Hex("#6c6f93"), Accent: Hex("#e95678"),
	SliderFill: Hex("#fab795"), SliderTrack: Hex("#3d405b"), ValueText: Hex("#09f7a0"),
	Success: Hex("#09f7a0"), Warning: Hex("#fab795"), Error: Hex("#e95678"),
}

var Andromeda = Theme{
	Name: "andromeda", BgPrimary: Hex("#23262e"), BgSecondary: Hex("#1e2025"),
	BgTertiary: Hex("#2b2d37"), Border: Hex("#3b3e4a"), TextPrimary: Hex("#d5ced9"),
	TextSecondary: Hex("#bbb6c0"), TextMuted: Hex("#665e6e"), Accent: Hex("#00e8c6"),
	SliderFill: Hex("#ffe66d"), SliderTrack: Hex("#3b3e4a"), ValueText: Hex("#96e072"),
	Success: Hex("#96e072"), Warning: Hex("#ffe66d"), Error: Hex("#ee5d43"),
}

var Poimandres = Theme{
	Name: "poimandres", BgPrimary: Hex("#1b1e28"), BgSecondary: Hex("#171922"),
	BgTertiary: Hex("#252b37"), Border: Hex("#303340"), TextPrimary: Hex("#e4f0fb"),
	TextSecondary: Hex("#a6accd"), TextMuted: Hex("#767c9d"), Accent: Hex("#add7ff"),
	SliderFill: Hex("#fffac2"), SliderTrack: Hex("#303340"), ValueText: Hex("#5de4c7"),
	Success: Hex("#5de4c7"), Warning: Hex("#fffac2"), Error: Hex("#d0679d"),
}
