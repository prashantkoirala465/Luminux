package system

import (
	"context"
	"fmt"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var ddcBrightnessRegex = regexp.MustCompile(`current:\s*(\d+)`)

// DDCDisplay represents an external display controlled via DDC/CI.
type DDCDisplay struct {
	ID         int
	Name       string
	Brightness int // 0–100
}

// GetDDCBrightness reads brightness from an external display via ddcctl.
// Retries up to 2 times on failure.
func GetDDCBrightness(displayID int) (int, error) {
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(100 * time.Millisecond)
		}
		ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
		out, err := exec.CommandContext(ctx, "ddcctl", "-d", strconv.Itoa(displayID), "-b", "?").CombinedOutput()
		cancel()
		if err != nil {
			lastErr = fmt.Errorf("ddcctl -d %d -b ?: %w", displayID, err)
			continue
		}
		matches := ddcBrightnessRegex.FindStringSubmatch(string(out))
		if len(matches) >= 2 {
			val, _ := strconv.Atoi(matches[1])
			return val, nil
		}
		lastErr = fmt.Errorf("ddcctl -d %d: could not parse brightness from: %s", displayID, strings.TrimSpace(string(out)))
	}
	return 0, lastErr
}

// SetDDCBrightness sets brightness on an external display via ddcctl.
// Retries up to 2 times on failure.
func SetDDCBrightness(displayID int, percent int) error {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	var lastErr error
	for attempt := 0; attempt < 3; attempt++ {
		if attempt > 0 {
			time.Sleep(100 * time.Millisecond)
		}
		ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
		err := exec.CommandContext(ctx, "ddcctl", "-d", strconv.Itoa(displayID), "-b", strconv.Itoa(percent)).Run()
		cancel()
		if err == nil {
			return nil
		}
		lastErr = err
	}
	return fmt.Errorf("ddcctl set brightness failed after 3 attempts: %w", lastErr)
}

// ProbeDDCDisplays probes for external displays by querying ddcctl IDs 1–10.
// Stops after 3 consecutive failures.
func ProbeDDCDisplays() []DDCDisplay {
	var displays []DDCDisplay
	consecutiveFails := 0

	for id := 1; id <= 10; id++ {
		brightness, err := GetDDCBrightness(id)
		if err != nil {
			consecutiveFails++
			if consecutiveFails >= 3 {
				break
			}
			continue
		}
		consecutiveFails = 0
		displays = append(displays, DDCDisplay{
			ID:         id,
			Name:       fmt.Sprintf("External Display %d", id),
			Brightness: brightness,
		})
	}
	return displays
}
