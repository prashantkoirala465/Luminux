package system

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const cmdTimeout = 3 * time.Second

// BrightnessDisplay represents a display found by the brightness tool.
type BrightnessDisplay struct {
	ID         int
	Name       string
	Brightness float64 // 0.0–1.0
}

// GetBuiltinBrightness lists all displays and their brightness via `brightness -l`.
func GetBuiltinBrightness() ([]BrightnessDisplay, error) {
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
		// Parse lines like: "display 0: brightness 0.716797"
		var d BrightnessDisplay
		if _, err := fmt.Sscanf(line, "display %d: brightness %f", &d.ID, &d.Brightness); err == nil {
			d.Name = fmt.Sprintf("Display %d", d.ID)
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
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "brightness", "-d", strconv.Itoa(displayID), fmt.Sprintf("%.6f", val))
	return cmd.Run()
}
