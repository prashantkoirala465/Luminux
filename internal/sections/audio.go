package sections

import (
	"github.com/prashantkoirala465/luminux/internal/components"
	"github.com/prashantkoirala465/luminux/internal/system"
	"github.com/prashantkoirala465/luminux/internal/theme"
)

// AudioModel manages the volume control.
type AudioModel struct {
	Volume      int
	Muted       bool
	SliderWidth int
	Error       string
}

// NewAudioModel creates the audio section with live system values.
func NewAudioModel() AudioModel {
	state, err := system.GetVolume()
	m := AudioModel{
		Volume:      state.Volume,
		Muted:       state.Muted,
		SliderWidth: 30,
	}
	if err != nil {
		m.Error = err.Error()
	}
	return m
}

// Adjust changes volume by delta.
func (m *AudioModel) Adjust(delta int) {
	newVal := m.Volume + delta
	if newVal < 0 {
		newVal = 0
	}
	if newVal > 100 {
		newVal = 100
	}
	if err := system.SetVolume(newVal); err != nil {
		m.Error = err.Error()
		return
	}
	m.Volume = newVal
	m.Error = ""
}

// SetVolume sets volume to absolute value.
func (m *AudioModel) SetVolume(percent int) {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	if err := system.SetVolume(percent); err != nil {
		m.Error = err.Error()
		return
	}
	m.Volume = percent
	m.Error = ""
}

// ToggleMute toggles the mute state.
func (m *AudioModel) ToggleMute() {
	newMuted := !m.Muted
	if err := system.SetMute(newMuted); err != nil {
		m.Error = err.Error()
		return
	}
	m.Muted = newMuted
	m.Error = ""
}

// View renders the audio section.
func (m AudioModel) View(t theme.Theme, width int) string {
	s := components.SliderModel{
		Label:   "System Volume",
		Tag:     "",
		Value:   m.Volume,
		Focused: true, // always focused when in audio section
		Width:   m.SliderWidth,
		Muted:   m.Muted,
		Error:   m.Error,
	}
	return s.View(t)
}
