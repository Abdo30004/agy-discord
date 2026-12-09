package render

import (
	"testing"

	"github.com/Abdo30004/agy-discord/internal/config"
)

func TestTemplateWithVisibilityToggles(t *testing.T) {
	cfg := config.Default()
	vars := Vars{
		Workspace:   "agy-discord",
		Model:       "gemini-4-hydrogen",
		Action:      "Editing files",
		Tool:        "edit_file",
		State:       "tool",
		Surface:     "CLI",
		SurfaceKey:  "cli",
		ActiveCount: 2,
	}

	if got := Template(cfg.DetailsTemplate, cfg, vars); got != "Working on agy-discord" {
		t.Fatalf("unexpected details: %q", got)
	}
	if got := Template(cfg.StateTemplate, cfg, vars); got != "Editing files • CLI (2 active)" {
		t.Fatalf("unexpected state: %q", got)
	}
	if got := Template(cfg.LargeTextTemplate, cfg, vars); got != "Antigravity • gemini-4-hydrogen" {
		t.Fatalf("unexpected large text: %q", got)
	}

	// Turn off model, workspace, and surface
	cfg.ShowModel = false
	cfg.ShowWorkspace = false
	cfg.ShowSurface = false
	cfg.ShowActiveCount = false

	if got := Template(cfg.DetailsTemplate, cfg, vars); got != "Antigravity" {
		t.Fatalf("expected fallback 'Antigravity' when workspace hidden, got %q", got)
	}
	if got := Template(cfg.StateTemplate, cfg, vars); got != "Editing files" {
		t.Fatalf("expected dangling separator cleaned up, got %q", got)
	}
	if got := Template(cfg.LargeTextTemplate, cfg, vars); got != "Antigravity" {
		t.Fatalf("expected dangling bullet cleaned up, got %q", got)
	}
}
