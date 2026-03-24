package system

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// VolumeState holds the current volume and mute state.
type VolumeState struct {
	Volume int  // 0–100
	Muted  bool
}

// GetVolume reads the current system volume and mute state.
func GetVolume() (VolumeState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()

	// Get volume
	volOut, err := exec.CommandContext(ctx, "osascript", "-e", "output volume of (get volume settings)").Output()
	if err != nil {
		return VolumeState{}, fmt.Errorf("get volume: %w", err)
	}
	vol, _ := strconv.Atoi(strings.TrimSpace(string(volOut)))

	// Get mute state
	ctx2, cancel2 := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel2()
	muteOut, err := exec.CommandContext(ctx2, "osascript", "-e", "output muted of (get volume settings)").Output()
	if err != nil {
		return VolumeState{Volume: vol}, nil // non-fatal
	}
	muted := strings.TrimSpace(string(muteOut)) == "true"

	return VolumeState{Volume: vol, Muted: muted}, nil
}

// SetVolume sets the system output volume (0–100).
func SetVolume(percent int) error {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	return exec.CommandContext(ctx, "osascript", "-e", fmt.Sprintf("set volume output volume %d", percent)).Run()
}

// SetMute sets the system mute state.
func SetMute(muted bool) error {
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()
	val := "false"
	if muted {
		val = "true"
	}
	return exec.CommandContext(ctx, "osascript", "-e", fmt.Sprintf("set volume output muted %s", val)).Run()
}
