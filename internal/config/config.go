package config

import (
	"os"
	"path/filepath"
	"sync"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/prashantkoirala465/luminux/internal/theme"
)

const configDir = ".config/luminux"
const configFile = "config.yaml"

type DisplayConfig struct {
	LastBrightness int `yaml:"last_brightness"`
	DDCID          int `yaml:"ddc_id,omitempty"`
}

type AudioConfig struct {
	LastVolume int  `yaml:"last_volume"`
	LastMuted  bool `yaml:"last_muted"`
}

type Config struct {
	Theme        string                   `yaml:"theme"`
	InputMode    string                   `yaml:"input_mode"`
	PollInterval int                      `yaml:"poll_interval"`
	Displays     map[string]DisplayConfig `yaml:"displays"`
	Audio        AudioConfig              `yaml:"audio"`
}

type Manager struct {
	cfg      Config
	path     string
	mu       sync.Mutex
	timer    *time.Timer
}

func DefaultConfig() Config {
	return Config{
		Theme:        "tokyo-night",
		InputMode:    "vim",
		PollInterval: 30,
		Displays:     make(map[string]DisplayConfig),
		Audio:        AudioConfig{LastVolume: 50, LastMuted: false},
	}
}

func NewManager() (*Manager, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	dir := filepath.Join(home, configDir)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	path := filepath.Join(dir, configFile)
	m := &Manager{path: path}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			m.cfg = DefaultConfig()
			return m, m.writeToDisk()
		}
		return nil, err
	}

	if err := yaml.Unmarshal(data, &m.cfg); err != nil {
		_ = os.Rename(path, path+".bak")
		m.cfg = DefaultConfig()
		return m, m.writeToDisk()
	}

	m.validate()
	return m, nil
}

func (m *Manager) validate() {
	if theme.ThemeByName(m.cfg.Theme).Name != m.cfg.Theme {
		m.cfg.Theme = "tokyo-night"
	}
	if m.cfg.InputMode != "vim" && m.cfg.InputMode != "standard" {
		m.cfg.InputMode = "vim"
	}
	if m.cfg.PollInterval < 5 {
		m.cfg.PollInterval = 5
	}
	if m.cfg.PollInterval > 300 {
		m.cfg.PollInterval = 300
	}
	if m.cfg.Displays == nil {
		m.cfg.Displays = make(map[string]DisplayConfig)
	}
	for k, d := range m.cfg.Displays {
		if d.LastBrightness < 0 {
			d.LastBrightness = 0
		}
		if d.LastBrightness > 100 {
			d.LastBrightness = 100
		}
		m.cfg.Displays[k] = d
	}
	if m.cfg.Audio.LastVolume < 0 {
		m.cfg.Audio.LastVolume = 0
	}
	if m.cfg.Audio.LastVolume > 100 {
		m.cfg.Audio.LastVolume = 100
	}
}

func (m *Manager) Get() Config {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.cfg
}

func (m *Manager) Update(fn func(*Config)) {
	m.mu.Lock()
	fn(&m.cfg)
	if m.timer != nil {
		m.timer.Stop()
	}
	m.timer = time.AfterFunc(500*time.Millisecond, func() {
		m.mu.Lock()
		defer m.mu.Unlock()
		_ = m.writeToDisk()
	})
	m.mu.Unlock()
}

func (m *Manager) Flush() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.timer != nil {
		m.timer.Stop()
		m.timer = nil
	}
	return m.writeToDisk()
}

func (m *Manager) writeToDisk() error {
	data, err := yaml.Marshal(&m.cfg)
	if err != nil {
		return err
	}
	return os.WriteFile(m.path, data, 0644)
}

func (m *Manager) Path() string {
	return m.path
}
