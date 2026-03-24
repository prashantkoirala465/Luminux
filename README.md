# Luminux

A fast, minimal TUI for controlling display brightness and system volume on macOS.

![Go](https://img.shields.io/badge/Go-1.22+-00ADD8?logo=go&logoColor=white)
![macOS](https://img.shields.io/badge/macOS-12%2B-000000?logo=apple&logoColor=white)
![License](https://img.shields.io/badge/license-MIT-blue)

## Features

- **Display brightness** — built-in and external monitors
- **System volume** — adjust and mute
- **30 themes** — cycle with `t` (dark and light)
- **Dual input** — Vim (`j/k/h/l`) or Standard (arrow keys)
- **Mouse support** — scroll wheel adjusts controls
- **Instant response** — async system calls, no UI lag
- **Persistent config** — theme, input mode, and values saved between sessions

## Install

### Prerequisites

- macOS 12+ (Monterey or later)
- [Go 1.22+](https://go.dev/dl/)
- Xcode Command Line Tools (`xcode-select --install`)

### Build

```bash
git clone https://github.com/prashantkoirala465/luminux.git
cd luminux

# Build the Swift brightness helper
swiftc -O -o helpers/brightness-helper helpers/brightness-helper.swift

# Build the Go binary
go build -o luminux .
```

### Run

```bash
./luminux
```

On first launch, Luminux will auto-install `brightness` and `ddcctl` via Homebrew if they're missing (for legacy/external monitor support).

## Usage

```
╭─────────────────────────────────────────╮
│                                         │
│  luminux  tokyo-night  VIM              │
│                                         │
│  ▸ Built-in Display  (Built-in)         │
│    [████████████████████░░░░░░░░] 77%   │
│                                         │
│    Volume                               │
│    [██████████████░░░░░░░░░░░░░░] 50%   │
│                                         │
│  j/k nav · h/l adj · m mute · t theme  │
│  ? help · q quit                        │
│                                         │
╰─────────────────────────────────────────╯
```

### Keybindings

#### Vim Mode (default)

| Key | Action |
|-----|--------|
| `j` / `k` | Navigate between controls |
| `h` / `l` | Adjust value by 1% |
| `H` / `L` | Adjust value by 10% |
| `0`-`9` | Quick set (e.g., `7` = 70%) |
| `m` | Toggle mute |
| `t` | Cycle theme |
| `r` | Re-scan displays |
| `?` | Help overlay |
| `q` | Quit |

#### Standard Mode

| Key | Action |
|-----|--------|
| `↑` / `↓` | Navigate between controls |
| `←` / `→` | Adjust value by 1% |
| `Shift+←/→` | Adjust value by 10% |

Shared keys (`m`, `t`, `r`, `?`, `q`, `0`-`9`) work in both modes.

### Mouse

- Scroll wheel on any control adjusts by 1%

## Themes

30 built-in themes. Press `t` to cycle.

**Dark:** Tokyo Night, Rosé Pine, Catppuccin Mocha/Frappé/Macchiato, Nord, Dracula, Gruvbox Dark, One Dark, Solarized Dark, Kanagawa, Everforest, Nightfox, Synthwave 84, Ayu Dark/Mirage, Moonlight, Vesper, Oxocarbon, Palenight, Horizon, Andromeda, Poimandres

**Light:** Tokyo Night Light, Catppuccin Latte, Gruvbox Light, One Light, Solarized Light, Ayu Light, Snazzy Light

## Configuration

Config is saved at `~/.config/luminux/config.yaml`:

```yaml
theme: "tokyo-night"
input_mode: "vim"
poll_interval: 30
audio:
  last_volume: 50
  last_muted: false
```

## How It Works

- **Built-in display brightness**: Uses a bundled Swift helper that calls the `DisplayServices` private framework directly — instant and works on macOS 12–26+
- **External monitors**: DDC/CI via `ddcctl` with automatic gamma fallback
- **Volume**: AppleScript via `osascript`, with async writes for zero UI lag
- **Display detection**: Polls via the Swift helper (~10ms) instead of slow `system_profiler`

## Debug

```bash
./luminux --debug
# Logs written to ~/.config/luminux/debug.log
```

## Project Structure

```
luminux/
├── main.go                  # Entry point
├── helpers/
│   └── brightness-helper.swift  # Swift helper for DisplayServices API
├── internal/
│   ├── app/                 # Root BubbleTea model + keybindings
│   ├── components/          # Slider, sidebar, status bar, help overlay
│   ├── config/              # YAML config with debounced persistence
│   ├── sections/            # Displays, audio, settings views
│   ├── system/              # macOS CLI wrappers (brightness, DDC, volume)
│   └── theme/               # 30 theme definitions
```

## License

MIT
