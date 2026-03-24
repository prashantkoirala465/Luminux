package system

import (
	"fmt"
	"strings"
	"sync"
)

// DisplayType indicates how brightness is controlled.
type DisplayType int

const (
	DisplayBuiltin DisplayType = iota // Swift helper / brightness CLI
	DisplayDDC                        // ddcctl
	DisplayGamma                      // gamma fallback
	DisplayOffline                    // disconnected
)

func (d DisplayType) String() string {
	switch d {
	case DisplayBuiltin:
		return "Built-in"
	case DisplayDDC:
		return "DDC"
	case DisplayGamma:
		return "Gamma"
	case DisplayOffline:
		return "Offline"
	default:
		return "Unknown"
	}
}

// Display represents a detected display.
type Display struct {
	Name       string
	Type       DisplayType
	ID         int    // Tool-specific ID
	Brightness int    // 0–100
	Error      string // Non-empty if last operation failed
}

// DisplayManager handles display detection and caching.
type DisplayManager struct {
	mu       sync.Mutex
	displays []Display
}

// NewDisplayManager creates a new manager and performs initial detection.
func NewDisplayManager() *DisplayManager {
	dm := &DisplayManager{}
	dm.Refresh()
	return dm
}

// Refresh re-detects all connected displays.
// Uses our Swift brightness-helper which is fast (~10ms) and returns
// display info including builtin/external status directly.
func (dm *DisplayManager) Refresh() {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	var displays []Display

	// Get displays from our Swift helper (fast, no system_profiler needed)
	builtins, err := GetBuiltinBrightness()
	if err == nil {
		for _, b := range builtins {
			displays = append(displays, Display{
				Name:       b.Name,
				Type:       DisplayBuiltin,
				ID:         b.ID,
				Brightness: int(b.Brightness * 100),
			})
		}
	}

	// Mark previously known displays that are now missing as offline
	for _, old := range dm.displays {
		found := false
		for _, d := range displays {
			if old.Name == d.Name {
				found = true
				break
			}
		}
		if !found && old.Type != DisplayOffline {
			old.Type = DisplayOffline
			old.Error = "disconnected"
			displays = append(displays, old)
		}
	}

	dm.displays = displays
}

// GetAll returns a copy of all detected displays.
func (dm *DisplayManager) GetAll() []Display {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	result := make([]Display, len(dm.displays))
	copy(result, dm.displays)
	return result
}

// SetBrightness sets brightness on a display by index.
func (dm *DisplayManager) SetBrightness(index int, percent int) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	if index < 0 || index >= len(dm.displays) {
		return fmt.Errorf("display index out of range: %d", index)
	}

	d := &dm.displays[index]
	var err error
	switch d.Type {
	case DisplayBuiltin:
		err = SetBuiltinBrightness(d.ID, percent)
	case DisplayDDC:
		err = SetDDCBrightness(d.ID, percent)
		if err != nil {
			d.Type = DisplayGamma
			err = SetGammaBrightness(0, percent)
		}
	case DisplayGamma:
		err = SetGammaBrightness(0, percent)
	case DisplayOffline:
		return fmt.Errorf("display is offline")
	}

	if err != nil {
		d.Error = err.Error()
		return err
	}
	d.Brightness = percent
	d.Error = ""
	return nil
}

// IsPermissionError checks if an error is likely a macOS permissions issue.
func IsPermissionError(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "not permitted") ||
		strings.Contains(s, "permission denied") ||
		strings.Contains(s, "Operation not permitted")
}
