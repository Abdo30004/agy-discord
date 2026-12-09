package config

import (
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
	if cfg.ListenAddr != DefaultListenAddr {
		t.Fatalf("expected %q, got %q", DefaultListenAddr, cfg.ListenAddr)
	}
	if !cfg.ShowModel || !cfg.ShowTool || !cfg.ShowWorkspace {
		t.Fatalf("expected display toggles to default true, got %+v", cfg)
	}

	cfg.ClientID = "123456789012345678"
	if err := Save(path, cfg); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load saved file failed: %v", err)
	}
	if loaded.ClientID != cfg.ClientID {
		t.Fatalf("expected clientId %q, got %q", cfg.ClientID, loaded.ClientID)
	}
}

func TestEnvOverrides(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "config.json")
	if err := Save(path, Config{ClientID: "file-id", ShowModel: true}); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	t.Setenv("AGY_DISCORD_CLIENT_ID", "env-id")
	t.Setenv("AGY_DISCORD_SHOW_MODEL", "false")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.ClientID != "env-id" {
		t.Fatalf("expected env override clientId, got %q", cfg.ClientID)
	}
	if cfg.ShowModel {
		t.Fatalf("expected ShowModel=false from env override")
	}
}
