package system

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
)

// DisplayType indicates how brightness is controlled.
type DisplayType int

const (
	DisplayBuiltin    DisplayType = iota // brightness CLI
	DisplayDDC                           // ddcctl
	DisplayGamma                         // gamma fallback
	DisplayOffline                       // disconnected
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
		return "Disconnected"
	default:
		return "Unknown"
	}
}

// Display represents a detected display.
type Display struct {
	Name       string
	Type       DisplayType
	ID         int     // Tool-specific ID (brightness or ddcctl)
	Brightness int     // 0–100
	Error      string  // Non-empty if last operation failed
}

// SystemDisplay holds canonical display info from system_profiler.
type SystemDisplay struct {
	Name     string
	Serial   string
	Builtin  bool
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

// getSystemDisplays parses system_profiler SPDisplaysDataType for canonical display names.
var displayNameRegex = regexp.MustCompile(`^\s{8}(\S.+):$`)

func getSystemDisplays() []SystemDisplay {
	ctx, cancel := context.WithTimeout(context.Background(), 5*cmdTimeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, "system_profiler", "SPDisplaysDataType").Output()
	if err != nil {
		return nil
	}

	var displays []SystemDisplay
	lines := strings.Split(string(out), "\n")
	for i, line := range lines {
		matches := displayNameRegex.FindStringSubmatch(line)
		if len(matches) >= 2 {
			name := strings.TrimSpace(matches[1])
			builtin := false
			// Check subsequent lines for "Connection Type: Internal"
			for j := i + 1; j < len(lines) && j < i+15; j++ {
				if strings.Contains(lines[j], "Connection Type: Internal") ||
					strings.Contains(lines[j], "Display Type: Built-In") {
					builtin = true
					break
				}
				// Stop at next display entry
				if displayNameRegex.MatchString(lines[j]) {
					break
				}
			}
			displays = append(displays, SystemDisplay{Name: name, Builtin: builtin})
		}
	}
	return displays
}

// Refresh re-detects all connected displays.
func (dm *DisplayManager) Refresh() {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	var displays []Display

	// Get canonical display names from system_profiler
	sysDisplays := getSystemDisplays()

	// Built-in displays via brightness CLI
	builtins, err := GetBuiltinBrightness()
	if err == nil {
		for _, b := range builtins {
			name := b.Name // fallback: "Display 0"
			// Try to match with system_profiler names
			for _, sd := range sysDisplays {
				if sd.Builtin {
					name = sd.Name
					break
				}
			}
			displays = append(displays, Display{
				Name:       name,
				Type:       DisplayBuiltin,
				ID:         b.ID,
				Brightness: int(b.Brightness * 100),
			})
		}
	}

	// External displays via DDC — match names from system_profiler
	externals := ProbeDDCDisplays()
	externalSysDisplays := []SystemDisplay{}
	for _, sd := range sysDisplays {
		if !sd.Builtin {
			externalSysDisplays = append(externalSysDisplays, sd)
		}
	}
	for i, e := range externals {
		name := e.Name // fallback: "External Display 1"
		if i < len(externalSysDisplays) {
			name = externalSysDisplays[i].Name
		}
		displays = append(displays, Display{
			Name:       name,
			Type:       DisplayDDC,
			ID:         e.ID,
			Brightness: e.Brightness,
		})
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
			// Fall back to gamma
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
