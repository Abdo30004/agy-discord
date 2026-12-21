package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/Abdo30004/agy-discord/internal/config"
	"github.com/Abdo30004/agy-discord/internal/daemon"
	"github.com/Abdo30004/agy-discord/internal/hook"
	"github.com/Abdo30004/agy-discord/internal/installer"
	"github.com/Abdo30004/agy-discord/internal/ipc"
	"github.com/Abdo30004/agy-discord/internal/tui"
	"github.com/charmbracelet/bubbletea"
)

var version = "dev"

func main() {
	if len(os.Args) < 2 {
		if err := runTUI(nil); err != nil {
			fmt.Fprintf(os.Stderr, "agy-discord tui: %v\n", err)
			os.Exit(1)
		}
		return
	}

	sub := os.Args[1]
	args := os.Args[2:]

	var err error
	switch sub {
	case "tui":
		err = runTUI(args)
	case "hook":
		err = runHook(args)
	case "daemon":
		err = runDaemon(args)
	case "status":
		err = runStatus(args)
	case "stop":
		err = runStop(args)
	case "version", "-v", "--version":
		fmt.Printf("agy-discord %s\n", version)
		return
	case "test":
		err = runTest(args)
	case "install":
		err = runInstall(args)
	case "config":
		err = runConfig(args)
	case "-h", "--help", "help":
		printUsage()
		return
	default:
		printUsage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "agy-discord %s: %v\n", sub, err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println(`agy-discord - Discord Rich Presence for all Antigravity surfaces

Usage:
  agy-discord                    Launch the interactive TUI control center (same as agy-discord tui)
  agy-discord tui                Launch the interactive TUI control center
  agy-discord hook               Read Antigravity hook JSON from stdin, forward to daemon, output {}
  agy-discord daemon             Run the persistent Rich Presence background daemon
  agy-discord install            Install global plugin into ~/.gemini/config/plugins/agy-discord
  agy-discord config             Configure Discord Application Client ID and display options
  agy-discord status             Show daemon status, Discord IPC state, and active sessions
  agy-discord test               Send simulated hook events (or direct IPC check) to test setup
  agy-discord stop               Stop the running background daemon`)
}

func runTUI(_ []string) error {
	m, err := tui.New("")
	if err != nil {
		return err
	}
	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err = p.Run()
	return err
}

// runHook MUST always fail open and emit valid JSON on stdout.
func runHook(_ []string) error {
	raw, err := io.ReadAll(io.LimitReader(os.Stdin, 2*1024*1024))
	if err != nil || len(raw) == 0 {
		fmt.Println("{}")
		return nil
	}

	payload, err := hook.ParsePayload(raw)
	if err != nil {
		fmt.Println("{}")
		return nil
	}

	if payload.HookEventName == "PreToolUse" {
		fmt.Println(`{"decision":"ask"}`)
	} else {
		fmt.Println("{}")
	}

	cfg, err := config.Load("")
	if err != nil || !cfg.Enabled {
		return nil
	}

	sanitized := payload.Sanitize()
	if !cfg.IsSurfaceEnabled(sanitized.Surface) {
		return nil
	}

	exe, err := os.Executable()
	if err == nil {
		_ = daemon.EnsureRunning(exe, cfg.ListenAddr)
	}
	_ = daemon.SendEvent(cfg.ListenAddr, sanitized)
	return nil
}

func runDaemon(args []string) error {
	fs := flag.NewFlagSet("daemon", flag.ContinueOnError)
	foreground := fs.Bool("foreground", false, "Log to stderr instead of daemon.log")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load("")
	if err != nil {
		return err
	}

	logger, closeLog, err := daemon.OpenLogger()
	if err != nil && !*foreground {
		// Fall back silently if log file cannot be opened.
	}
	defer closeLog()
	if *foreground {
		logger.SetOutput(os.Stderr)
	}

	srv := daemon.NewServer(cfg, logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Printf("starting daemon on %s (clientIdConfigured=%v)", cfg.ListenAddr, cfg.ClientID != "")
	return srv.Run(ctx)
}

func runStatus(_ []string) error {
	cfg, err := config.Load("")
	if err != nil {
		return err
	}
	if !daemon.HealthCheck(cfg.ListenAddr) {
		fmt.Printf("Daemon: not running (listenAddr=%s)\n", cfg.ListenAddr)
		fmt.Printf("Client ID configured: %v\n", cfg.ClientID != "")
		return nil
	}
	st, err := daemon.FetchStatus(cfg.ListenAddr)
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(st, "", "  ")
	fmt.Println(string(b))
	return nil
}

func runStop(_ []string) error {
	cfg, err := config.Load("")
	if err != nil {
		return err
	}
	if !daemon.HealthCheck(cfg.ListenAddr) {
		fmt.Println("Daemon is not running.")
		return nil
	}
	return daemon.Shutdown(cfg.ListenAddr)
}

func runInstall(args []string) error {
	fs := flag.NewFlagSet("install", flag.ContinueOnError)
	clientID := fs.String("client-id", "", "Discord Application Client ID")
	pluginDir := fs.String("plugin-dir", "", "Override plugin directory")
	if err := fs.Parse(args); err != nil {
		return err
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}

	res, err := installer.Install(installer.Options{
		BinarySource: exe,
		ClientID:     *clientID,
		PluginDir:    *pluginDir,
	})
	if err != nil {
		return err
	}

	fmt.Printf("Installed agy-discord plugin:\n")
	fmt.Printf("  Plugin dir : %s\n", res.PluginDir)
	fmt.Printf("  Binary     : %s\n", res.BinaryPath)
	fmt.Printf("  Hooks      : %s\n", res.HooksPath)
	fmt.Printf("  Config     : %s\n", res.ConfigPath)
	return nil
}

func runConfig(args []string) error {
	fs := flag.NewFlagSet("config", flag.ContinueOnError)
	enabled := fs.Bool("enabled", true, "Enable or disable Rich Presence globally")
	clientID := fs.String("client-id", "", "Set Discord Application Client ID")
	showModel := fs.Bool("show-model", true, "Show active model name in Discord hover text")
	showTool := fs.Bool("show-tool", true, "Show current tool activity in Discord state")
	showWorkspace := fs.Bool("show-workspace", true, "Show workspace folder name in Discord details")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load("")
	if err != nil {
		return err
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "enabled":
			cfg.Enabled = *enabled
		case "client-id":
			cfg.ClientID = *clientID
		case "show-model":
			cfg.ShowModel = *showModel
		case "show-tool":
			cfg.ShowTool = *showTool
		case "show-workspace":
			cfg.ShowWorkspace = *showWorkspace
		}
	})

	if err := config.Save("", cfg); err != nil {
		return err
	}
	cfgPath, _ := config.DefaultConfigPath()
	fmt.Printf("Saved configuration to %s\n", cfgPath)
	if daemon.HealthCheck(cfg.ListenAddr) {
		if err := daemon.Reload(cfg.ListenAddr); err != nil {
			fmt.Printf("Warning: could not reload running daemon (%v); restart it with `agy-discord stop`\n", err)
		} else {
			fmt.Println("Reloaded running daemon configuration.")
		}
	}
	return nil
}

func runTest(args []string) error {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	surface := fs.String("surface", "cli", "Surface to simulate: cli, ide, or app")
	workspace := fs.String("workspace", "", "Workspace name to display (defaults to cwd basename)")
	holdSec := fs.Int("hold", 8, "Seconds to keep simulated presence visible before sending Stop")
	directIPC := fs.Bool("direct-ipc", false, "Test direct Discord IPC handshake without daemon")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg, err := config.Load("")
	if err != nil {
		return err
	}

	if *directIPC {
		if cfg.ClientID == "" {
			return fmt.Errorf("clientId is not set; run `agy-discord config --client-id <YOUR_DISCORD_APP_ID>` or set AGY_DISCORD_CLIENT_ID")
		}
		client := ipc.NewClient(cfg.ClientID)
		defer client.Close()
		t0 := time.Now()
		if err := client.Connect(); err != nil {
			return err
		}
		fmt.Printf("Connect: %s\n", time.Since(t0))
		t1 := time.Now()
		if err := client.SetActivity(&ipc.Activity{
			Details:    "Working on agy-discord",
			State:      "Testing Discord Rich Presence • CLI",
			Timestamps: &ipc.Timestamps{Start: time.Now().Unix()},
		}); err != nil {
			return err
		}
		fmt.Printf("SetActivity: %s\n", time.Since(t1))
		fmt.Printf("Direct Discord IPC succeeded! Check Discord profile (holding %ds)...\n", *holdSec)
		time.Sleep(time.Duration(*holdSec) * time.Second)
		t2 := time.Now()
		err := client.ClearActivity()
		fmt.Printf("ClearActivity: %s\n", time.Since(t2))
		return err
	}

	cwd, _ := os.Getwd()
	ws := *workspace
	if ws == "" && cwd != "" {
		ws = filepath.Base(cwd)
	}
	if ws == "" {
		ws = "agy-discord"
	}

	transcriptDir := "antigravity-cli"
	switch *surface {
	case "ide", "vscode":
		transcriptDir = "antigravity-ide"
	case "app":
		transcriptDir = "antigravity"
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	// If installed plugin binary exists, prefer it so daemon runs from plugin dir.
	if resDir, err := config.PluginDir(); err == nil {
		candidate := filepath.Join(resDir, "bin", filepath.Base(exe))
		if _, statErr := os.Stat(candidate); statErr == nil {
			exe = candidate
		}
	}

	if err := daemon.EnsureRunning(exe, cfg.ListenAddr); err != nil {
		return err
	}

	convID := fmt.Sprintf("test-session-%d", time.Now().Unix())
	surfaceSlug, surfaceLabel := hook.DetectSurface("/.gemini/"+transcriptDir+"/transcript.jsonl", "")

	events := []struct {
		wait time.Duration
		ev   hook.SanitizedEvent
	}{
		{
			wait: 0,
			ev: hook.SanitizedEvent{
				ConversationID: convID,
				Surface:        surfaceSlug,
				SurfaceLabel:   surfaceLabel,
				WorkspaceName:  ws,
				ModelName:      "gemini-3-pro",
				HookEventName:  "SessionStart",
			},
		},
		{
			wait: 1 * time.Second,
			ev: hook.SanitizedEvent{
				ConversationID: convID,
				Surface:        surfaceSlug,
				SurfaceLabel:   surfaceLabel,
				WorkspaceName:  ws,
				ModelName:      "gemini-3-pro",
				HookEventName:  "PreToolUse",
				ToolName:       "edit_file",
			},
		},
	}

	for _, step := range events {
		if step.wait > 0 {
			time.Sleep(step.wait)
		}
		if err := daemon.SendEvent(cfg.ListenAddr, step.ev); err != nil {
			return err
		}
	}

	st, err := daemon.FetchStatus(cfg.ListenAddr)
	if err != nil {
		return err
	}
	b, _ := json.MarshalIndent(st, "", "  ")
	fmt.Printf("Daemon status after simulated events:\n%s\n", string(b))

	if *holdSec > 0 {
		fmt.Printf("Holding simulated active state for %ds...\n", *holdSec)
		time.Sleep(time.Duration(*holdSec) * time.Second)
	}

	if err := daemon.SendEvent(cfg.ListenAddr, hook.SanitizedEvent{
		ConversationID: convID,
		Surface:        surfaceSlug,
		SurfaceLabel:   surfaceLabel,
		WorkspaceName:  ws,
		ModelName:      "gemini-3-pro",
		HookEventName:  "Stop",
	}); err != nil {
		return err
	}
	fmt.Println("Sent Stop event. Simulated session is now idle.")
	return nil
}
