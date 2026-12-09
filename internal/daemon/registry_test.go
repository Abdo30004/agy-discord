package daemon

import (
	"testing"
	"time"

	"github.com/Abdo30004/agy-discord/internal/config"
	"github.com/Abdo30004/agy-discord/internal/hook"
)

func TestRegistryMultiInstanceAndReap(t *testing.T) {
	reg := NewRegistry()
	t0 := time.Unix(1700000000, 0)

	// Session 1 starts in CLI and goes idle
	reg.Apply(hook.SanitizedEvent{
		ConversationID: "conv-cli",
		Surface:        hook.SurfaceCLI,
		SurfaceLabel:   "CLI",
		WorkspaceName:  "repo-a",
		ModelName:      "gemini-3-flash",
		HookEventName:  "SessionStart",
	}, t0)

	reg.Apply(hook.SanitizedEvent{
		ConversationID: "conv-cli",
		Surface:        hook.SurfaceCLI,
		SurfaceLabel:   "CLI",
		HookEventName:  "Stop",
	}, t0.Add(5*time.Second))

	// Session 2 is active in IDE via PostToolUse
	reg.Apply(hook.SanitizedEvent{
		ConversationID: "conv-ide",
		Surface:        hook.SurfaceIDE,
		SurfaceLabel:   "IDE",
		WorkspaceName:  "agy-discord",
		ModelName:      "gemini-3-pro",
		HookEventName:  "PostToolUse",
		ToolName:       "edit_file",
	}, t0.Add(10*time.Second))

	cfg := config.Default()
	act := reg.BuildActivity(cfg)
	if act == nil {
		t.Fatalf("expected non-nil activity")
	}
	if act.Details != "Working on agy-discord" {
		t.Fatalf("expected active IDE workspace to win priority, got %q", act.Details)
	}
	if act.State != "Editing files • IDE" {
		t.Fatalf("expected 'Editing files • IDE', got %q", act.State)
	}

	// Reap marks conv-ide idle after staleTTL
	changed, total := reg.Reap(t0.Add(3*time.Minute), 2*time.Minute, 10*time.Minute)
	if !changed || total != 2 {
		t.Fatalf("expected changed=true total=2, got changed=%v total=%d", changed, total)
	}

	// Reap drops both after dropTTL
	changed, total = reg.Reap(t0.Add(15*time.Minute), 2*time.Minute, 10*time.Minute)
	if !changed || total != 0 {
		t.Fatalf("expected all sessions dropped, got changed=%v total=%d", changed, total)
	}
	if reg.BuildActivity(cfg) != nil {
		t.Fatalf("expected nil activity when registry is empty")
	}
}

func TestRegistryVisibilityAndSurfaceFilters(t *testing.T) {
	reg := NewRegistry()
	t0 := time.Unix(1700000000, 0)

	reg.Apply(hook.SanitizedEvent{
		ConversationID: "conv-ide",
		Surface:        hook.SurfaceIDE,
		SurfaceLabel:   "IDE",
		WorkspaceName:  "web-app",
		ModelName:      "gemini-4-hydrogen",
		HookEventName:  "Stop",
	}, t0)

	cfg := config.Default()
	cfg.ShowIdleSessions = false
	if act := reg.BuildActivity(cfg); act != nil {
		t.Fatalf("expected nil activity when ShowIdleSessions=false, got %+v", act)
	}

	cfg.ShowIdleSessions = true
	cfg.EnableIDE = false
	if act := reg.BuildActivity(cfg); act != nil {
		t.Fatalf("expected nil activity when EnableIDE=false, got %+v", act)
	}

	cfg.EnableIDE = true
	cfg.Enabled = false
	if act := reg.BuildActivity(cfg); act != nil {
		t.Fatalf("expected nil activity when Enabled=false, got %+v", act)
	}
}
