package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"time"
)

const (
	DefaultListenAddr        = "127.0.0.1:47823"
	DefaultSessionStaleTTL   = 2 * time.Minute
	DefaultSessionDropTTL    = 10 * time.Minute
	DefaultDaemonIdleTTL     = 20 * time.Minute
	DefaultDebounceWindow    = 3 * time.Second
	DefaultDetailsTemplate   = "Working on {workspace}"
	DefaultStateTemplate     = "{action} • {surface}{active_suffix}"
	DefaultLargeTextTemplate = "Antigravity • {model}"
	DefaultSmallTextTemplate = "{surface} ({state})"
	DefaultLargeImageKey     = "antigravity"
	DefaultSmallImageTpl     = "{surface_key}"
)

// Config controls the agy-discord emitter, daemon, visibility toggles, and templates.
type Config struct {
	Enabled  bool   `json:"enabled"`
	ClientID string `json:"clientId"`

	// Visibility toggles
	ShowWorkspace    bool `json:"showWorkspace"`
	ShowModel        bool `json:"showModel"`
	ShowTool         bool `json:"showTool"`
	ShowSurface      bool `json:"showSurface"`
	ShowTimer        bool `json:"showTimer"`
	ShowActiveCount  bool `json:"showActiveCount"`
	ShowIdleSessions bool `json:"showIdleSessions"`
	ShowLargeImage   bool `json:"showLargeImage"`
	ShowSmallImage   bool `json:"showSmallImage"`

	// Per-surface filters
	EnableCLI bool `json:"enableCli"`
	EnableIDE bool `json:"enableIde"`
	EnableApp bool `json:"enableApp"`

	// Content templates with variable placeholders
	DetailsTemplate    string `json:"detailsTemplate"`
	StateTemplate      string `json:"stateTemplate"`
	LargeTextTemplate  string `json:"largeTextTemplate"`
	SmallTextTemplate  string `json:"smallTextTemplate"`
	LargeImageKey      string `json:"largeImageKey"`
	SmallImageTemplate string `json:"smallImageTemplate"`

	// Daemon & timing
	ListenAddr      string `json:"listenAddr"`
	SessionStaleSec int    `json:"sessionStaleSeconds"`
	SessionDropSec  int    `json:"sessionDropSeconds"`
	DaemonIdleSec   int    `json:"daemonIdleSeconds"`
	DebounceMs      int    `json:"debounceMs"`
}

// Default returns a Config populated with safe defaults.
func Default() Config {
	return Config{
		Enabled:            true,
		ShowWorkspace:      true,
		ShowModel:          true,
		ShowTool:           true,
		ShowSurface:        true,
		ShowTimer:          true,
		ShowActiveCount:    true,
		ShowIdleSessions:   true,
		ShowLargeImage:     true,
		ShowSmallImage:     true,
		EnableCLI:          true,
		EnableIDE:          true,
		EnableApp:          true,
		DetailsTemplate:    DefaultDetailsTemplate,
		StateTemplate:      DefaultStateTemplate,
		LargeTextTemplate:  DefaultLargeTextTemplate,
		SmallTextTemplate:  DefaultSmallTextTemplate,
		LargeImageKey:      DefaultLargeImageKey,
		SmallImageTemplate: DefaultSmallImageTpl,
		ListenAddr:         DefaultListenAddr,
		SessionStaleSec:    int(DefaultSessionStaleTTL.Seconds()),
		SessionDropSec:     int(DefaultSessionDropTTL.Seconds()),
		DaemonIdleSec:      int(DefaultDaemonIdleTTL.Seconds()),
		DebounceMs:         int(DefaultDebounceWindow.Milliseconds()),
	}
}

// IsSurfaceEnabled reports whether events from the given surface slug are displayed.
func (c Config) IsSurfaceEnabled(surface string) bool {
	switch surface {
	case "cli":
		return c.EnableCLI
	case "ide":
		return c.EnableIDE
	case "app":
		return c.EnableApp
	default:
		return true
	}
}

// PluginDir returns the global Antigravity plugin directory for agy-discord.
func PluginDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gemini", "config", "plugins", "agy-discord"), nil
}

// DefaultConfigPath returns the path to the plugin's runtime config.json.
func DefaultConfigPath() (string, error) {
	dir, err := PluginDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

// DataDir returns the directory for daemon PID, state, and log files.
func DataDir() (string, error) {
	if dir := os.Getenv("PLUGIN_DATA"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gemini", "config", "plugins", "agy-discord", "data"), nil
}

// Load reads configuration from path (or DefaultConfigPath when empty) and
// applies environment variable overrides.
func Load(path string) (Config, error) {
	cfg := Default()

	if path == "" {
		var err error
		path, err = DefaultConfigPath()
		if err != nil {
			return cfg, err
		}
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return cfg, err
		}
	} else if len(data) > 0 {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return cfg, err
		}
	}

	applyEnv(&cfg)
	cfg.normalize()
	return cfg, nil
}

// Save writes cfg to path (or DefaultConfigPath when empty).
func Save(path string, cfg Config) error {
	if path == "" {
		var err error
		path, err = DefaultConfigPath()
		if err != nil {
			return err
		}
	}
	cfg.normalize()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o600)
}

func (c *Config) normalize() {
	if c.ListenAddr == "" {
		c.ListenAddr = DefaultListenAddr
	}
	if c.DetailsTemplate == "" {
		c.DetailsTemplate = DefaultDetailsTemplate
	}
	if c.StateTemplate == "" {
		c.StateTemplate = DefaultStateTemplate
	}
	if c.LargeTextTemplate == "" {
		c.LargeTextTemplate = DefaultLargeTextTemplate
	}
	if c.SmallTextTemplate == "" {
		c.SmallTextTemplate = DefaultSmallTextTemplate
	}
	if c.LargeImageKey == "" {
		c.LargeImageKey = DefaultLargeImageKey
	}
	if c.SmallImageTemplate == "" {
		c.SmallImageTemplate = DefaultSmallImageTpl
	}
	if c.SessionStaleSec <= 0 {
		c.SessionStaleSec = int(DefaultSessionStaleTTL.Seconds())
	}
	if c.SessionDropSec <= 0 {
		c.SessionDropSec = int(DefaultSessionDropTTL.Seconds())
	}
	if c.DaemonIdleSec <= 0 {
		c.DaemonIdleSec = int(DefaultDaemonIdleTTL.Seconds())
	}
	if c.DebounceMs <= 0 {
		c.DebounceMs = int(DefaultDebounceWindow.Milliseconds())
	}
}

func applyEnv(cfg *Config) {
	if v := os.Getenv("AGY_DISCORD_ENABLED"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.Enabled = b
		}
	}
	if v := os.Getenv("AGY_DISCORD_CLIENT_ID"); v != "" {
		cfg.ClientID = v
	}
	if v := os.Getenv("AGY_DISCORD_LISTEN_ADDR"); v != "" {
		cfg.ListenAddr = v
	}
	if v := os.Getenv("AGY_DISCORD_SHOW_MODEL"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.ShowModel = b
		}
	}
	if v := os.Getenv("AGY_DISCORD_SHOW_TOOL"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.ShowTool = b
		}
	}
	if v := os.Getenv("AGY_DISCORD_SHOW_WORKSPACE"); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			cfg.ShowWorkspace = b
		}
	}
}

func (c Config) SessionStaleTTL() time.Duration {
	return time.Duration(c.SessionStaleSec) * time.Second
}

func (c Config) SessionDropTTL() time.Duration {
	return time.Duration(c.SessionDropSec) * time.Second
}

func (c Config) DaemonIdleTTL() time.Duration {
	return time.Duration(c.DaemonIdleSec) * time.Second
}

func (c Config) DebounceWindow() time.Duration {
	return time.Duration(c.DebounceMs) * time.Millisecond
}
