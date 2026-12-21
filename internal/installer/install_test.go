package installer

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallPluginLayout(t *testing.T) {
	tmp := t.TempDir()
	fakeBin := filepath.Join(tmp, "src-bin.exe")
	if err := os.WriteFile(fakeBin, []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}

	pluginDir := filepath.Join(tmp, "plugins", "agy-discord")
	if err := os.MkdirAll(pluginDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// Avoid touching any live daemon listening on the default port during tests.
	if err := os.WriteFile(filepath.Join(pluginDir, "config.json"), []byte(`{"listenAddr":"127.0.0.1:0"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := Install(Options{
		BinarySource: fakeBin,
		ClientID:     "999888777",
		PluginDir:    pluginDir,
	})
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}

	for _, p := range []string{
		filepath.Join(res.PluginDir, "plugin.json"),
		res.HooksPath,
		res.ConfigPath,
		res.BinaryPath,
	} {
		if _, err := os.Stat(p); err != nil {
			t.Fatalf("expected installed file %s: %v", p, err)
		}
	}

	hooksBytes, err := os.ReadFile(res.HooksPath)
	if err != nil {
		t.Fatal(err)
	}
	var hooksDoc map[string]any
	if err := json.Unmarshal(hooksBytes, &hooksDoc); err != nil {
		t.Fatalf("invalid hooks.json: %v", err)
	}
	if _, ok := hooksDoc["discord-rich-presence"]; !ok {
		t.Fatalf("expected discord-rich-presence key in hooks.json")
	}
}
