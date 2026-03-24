package app

import (
	"time"

	tea "charm.land/bubbletea/v2"
	lipgloss "charm.land/lipgloss/v2"
	"github.com/prashantkoirala/luminux/internal/components"
	"github.com/prashantkoirala/luminux/internal/config"
	"github.com/prashantkoirala/luminux/internal/sections"
	"github.com/prashantkoirala/luminux/internal/system"
	"github.com/prashantkoirala/luminux/internal/theme"
)

// pollTickMsg is sent on each poll interval.
type pollTickMsg time.Time

// Model is the root application model.
type Model struct {
	// Core state
	Config  *config.Manager
	Theme   theme.Theme
	VimMode bool
	Width   int
	Height  int

	// Installer (pre-main UI)
	Installer  InstallerModel
	Installing bool

	// Display manager
	DisplayMgr *system.DisplayManager

	// Sections
	Sidebar   components.SidebarModel
	Displays  sections.DisplaysModel
	Audio     sections.AudioModel
	Settings  sections.SettingsModel
	StatusBar components.StatusBarModel
	Help      components.HelpModel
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
		Sidebar:    components.NewSidebar(),
		Audio:      sections.NewAudioModel(),
		Settings:   sections.NewSettingsModel(cfg.Path()),
		StatusBar:  components.StatusBarModel{VimMode: vimMode, ThemeName: t.Name},
		Help:       components.HelpModel{VimMode: vimMode},
	}

	// If all deps already installed, initialize display manager immediately
	if installer.Done {
		m.DisplayMgr = system.NewDisplayManager()
		m.Displays = sections.NewDisplaysModel(m.DisplayMgr)
	}

	return m
}

func (m Model) Init() tea.Cmd {
	if m.Installing {
		return m.Installer.StartInstalls()
	}
	return tea.Batch(pollTick(m.Config.Get().PollInterval))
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
		m.StatusBar.Width = msg.Width
		// Update slider widths based on available space
		sliderW := msg.Width - m.Sidebar.Width - 12 // padding + brackets + value
		if sliderW < 10 {
			sliderW = 10
		}
		if sliderW > 60 {
			sliderW = 60
		}
		m.Displays.SliderWidth = sliderW
		m.Audio.SliderWidth = sliderW
		return m, nil

	case InstallMsg:
		m.Installer.Update(msg)
		if m.Installer.Done {
			m.Installing = false
			// Initialize display manager now that deps are available
			m.DisplayMgr = system.NewDisplayManager()
			m.Displays = sections.NewDisplaysModel(m.DisplayMgr)
			// Check for permissions errors on brightness reads
			_, err := system.GetBuiltinBrightness()
			if err != nil && system.IsPermissionError(err) {
				m.Installer.PermissionError = true
				m.Installing = true // stay on installer screen
				return m, nil
			}
			return m, pollTick(m.Config.Get().PollInterval)
		}
		return m, nil

	case pollTickMsg:
		if m.DisplayMgr != nil {
			m.Displays.RefreshDisplays(m.DisplayMgr)
		}
		return m, pollTick(m.Config.Get().PollInterval)

	case tea.KeyPressMsg:
		// Quit always works
		if msg.String() == "q" && !m.Help.Visible {
			m.Config.Flush()
			return m, tea.Quit
		}

		// Installing — only allow quit
		if m.Installing {
			return m, nil
		}

		// Help overlay captures all keys except ? and q
		if m.Help.Visible {
			if msg.String() == "?" || msg.String() == "escape" {
				m.Help.Visible = false
			}
			return m, nil
		}

		action := ResolveAction(msg, m.VimMode)
		return m.handleAction(action, msg)

	case tea.MouseClickMsg:
		return m.handleMouseClick(msg)

	case tea.MouseWheelMsg:
		return m.handleMouseWheel(msg)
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

	case ActionNextSection:
		next := (int(m.Sidebar.Active) + 1) % 3
		m.Sidebar.Active = components.Section(next)
		return m, nil

	case ActionCycleTheme:
		newTheme := theme.NextTheme(m.Theme.Name)
		m.Theme = newTheme
		m.StatusBar.ThemeName = newTheme.Name
		m.Config.Update(func(c *config.Config) {
			c.Theme = newTheme.Name
		})
		return m, nil

	case ActionNavUp:
		switch m.Sidebar.Active {
		case components.SectionDisplays:
			m.Displays.NavUp()
		case components.SectionSettings:
			m.Settings.NavUp()
		}
		return m, nil

	case ActionNavDown:
		switch m.Sidebar.Active {
		case components.SectionDisplays:
			m.Displays.NavDown()
		case components.SectionSettings:
			m.Settings.NavDown()
		}
		return m, nil

	case ActionDecrease:
		// Settings section: h/l or <-/-> toggles input mode when focused on input mode row
		if m.Sidebar.Active == components.SectionSettings && m.Settings.FocusedIndex == 1 {
			m.VimMode = !m.VimMode
			m.Help.VimMode = m.VimMode
			m.StatusBar.VimMode = m.VimMode
			mode := "vim"
			if !m.VimMode {
				mode = "standard"
			}
			m.Config.Update(func(c *config.Config) {
				c.InputMode = mode
			})
			return m, nil
		}
		return m.adjustCurrent(-1), nil

	case ActionIncrease:
		if m.Sidebar.Active == components.SectionSettings && m.Settings.FocusedIndex == 1 {
			m.VimMode = !m.VimMode
			m.Help.VimMode = m.VimMode
			m.StatusBar.VimMode = m.VimMode
			mode := "vim"
			if !m.VimMode {
				mode = "standard"
			}
			m.Config.Update(func(c *config.Config) {
				c.InputMode = mode
			})
			return m, nil
		}
		return m.adjustCurrent(1), nil

	case ActionDecreaseLarge:
		return m.adjustCurrent(-10), nil

	case ActionIncreaseLarge:
		return m.adjustCurrent(10), nil

	case ActionQuickSet:
		val := QuickSetValue(msg.String())
		if val >= 0 {
			return m.setCurrent(val), nil
		}
		return m, nil

	case ActionToggleMute:
		if m.Sidebar.Active == components.SectionAudio {
			m.Audio.ToggleMute()
			m.Config.Update(func(c *config.Config) {
				c.Audio.LastMuted = m.Audio.Muted
			})
		}
		return m, nil

	case ActionRefresh:
		if m.DisplayMgr != nil {
			m.Displays.RefreshDisplays(m.DisplayMgr)
		}
		return m, nil
	}

	return m, nil
}

func (m Model) adjustCurrent(delta int) Model {
	switch m.Sidebar.Active {
	case components.SectionDisplays:
		if m.DisplayMgr != nil {
			m.Displays.AdjustFocused(m.DisplayMgr, delta)
			m.saveDisplayConfig()
		}
	case components.SectionAudio:
		m.Audio.Adjust(delta)
		m.Config.Update(func(c *config.Config) {
			c.Audio.LastVolume = m.Audio.Volume
		})
	}
	return m
}

func (m Model) setCurrent(percent int) Model {
	switch m.Sidebar.Active {
	case components.SectionDisplays:
		if m.DisplayMgr != nil {
			m.Displays.SetFocused(m.DisplayMgr, percent)
			m.saveDisplayConfig()
		}
	case components.SectionAudio:
		m.Audio.SetVolume(percent)
		m.Config.Update(func(c *config.Config) {
			c.Audio.LastVolume = m.Audio.Volume
		})
	}
	return m
}

func (m Model) saveDisplayConfig() {
	m.Config.Update(func(c *config.Config) {
		for _, d := range m.Displays.Displays {
			c.Displays[d.Name] = config.DisplayConfig{
				LastBrightness: d.Brightness,
				DDCID:          d.ID,
			}
		}
	})
}

func (m Model) handleMouseClick(msg tea.MouseClickMsg) (tea.Model, tea.Cmd) {
	// Mouse click handling for sidebar section switching
	// Will be refined based on actual coordinates
	return m, nil
}

func (m Model) handleMouseWheel(msg tea.MouseWheelMsg) (tea.Model, tea.Cmd) {
	// Scroll wheel adjusts focused control by 1%
	return m, nil
}

func (m Model) View() tea.View {
	if m.Installing {
		v := tea.NewView(m.Installer.View(m.Theme))
		v.AltScreen = true
		return v
	}

	// Help overlay takes over the entire screen
	if m.Help.Visible {
		v := tea.NewView(m.Help.View(m.Theme))
		v.AltScreen = true
		v.MouseMode = tea.MouseModeCellMotion
		return v
	}

	// Main layout
	contentHeight := m.Height - 1 // 1 for status bar
	if contentHeight < 1 {
		contentHeight = 1
	}

	collapsed := m.Width < 60

	// Sidebar
	sidebar := m.Sidebar.View(m.Theme, contentHeight, collapsed)

	// Main panel content based on active section
	var mainContent string
	switch m.Sidebar.Active {
	case components.SectionDisplays:
		mainContent = m.Displays.View(m.Theme, m.Width-m.Sidebar.Width)
	case components.SectionAudio:
		mainContent = m.Audio.View(m.Theme, m.Width-m.Sidebar.Width)
	case components.SectionSettings:
		mainContent = m.Settings.View(m.Theme, m.Config.Get(), m.Width-m.Sidebar.Width)
	}

	// Main panel styling
	mainStyle := lipgloss.NewStyle().
		Background(m.Theme.BgPrimary).
		Foreground(m.Theme.TextPrimary).
		Padding(1, 2).
		Width(m.Width - m.Sidebar.Width).
		Height(contentHeight)

	main := mainStyle.Render(mainContent)

	// Compose layout
	body := lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main)
	statusBar := m.StatusBar.View(m.Theme)

	screen := lipgloss.JoinVertical(lipgloss.Left, body, statusBar)

	v := tea.NewView(screen)
	v.AltScreen = true
	v.MouseMode = tea.MouseModeCellMotion
	return v
}
