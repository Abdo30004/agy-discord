package daemon

import (
	"context"
	"fmt"
	"net"
	"path/filepath"
	"testing"
	"time"

	"github.com/Abdo30004/agy-discord/internal/config"
	"github.com/Abdo30004/agy-discord/internal/hook"
)

func reserveFreePort(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen ephemeral port: %v", err)
	}
	addr := ln.Addr().String()
	_ = ln.Close()
	return addr
}

func TestServerHTTPFlow(t *testing.T) {
	addr := reserveFreePort(t)
	cfg := config.Default()
	cfg.ListenAddr = addr
	cfgPath := filepath.Join(t.TempDir(), "config.json")

	srv := NewServerWithConfigPath(cfg, cfgPath, nil)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.Run(ctx)
	}()

	deadline := time.Now().Add(2 * time.Second)
	for !HealthCheck(addr) {
		if time.Now().After(deadline) {
			t.Fatalf("server did not start listening on %s", addr)
		}
		time.Sleep(20 * time.Millisecond)
	}

	err := SendEvent(addr, hook.SanitizedEvent{
		ConversationID: "test-conv-1",
		Surface:        hook.SurfaceCLI,
		SurfaceLabel:   "CLI",
		WorkspaceName:  "agy-discord",
		ModelName:      "gemini-3-pro",
		HookEventName:  "PreToolUse",
		ToolName:       "run_command",
	})
	if err != nil {
		t.Fatalf("SendEvent failed: %v", err)
	}

	st, err := FetchStatus(addr)
	if err != nil {
		t.Fatalf("FetchStatus failed: %v", err)
	}
	if len(st.Sessions) != 1 {
		t.Fatalf("expected 1 session, got %d", len(st.Sessions))
	}
	if st.ActiveActivity == nil || st.ActiveActivity.Details != "Working on agy-discord" {
		t.Fatalf("unexpected active activity: %+v", st.ActiveActivity)
	}

	if err := Reload(addr); err != nil {
		t.Fatalf("Reload failed: %v", err)
	}

	if err := Shutdown(addr); err != nil {
		t.Fatalf("Shutdown failed: %v", err)
	}

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("server exited with error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal(fmt.Sprintf("timed out waiting for server %s shutdown", addr))
	}
}
