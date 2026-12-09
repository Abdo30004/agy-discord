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
	DefaultListenAddr      = "127.0.0.1:47823"
	DefaultSessionStaleTTL = 2 * time.Minute
	DefaultSessionDropTTL  = 10 * time.Minute
	DefaultDaemonIdleTTL   = 20 * time.Minute
	DefaultDebounceWindow  = 3 * time.Second
)

// Config controls the agy-discord emitter and daemon behavior.
type Config struct {
	ClientID           string `json:"clientId"`
	ListenAddr         string `json:"listenAddr"`
	ShowModel          bool   `json:"showModel"`
	ShowTool           bool   `json:"showTool"`
	ShowWorkspace      bool   `json:"showWorkspace"`
	LargeImageKey      string `json:"largeImageKey"`
	SessionStaleSec    int    `json:"sessionStaleSeconds"`
	SessionDropSec     int    `json:"sessionDropSeconds"`
	DaemonIdleSec      int    `json:"daemonIdleSeconds"`
	DebounceMs         int    `json:"debounceMs"`
}

// Default returns a Config populated with safe defaults.
func Default() Config {
	return Config{
		ListenAddr:      DefaultListenAddr,
		ShowModel:       true,
		ShowTool:        true,
		ShowWorkspace:   true,
		LargeImageKey:   "antigravity",
		SessionStaleSec: int(DefaultSessionStaleTTL.Seconds()),
		SessionDropSec:  int(DefaultSessionDropTTL.Seconds()),
		DaemonIdleSec:   int(DefaultDaemonIdleTTL.Seconds()),
		DebounceMs:      int(DefaultDebounceWindow.Milliseconds()),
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
	if c.LargeImageKey == "" {
		c.LargeImageKey = "antigravity"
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
