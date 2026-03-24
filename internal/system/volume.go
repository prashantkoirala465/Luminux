package system

import (
	"context"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"sync"
)

// VolumeState holds the current volume and mute state.
type VolumeState struct {
	Volume int  // 0–100
	Muted  bool
}

// volumeWriter serializes async volume writes to avoid races.
var volumeWriter struct {
	mu      sync.Mutex
	pending int  // latest requested volume (-1 = none)
	running bool
}

// GetVolume reads the current system volume and mute state.
func GetVolume() (VolumeState, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
	defer cancel()

	out, err := exec.CommandContext(ctx, "osascript", "-e",
		"set v to output volume of (get volume settings)\nset m to output muted of (get volume settings)\nreturn (v as text) & \",\" & (m as text)").Output()
	if err != nil {
		return VolumeState{}, fmt.Errorf("get volume: %w", err)
	}

	parts := strings.Split(strings.TrimSpace(string(out)), ",")
	vol := 0
	muted := false
	if len(parts) >= 1 {
		vol, _ = strconv.Atoi(strings.TrimSpace(parts[0]))
	}
	if len(parts) >= 2 {
		muted = strings.TrimSpace(parts[1]) == "true"
	}
	return VolumeState{Volume: vol, Muted: muted}, nil
}

// SetVolumeAsync sets volume in the background. The UI updates immediately;
// the actual osascript call happens asynchronously. Only the latest value
// is applied if multiple calls come in rapidly.
func SetVolumeAsync(percent int) {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}

	volumeWriter.mu.Lock()
	volumeWriter.pending = percent
	if volumeWriter.running {
		volumeWriter.mu.Unlock()
		return // a goroutine is already draining
	}
	volumeWriter.running = true
	volumeWriter.mu.Unlock()

	go func() {
		for {
			volumeWriter.mu.Lock()
			val := volumeWriter.pending
			volumeWriter.pending = -1
			if val < 0 {
				volumeWriter.running = false
				volumeWriter.mu.Unlock()
				return
			}
			volumeWriter.mu.Unlock()

			ctx, cancel := context.WithTimeout(context.Background(), cmdTimeout)
			_ = exec.CommandContext(ctx, "osascript", "-e",
				fmt.Sprintf("set volume output volume %d", val)).Run()
			cancel()
		}
	}()
}

// SetVolume sets the system output volume synchronously (0–100).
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
