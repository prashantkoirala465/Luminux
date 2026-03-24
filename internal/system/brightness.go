package system

import (
	"context"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const cmdTimeout = 3 * time.Second

// BrightnessDisplay represents a display with brightness info.
type BrightnessDisplay struct {
	ID         int
	Name       string
	Brightness float64 // 0.0–1.0
	Builtin    bool
}

// helperPath finds the brightness-helper binary next to the main executable.
func helperPath() string {
	exe, err := exec.LookPath("brightness-helper")
	if err == nil {
		return exe
	}
	// Try relative to current binary
	if self, err := exec.LookPath("luminux"); err == nil {
		dir := filepath.Dir(self)
		candidate := filepath.Join(dir, "helpers", "brightness-helper")
		if _, err := exec.LookPath(candidate); err == nil {
			return candidate
		}
		// Try same directory
		candidate = filepath.Join(dir, "brightness-helper")
		if _, err := exec.LookPath(candidate); err == nil {
			return candidate
		}
	}
	// Fallback: try relative to working directory
	return filepath.Join("helpers", "brightness-helper")
}

// GetBuiltinBrightness lists all displays and their brightness using our Swift helper.
// Falls back to the brightness CLI if the helper isn't available.
func GetBuiltinBrightness() ([]BrightnessDisplay, error) {
	if runtime.GOOS != "darwin" {
		return nil, fmt.Errorf("unsupported OS: %s", runtime.GOOS)
	}

	helper := helperPath()
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, helper, "list").Output()
	if err != nil {
		// Fall back to old brightness CLI
		return getBuiltinBrightnessLegacy()
	}

	var displays []BrightnessDisplay
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.Contains(line, "error") {
			continue
		}
		// Parse: "1 0.77 builtin main"
		parts := strings.Fields(line)
		if len(parts) < 3 {
			continue
		}
		id, _ := strconv.Atoi(parts[0])
		brightness, _ := strconv.ParseFloat(parts[1], 64)
		builtin := parts[2] == "builtin"

		name := "External Display"
		if builtin {
			name = "Built-in Display"
		}

		displays = append(displays, BrightnessDisplay{
			ID:         id,
			Name:       name,
			Brightness: brightness,
			Builtin:    builtin,
		})
	}
	return displays, nil
}

// getBuiltinBrightnessLegacy tries the old brightness CLI as a fallback.
func getBuiltinBrightnessLegacy() ([]BrightnessDisplay, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, "brightness", "-l").Output()
	if err != nil {
		return nil, fmt.Errorf("brightness -l: %w", err)
	}

	var displays []BrightnessDisplay
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var d BrightnessDisplay
		if _, err := fmt.Sscanf(line, "display %d: brightness %f", &d.ID, &d.Brightness); err == nil {
			d.Name = fmt.Sprintf("Display %d", d.ID)
			d.Builtin = true
			displays = append(displays, d)
		}
	}
	return displays, nil
}

// SetBuiltinBrightness sets brightness for a display. Value 0–100 mapped to 0.0–1.0.
func SetBuiltinBrightness(displayID int, percent int) error {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	val := float64(percent) / 100.0

	helper := helperPath()
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()

	err := exec.CommandContext(ctx, helper, "set", strconv.Itoa(displayID), fmt.Sprintf("%.4f", val)).Run()
	if err != nil {
		// Fallback to old brightness CLI
		ctx2, cancel2 := context.WithTimeout(context.Background(), cmdTimeout)
		defer cancel2()
		return exec.CommandContext(ctx2, "brightness", "-d", strconv.Itoa(displayID), fmt.Sprintf("%.6f", val)).Run()
	}
	return nil
}
