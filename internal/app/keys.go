package app

import (
	tea "charm.land/bubbletea/v2"
)

// Action represents a user intent decoupled from specific keys.
type Action int

const (
	ActionNone Action = iota
	ActionQuit
	ActionNavUp
	ActionNavDown
	ActionDecrease
	ActionIncrease
	ActionDecreaseLarge
	ActionIncreaseLarge
	ActionQuickSet
	ActionToggleMute
	ActionNextSection
	ActionCycleTheme
	ActionToggleHelp
	ActionRefresh
)

// QuickSetValue extracts the quick-set percentage from a key event.
// Returns -1 if the key is not a digit.
func QuickSetValue(key string) int {
	if len(key) == 1 && key[0] >= '0' && key[0] <= '9' {
		digit := int(key[0] - '0')
		return digit * 10 // 0→0%, 1→10%, ..., 9→90%
	}
	return -1
}

// ResolveAction maps a key event to an action based on input mode.
func ResolveAction(msg tea.KeyPressMsg, vimMode bool) Action {
	key := msg.String()

	// Universal keys (both modes)
	switch key {
	case "q":
		return ActionQuit
	case "tab":
		return ActionNextSection
	case "t":
		return ActionCycleTheme
	case "?":
		return ActionToggleHelp
	case "m":
		return ActionToggleMute
	case "r":
		return ActionRefresh
	}

	// Quick-set: 0-9
	if QuickSetValue(key) >= 0 {
		return ActionQuickSet
	}

	if vimMode {
		switch key {
		case "j":
			return ActionNavDown
		case "k":
			return ActionNavUp
		case "h":
			return ActionDecrease
		case "l":
			return ActionIncrease
		case "H":
			return ActionDecreaseLarge
		case "L":
			return ActionIncreaseLarge
		}
	} else {
		switch key {
		case "up":
			return ActionNavUp
		case "down":
			return ActionNavDown
		case "left":
			return ActionDecrease
		case "right":
			return ActionIncrease
		case "shift+left":
			return ActionDecreaseLarge
		case "shift+right":
			return ActionIncreaseLarge
		}
	}

	return ActionNone
}
