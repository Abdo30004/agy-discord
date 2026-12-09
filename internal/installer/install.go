package installer

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/Abdo30004/agy-discord/internal/config"
	"github.com/Abdo30004/agy-discord/internal/daemon"
)

// Options configures installing the global Antigravity plugin.
type Options struct {
	BinarySource string
	ClientID     string
	PluginDir    string
}

// InstallResult summarizes files written during plugin installation.
type InstallResult struct {
	PluginDir  string
	BinaryPath string
	HooksPath  string
	ConfigPath string
}

// Install deploys plugin.json, hooks.json, config.json, and the agy-discord binary
// into the global Antigravity plugins directory (~/.gemini/config/plugins/agy-discord).
func Install(opts Options) (InstallResult, error) {
	var res InstallResult

	pluginDir := opts.PluginDir
	if pluginDir == "" {
		var err error
		pluginDir, err = config.PluginDir()
		if err != nil {
			return res, err
		}
	}

	binName := "agy-discord"
	hookCmd := "./bin/agy-discord hook"
	if runtime.GOOS == "windows" {
		binName = "agy-discord.exe"
		hookCmd = `bin\agy-discord.exe hook`
	}

	binDir := filepath.Join(pluginDir, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return res, err
	}

	cfgPath := filepath.Join(pluginDir, "config.json")
	cfg, err := config.Load(cfgPath)
	if err != nil {
		return res, err
	}

	destBin := filepath.Join(binDir, binName)
	if opts.BinarySource != "" {
		srcAbs, _ := filepath.Abs(opts.BinarySource)
		dstAbs, _ := filepath.Abs(destBin)
		if srcAbs != dstAbs {
			// Stop any running daemon before replacing the Windows executable.
			if daemon.HealthCheck(cfg.ListenAddr) {
				_ = daemon.Shutdown(cfg.ListenAddr)
				deadline := time.Now().Add(3 * time.Second)
				for time.Now().Before(deadline) && daemon.HealthCheck(cfg.ListenAddr) {
					time.Sleep(50 * time.Millisecond)
				}
				// Give the OS a moment to release the executable image handle after socket close.
				time.Sleep(150 * time.Millisecond)
			}
			_ = os.Remove(destBin + ".old")
			if err := replaceBinary(opts.BinarySource, destBin); err != nil {
				return res, fmt.Errorf("copy binary: %w", err)
			}
		}
	}

	pluginManifest := map[string]any{
		"name":        "agy-discord",
		"description": "Discord Rich Presence lifecycle hook for all Antigravity instances (CLI, IDE, VS Code, App).",
		"author": map[string]any{
			"name": "Yahiaoui Abderrahmane",
			"url":  "https://github.com/Abdo30004",
		},
		"homepage": "https://github.com/Abdo30004/agy-discord",
		"repository": map[string]any{
			"type": "git",
			"url":  "https://github.com/Abdo30004/agy-discord",
		},
	}
	if err := writeJSONFile(filepath.Join(pluginDir, "plugin.json"), pluginManifest); err != nil {
		return res, err
	}

	handler := map[string]any{
		"type":    "command",
		"command": hookCmd,
		"timeout": 5,
	}
	hooksManifest := map[string]any{
		"discord-rich-presence": map[string]any{
			"SessionStart":   []any{handler},
			"PreInvocation":  []any{handler},
			"PostInvocation": []any{handler},
			"PostToolUse": []any{
				map[string]any{
					"matcher": "*",
					"hooks":   []any{handler},
				},
			},
			"Stop": []any{handler},
		},
	}
	hooksPath := filepath.Join(pluginDir, "hooks.json")
	if err := writeJSONFile(hooksPath, hooksManifest); err != nil {
		return res, err
	}

	if opts.ClientID != "" {
		cfg.ClientID = opts.ClientID
	}
	if err := config.Save(cfgPath, cfg); err != nil {
		return res, err
	}

	res = InstallResult{
		PluginDir:  pluginDir,
		BinaryPath: destBin,
		HooksPath:  hooksPath,
		ConfigPath: cfgPath,
	}
	return res, nil
}

func writeJSONFile(path string, v any) error {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}

func replaceBinary(src, dst string) error {
	var lastErr error
	for attempt := 0; attempt < 10; attempt++ {
		err := copyFile(src, dst, 0o755)
		if err == nil {
			return nil
		}
		lastErr = err
		// On Windows, a running executable can often be renamed aside even when overwrite fails.
		if runtime.GOOS == "windows" {
			oldPath := dst + ".old"
			_ = os.Remove(oldPath)
			if renameErr := os.Rename(dst, oldPath); renameErr == nil {
				if retryErr := copyFile(src, dst, 0o755); retryErr == nil {
					return nil
				}
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	return lastErr
}

func copyFile(src, dst string, mode os.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}
