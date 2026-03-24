package system

import (
	"context"
	"fmt"
	"os/exec"
)

// SetGammaBrightness simulates brightness by adjusting the display gamma ramp.
// percent: 0–100, mapped to gamma value 0.0–1.0.
// displayID: CGDirectDisplayID (use 0 for main display).
func SetGammaBrightness(displayID uint32, percent int) error {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	val := float64(percent) / 100.0

	// Use osascript with multiple -e flags to invoke CoreGraphics via ObjC bridge
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "osascript",
		"-e", `use framework "CoreGraphics"`,
		"-e", fmt.Sprintf(`set displayID to %d`, displayID),
		"-e", fmt.Sprintf(`current application's CGSetDisplayTransferByFormula(displayID, 0, %.4f, 1, 0, %.4f, 1, 0, %.4f, 1)`, val, val, val),
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("gamma set failed: %w (output: %s)", err, string(out))
	}
	return nil
}
