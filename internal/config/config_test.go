package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAndSaveDefaults(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load missing file failed: %v", err)
	}
	if !cfg.Enabled {
		t.Fatalf("expected Enabled=true by default")
	}
	if cfg.ListenAddr != DefaultListenAddr {
		t.Fatalf("expected %q, got %q", DefaultListenAddr, cfg.ListenAddr)
	}
	if !cfg.ShowModel || !cfg.ShowTool || !cfg.ShowWorkspace || !cfg.ShowSurface || !cfg.ShowTimer {
		t.Fatalf("expected display toggles to default true, got %+v", cfg)
	}
	if cfg.DetailsTemplate != DefaultDetailsTemplate || cfg.StateTemplate != DefaultStateTemplate {
		t.Fatalf("expected default templates, got %q / %q", cfg.DetailsTemplate, cfg.StateTemplate)
	}

	cfg.ClientID = "123456789012345678"
	cfg.Enabled = false
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load saved file failed: %v", err)
	}
	if loaded.ClientID != cfg.ClientID || loaded.Enabled {
		t.Fatalf("expected clientId %q and Enabled=false, got %+v", cfg.ClientID, loaded)
	}
}

func TestBackwardCompatibleUnmarshalPreservesNewDefaults(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	legacy := []byte(`{"clientId": "1565888374517272626", "showModel": false}`)
	if err := os.WriteFile(path, legacy, 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if !cfg.Enabled || !cfg.EnableCLI || !cfg.ShowTimer || cfg.ShowModel {
		t.Fatalf("unexpected legacy load result: %+v", cfg)
	}
}

func TestEnvOverrides(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	if err := Save(path, Config{ClientID: "file-id", ShowModel: true, Enabled: true}); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	t.Setenv("AGY_DISCORD_CLIENT_ID", "env-id")
	t.Setenv("AGY_DISCORD_SHOW_MODEL", "false")
	t.Setenv("AGY_DISCORD_ENABLED", "false")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.ClientID != "env-id" {
		t.Fatalf("expected env override clientId, got %q", cfg.ClientID)
	}
	if cfg.ShowModel || cfg.Enabled {
		t.Fatalf("expected env overrides to disable ShowModel and Enabled")
	}
}
