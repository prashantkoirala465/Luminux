package sections

import (
	"github.com/prashantkoirala465/luminux/internal/components"
	"github.com/prashantkoirala465/luminux/internal/system"
	"github.com/prashantkoirala465/luminux/internal/theme"
)

// DisplaysModel manages the display brightness controls.
type DisplaysModel struct {
	Displays     []system.Display
	FocusedIndex int
	SliderWidth  int
}

// NewDisplaysModel creates the displays section from detected displays.
func NewDisplaysModel(dm *system.DisplayManager) DisplaysModel {
	return DisplaysModel{
		Displays:    dm.GetAll(),
		SliderWidth: 30,
	}
}

// FocusedCount returns the number of focusable items.
func (m DisplaysModel) FocusedCount() int {
	count := 0
	for _, d := range m.Displays {
		if d.Type != system.DisplayOffline {
			count++
		}
	}
	return count
}

// NavUp moves focus up.
func (m *DisplaysModel) NavUp() {
	if m.FocusedIndex > 0 {
		m.FocusedIndex--
	}
}

// NavDown moves focus down.
func (m *DisplaysModel) NavDown() {
	max := len(m.Displays) - 1
	if m.FocusedIndex < max {
		m.FocusedIndex++
	}
}

// AdjustFocused changes the focused display's brightness by delta.
func (m *DisplaysModel) AdjustFocused(dm *system.DisplayManager, delta int) {
	if m.FocusedIndex < 0 || m.FocusedIndex >= len(m.Displays) {
		return
	}
	d := &m.Displays[m.FocusedIndex]
	newVal := d.Brightness + delta
	if newVal < 0 {
		newVal = 0
	}
	if newVal > 100 {
		newVal = 100
	}
	err := dm.SetBrightness(m.FocusedIndex, newVal)
	if err != nil {
		d.Error = err.Error()
	} else {
		d.Brightness = newVal
		d.Error = ""
	}
}

// SetFocused sets the focused display's brightness to an absolute value.
func (m *DisplaysModel) SetFocused(dm *system.DisplayManager, percent int) {
	if m.FocusedIndex < 0 || m.FocusedIndex >= len(m.Displays) {
		return
	}
	d := &m.Displays[m.FocusedIndex]
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	err := dm.SetBrightness(m.FocusedIndex, percent)
	if err != nil {
		d.Error = err.Error()
	} else {
		d.Brightness = percent
		d.Error = ""
	}
}

// RefreshDisplays re-reads display data from the system.
func (m *DisplaysModel) RefreshDisplays(dm *system.DisplayManager) {
	dm.Refresh()
	m.Displays = dm.GetAll()
	if m.FocusedIndex >= len(m.Displays) {
		m.FocusedIndex = 0
	}
}

// View renders the displays section.
func (m DisplaysModel) View(t theme.Theme, width int) string {
	var result string
	for i, d := range m.Displays {
		s := components.SliderModel{
			Label:   d.Name,
			Tag:     d.Type.String(),
			Value:   d.Brightness,
			Focused: i == m.FocusedIndex,
			Width:   m.SliderWidth,
			Error:   d.Error,
		}
		if i > 0 {
			result += "\n\n"
		}
		result += s.View(t)
	}
	if len(m.Displays) == 0 {
		result = "  No displays detected. Press r to re-scan."
	}
	return result
}
