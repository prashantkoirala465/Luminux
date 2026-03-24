package app

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/prashantkoirala465/luminux/internal/components"
	"github.com/prashantkoirala465/luminux/internal/config"
	"github.com/prashantkoirala465/luminux/internal/system"
	"github.com/prashantkoirala465/luminux/internal/theme"
)

type pollTickMsg time.Time

// control is a single adjustable item in the flat control list.
type control struct {
	label    string
	tag      string // "Built-in", "DDC", etc.
	value    int    // 0-100
	muted    bool
	isVolume bool
	dispIdx  int // index into DisplayManager, -1 for volume
	errMsg   string
}

// Model is the root application model.
type Model struct {
	Config  *config.Manager
	Theme   theme.Theme
	VimMode bool
	Width   int
	Height  int

	Installer  InstallerModel
	Installing bool

	DisplayMgr *system.DisplayManager

	// Flat list of all controls (displays + volume)
	controls []control
	focused  int

	Help components.HelpModel
}

// New creates a new app model.
func New(cfg *config.Manager) Model {
	c := cfg.Get()
	t := theme.ThemeByName(c.Theme)
	vimMode := c.InputMode == "vim"

	installer := NewInstaller()

	m := Model{
		Config:     cfg,
		Theme:      t,
		VimMode:    vimMode,
		Installer:  installer,
		Installing: !installer.Done,
		Help:       components.HelpModel{VimMode: vimMode},
	}

	if installer.Done {
		m.DisplayMgr = system.NewDisplayManager()
		m.rebuildControls()
	}

	return m
}

// rebuildControls refreshes the flat control list from system state.
func (m *Model) rebuildControls() {
	var controls []control

	// Add all displays
	if m.DisplayMgr != nil {
		for i, d := range m.DisplayMgr.GetAll() {
			controls = append(controls, control{
				label:   d.Name,
				tag:     d.Type.String(),
				value:   d.Brightness,
				dispIdx: i,
				errMsg:  d.Error,
			})
		}
	}

	// Add volume
	vol, err := system.GetVolume()
	vc := control{
		label:    "Volume",
		tag:      "",
		value:    vol.Volume,
		muted:    vol.Muted,
		isVolume: true,
		dispIdx:  -1,
	}
	if err != nil {
		vc.errMsg = err.Error()
	}
	controls = append(controls, vc)

	m.controls = controls
	if m.focused >= len(controls) {
		m.focused = 0
	}
}

func (m Model) Init() tea.Cmd {
	if m.Installing {
		return m.Installer.StartInstalls()
	}
	return pollTick(m.Config.Get().PollInterval)
}

func pollTick(intervalSec int) tea.Cmd {
	return tea.Tick(time.Duration(intervalSec)*time.Second, func(t time.Time) tea.Msg {
		return pollTickMsg(t)
	})
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		m.Installer.Width = msg.Width
		m.Installer.Height = msg.Height
		m.Help.Width = msg.Width
		m.Help.Height = msg.Height
		return m, nil

	case InstallMsg:
		m.Installer.Update(msg)
		if m.Installer.Done {
			m.Installing = false
			m.DisplayMgr = system.NewDisplayManager()
			m.rebuildControls()
			_, err := system.GetBuiltinBrightness()
			if err != nil && system.IsPermissionError(err) {
				m.Installer.PermissionError = true
				m.Installing = true
				return m, nil
			}
			return m, pollTick(m.Config.Get().PollInterval)
		}
		return m, nil

	case pollTickMsg:
		if m.DisplayMgr != nil {
			m.DisplayMgr.Refresh()
			m.rebuildControls()
		}
		return m, pollTick(m.Config.Get().PollInterval)

	case tea.KeyPressMsg:
		if msg.String() == "q" && !m.Help.Visible {
			m.Config.Flush()
			return m, tea.Quit
		}
		if m.Installing {
			return m, nil
		}
		if m.Help.Visible {
			if msg.String() == "?" || msg.String() == "escape" {
				m.Help.Visible = false
			}
			return m, nil
		}
		action := ResolveAction(msg, m.VimMode)
		return m.handleAction(action, msg)

	case tea.MouseWheelMsg:
		// Scroll adjusts focused control
		if len(m.controls) > 0 && m.focused < len(m.controls) {
			delta := 1
			if msg.Button == tea.MouseWheelDown {
				delta = -1
			}
			m.adjustControl(m.focused, delta)
		}
		return m, nil
	}

	return m, nil
}

func (m Model) handleAction(action Action, msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch action {
	case ActionQuit:
		m.Config.Flush()
		return m, tea.Quit

	case ActionToggleHelp:
		m.Help.Visible = !m.Help.Visible
		return m, nil

	case ActionCycleTheme:
		newTheme := theme.NextTheme(m.Theme.Name)
		m.Theme = newTheme
		m.Config.Update(func(c *config.Config) { c.Theme = newTheme.Name })
		return m, nil

	case ActionNextSection:
		// Tab cycles through controls
		if len(m.controls) > 0 {
			m.focused = (m.focused + 1) % len(m.controls)
		}
		return m, nil

	case ActionNavUp:
		if m.focused > 0 {
			m.focused--
		}
		return m, nil

	case ActionNavDown:
		if m.focused < len(m.controls)-1 {
			m.focused++
		}
		return m, nil

	case ActionDecrease:
		m.adjustControl(m.focused, -1)
		return m, nil

	case ActionIncrease:
		m.adjustControl(m.focused, 1)
		return m, nil

	case ActionDecreaseLarge:
		m.adjustControl(m.focused, -10)
		return m, nil

	case ActionIncreaseLarge:
		m.adjustControl(m.focused, 10)
		return m, nil

	case ActionQuickSet:
		val := QuickSetValue(msg.String())
		if val >= 0 {
			m.setControl(m.focused, val)
		}
		return m, nil

	case ActionToggleMute:
		if m.focused < len(m.controls) && m.controls[m.focused].isVolume {
			newMuted := !m.controls[m.focused].muted
			if err := system.SetMute(newMuted); err == nil {
				m.controls[m.focused].muted = newMuted
				m.Config.Update(func(c *config.Config) { c.Audio.LastMuted = newMuted })
			}
		}
		return m, nil

	case ActionRefresh:
		if m.DisplayMgr != nil {
			m.DisplayMgr.Refresh()
			m.rebuildControls()
		}
		return m, nil
	}

	return m, nil
}

func (m *Model) adjustControl(idx, delta int) {
	if idx < 0 || idx >= len(m.controls) {
		return
	}
	c := &m.controls[idx]
	newVal := c.value + delta
	if newVal < 0 {
		newVal = 0
	}
	if newVal > 100 {
		newVal = 100
	}

	if c.isVolume {
		c.value = newVal // update UI immediately
		system.SetVolumeAsync(newVal) // fire-and-forget
		m.Config.Update(func(cfg *config.Config) { cfg.Audio.LastVolume = newVal })
	} else if m.DisplayMgr != nil {
		if err := m.DisplayMgr.SetBrightness(c.dispIdx, newVal); err == nil {
			c.value = newVal
			m.saveDisplayConfig()
		}
	}
}

func (m *Model) setControl(idx, percent int) {
	if idx < 0 || idx >= len(m.controls) {
		return
	}
	c := &m.controls[idx]
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	if c.isVolume {
		c.value = percent
		system.SetVolumeAsync(percent)
		m.Config.Update(func(cfg *config.Config) { cfg.Audio.LastVolume = percent })
	} else if m.DisplayMgr != nil {
		if err := m.DisplayMgr.SetBrightness(c.dispIdx, percent); err == nil {
			c.value = percent
			m.saveDisplayConfig()
		}
	}
}

func (m Model) saveDisplayConfig() {
	if m.DisplayMgr == nil {
		return
	}
	m.Config.Update(func(c *config.Config) {
		for _, d := range m.DisplayMgr.GetAll() {
			c.Displays[d.Name] = config.DisplayConfig{
				LastBrightness: d.Brightness,
				DDCID:          d.ID,
			}
		}
	})
}

func (m Model) View() tea.View {
	if m.Installing {
		v := tea.NewView(m.Installer.View(m.Theme))
		v.AltScreen = true
		return v
	}

	if m.Help.Visible {
		v := tea.NewView(m.Help.View(m.Theme))
		v.AltScreen = true
		return v
	}

	t := m.Theme

	// Title
	titleStyle := lipgloss.NewStyle().
		Foreground(t.Accent).
		Bold(true)

	themeTag := lipgloss.NewStyle().
		Foreground(t.TextMuted).
		Italic(true)

	modeTag := lipgloss.NewStyle().
		Foreground(t.Accent)

	modeStr := "VIM"
	if !m.VimMode {
		modeStr = "STD"
	}

	header := titleStyle.Render("luminux") + "  " +
		themeTag.Render(t.Name) + "  " +
		modeTag.Render(modeStr)

	// Controls
	var lines []string
	lines = append(lines, header)
	lines = append(lines, "")

	sliderWidth := m.Width - 22 // label + value + padding
	if sliderWidth < 10 {
		sliderWidth = 10
	}
	if sliderWidth > 50 {
		sliderWidth = 50
	}

	for i, c := range m.controls {
		s := components.SliderModel{
			Label:   c.label,
			Tag:     c.tag,
			Value:   c.value,
			Focused: i == m.focused,
			Width:   sliderWidth,
			Muted:   c.muted,
			Error:   c.errMsg,
		}
		lines = append(lines, s.View(t))
		if i < len(m.controls)-1 {
			lines = append(lines, "")
		}
	}

	if len(m.controls) == 0 {
		noDisp := lipgloss.NewStyle().Foreground(t.TextMuted)
		lines = append(lines, noDisp.Render("  No displays detected. Press r to re-scan."))
	}

	// Status line
	lines = append(lines, "")

	keyStyle := lipgloss.NewStyle().Foreground(t.TextMuted)
	accentKey := lipgloss.NewStyle().Foreground(t.Accent)
	sep := lipgloss.NewStyle().Foreground(t.Border).Render(" · ")

	var hints string
	if m.VimMode {
		hints = accentKey.Render("j/k") + keyStyle.Render(" nav") + sep +
			accentKey.Render("h/l") + keyStyle.Render(" adj") + sep +
			accentKey.Render("m") + keyStyle.Render(" mute") + sep +
			accentKey.Render("t") + keyStyle.Render(" theme") + sep +
			accentKey.Render("?") + keyStyle.Render(" help") + sep +
			accentKey.Render("q") + keyStyle.Render(" quit")
	} else {
		hints = accentKey.Render("↑↓") + keyStyle.Render(" nav") + sep +
			accentKey.Render("←→") + keyStyle.Render(" adj") + sep +
			accentKey.Render("m") + keyStyle.Render(" mute") + sep +
			accentKey.Render("t") + keyStyle.Render(" theme") + sep +
			accentKey.Render("?") + keyStyle.Render(" help") + sep +
			accentKey.Render("q") + keyStyle.Render(" quit")
	}
	lines = append(lines, hints)

	content := strings.Join(lines, "\n")

	// Box the content
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(t.Border).
		Padding(1, 2).
		Width(m.Width - 2)

	box := boxStyle.Render(content)

	// Center vertically
	screen := lipgloss.Place(m.Width, m.Height, lipgloss.Center, lipgloss.Center, box,
		lipgloss.WithWhitespaceStyle(lipgloss.NewStyle().Background(t.BgPrimary)),
	)

	v := tea.NewView(screen)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion

	// Debug: show control count
	_ = fmt.Sprintf("%d controls", len(m.controls))

	return v
}
