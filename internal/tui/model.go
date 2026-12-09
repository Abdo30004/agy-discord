package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/Abdo30004/agy-discord/internal/config"
	"github.com/Abdo30004/agy-discord/internal/daemon"
	"github.com/Abdo30004/agy-discord/internal/hook"
	"github.com/Abdo30004/agy-discord/internal/installer"
	"github.com/Abdo30004/agy-discord/internal/ipc"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type tabID int

const (
	tabOverview tabID = iota
	tabTemplates
	tabVisibility
	tabConnection
	tabCount
)

type tickMsg time.Time

type statusMsg struct {
	running bool
	status  daemon.StatusResponse
	err     error
}

type actionResultMsg struct {
	notice   string
	err      error
	savedCfg *config.Config
}

// Model implements the interactive Bubble Tea control center for agy-discord.
type Model struct {
	cfg        config.Config
	savedCfg   config.Config
	configPath string

	activeTab tabID
	cursors   [tabCount]int
	width     int
	height    int

	daemonRunning bool
	status        daemon.StatusResponse
	lastFetchErr  string

	editing   bool
	editField string
	input     textinput.Model

	notice    string
	noticeErr bool
	dirty     bool
}

// New creates a TUI Model loaded from configPath (or default config path when empty).
func New(configPath string) (Model, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return Model{}, err
	}
	if configPath == "" {
		if p, pErr := config.DefaultConfigPath(); pErr == nil {
			configPath = p
		}
	}

	ti := textinput.New()
	ti.CharLimit = 128
	ti.Width = 48

	return Model{
		cfg:        cfg,
		savedCfg:   cfg,
		configPath: configPath,
		input:      ti,
		width:      100,
		height:     32,
	}, nil
}

// Init kicks off initial status polling and the periodic refresh ticker.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		fetchStatusCmd(m.cfg.ListenAddr),
		tickCmd(),
	)
}

func tickCmd() tea.Cmd {
	return tea.Tick(2*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func fetchStatusCmd(addr string) tea.Cmd {
	return func() tea.Msg {
		if !daemon.HealthCheck(addr) {
			return statusMsg{running: false}
		}
		st, err := daemon.FetchStatus(addr)
		return statusMsg{running: true, status: st, err: err}
	}
}

// Update handles keyboard input, status updates, and config mutations.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tickMsg:
		return m, tea.Batch(fetchStatusCmd(m.cfg.ListenAddr), tickCmd())

	case statusMsg:
		m.daemonRunning = msg.running
		if msg.err != nil {
			m.lastFetchErr = msg.err.Error()
		} else {
			m.lastFetchErr = ""
			m.status = msg.status
		}
		return m, nil

	case actionResultMsg:
		if msg.err != nil {
			m.notice = msg.err.Error()
			m.noticeErr = true
		} else {
			m.notice = msg.notice
			m.noticeErr = false
			if msg.savedCfg != nil {
				m.savedCfg = *msg.savedCfg
				m.dirty = m.cfg != m.savedCfg
			}
		}
		return m, fetchStatusCmd(m.cfg.ListenAddr)

	case tea.KeyMsg:
		if m.editing {
			return m.handleEditKey(msg)
		}
		return m.handleNormalKey(msg)
	}

	return m, nil
}

func (m Model) handleEditKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.editing = false
		m.editField = ""
		m.input.Blur()
		return m, nil
	case "enter":
		if err := m.applyEditValue(m.editField, m.input.Value()); err != nil {
			m.notice = err.Error()
			m.noticeErr = true
			return m, nil
		}
		m.editing = false
		m.editField = ""
		m.input.Blur()
		m.dirty = m.cfg != m.savedCfg
		m.notice = "Updated field (press 's' to save & apply)"
		m.noticeErr = false
		return m, nil
	}

	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

func (m Model) handleNormalKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "1":
		m.activeTab = tabOverview
		return m, nil
	case "2":
		m.activeTab = tabTemplates
		return m, nil
	case "3":
		m.activeTab = tabVisibility
		return m, nil
	case "4":
		m.activeTab = tabConnection
		return m, nil
	case "tab", "right", "l":
		m.activeTab = (m.activeTab + 1) % tabCount
		return m, nil
	case "shift+tab", "left", "h":
		m.activeTab = (m.activeTab + tabCount - 1) % tabCount
		return m, nil
	case "up", "k":
		if m.cursors[m.activeTab] > 0 {
			m.cursors[m.activeTab]--
		}
		return m, nil
	case "down", "j":
		maxIdx := m.maxCursorForTab(m.activeTab)
		if m.cursors[m.activeTab] < maxIdx {
			m.cursors[m.activeTab]++
		}
		return m, nil
	case "o":
		m.cfg.Enabled = !m.cfg.Enabled
		m.dirty = m.cfg != m.savedCfg
		return m, m.saveAndSyncCmd()
	case "s":
		return m, m.saveAndSyncCmd()
	case "t":
		return m, m.sendTestPulseCmd()
	case "r":
		if m.activeTab == tabTemplates {
			m.resetSelectedTemplate()
			m.dirty = m.cfg != m.savedCfg
			m.notice = "Reset template to default (press 's' to save)"
			m.noticeErr = false
		}
		return m, nil
	case " ", "enter":
		return m.activateSelectedItem()
	}
	return m, nil
}

func (m Model) maxCursorForTab(t tabID) int {
	switch t {
	case tabOverview:
		return 4
	case tabTemplates:
		return len(templateFieldDefs()) - 1
	case tabVisibility:
		return len(visibilityToggleDefs()) - 1
	case tabConnection:
		return len(connectionFieldDefs()) - 1
	default:
		return 0
	}
}

func (m Model) activateSelectedItem() (tea.Model, tea.Cmd) {
	idx := m.cursors[m.activeTab]
	switch m.activeTab {
	case tabOverview:
		switch idx {
		case 0: // Toggle system ON/OFF
			m.cfg.Enabled = !m.cfg.Enabled
			m.dirty = m.cfg != m.savedCfg
			return m, m.saveAndSyncCmd()
		case 1: // Start / Stop daemon
			return m, m.toggleDaemonCmd()
		case 2: // Send test pulse
			return m, m.sendTestPulseCmd()
		case 3: // Save & reload config
			return m, m.saveAndSyncCmd()
		case 4: // Reinstall global hooks
			return m, m.reinstallPluginCmd()
		}
	case tabTemplates:
		defs := templateFieldDefs()
		if idx >= 0 && idx < len(defs) {
			def := defs[idx]
			m.startEdit(def.key, def.get(m.cfg))
		}
	case tabVisibility:
		defs := visibilityToggleDefs()
		if idx >= 0 && idx < len(defs) {
			defs[idx].toggle(&m.cfg)
			m.dirty = m.cfg != m.savedCfg
			m.notice = fmt.Sprintf("Toggled %s (press 's' to save & apply)", defs[idx].label)
			m.noticeErr = false
		}
	case tabConnection:
		defs := connectionFieldDefs()
		if idx >= 0 && idx < len(defs) {
			def := defs[idx]
			m.startEdit(def.key, def.get(m.cfg))
		}
	}
	return m, nil
}

func (m *Model) startEdit(key, initial string) {
	m.editing = true
	m.editField = key
	m.input.SetValue(initial)
	m.input.CursorEnd()
	m.input.Focus()
}

func (m *Model) applyEditValue(key, val string) error {
	val = strings.TrimSpace(val)
	switch key {
	case "detailsTemplate":
		if val == "" {
			return fmt.Errorf("details template cannot be empty")
		}
		m.cfg.DetailsTemplate = val
	case "stateTemplate":
		if val == "" {
			return fmt.Errorf("state template cannot be empty")
		}
		m.cfg.StateTemplate = val
	case "largeTextTemplate":
		if val == "" {
			return fmt.Errorf("large text template cannot be empty")
		}
		m.cfg.LargeTextTemplate = val
	case "smallTextTemplate":
		if val == "" {
			return fmt.Errorf("small text template cannot be empty")
		}
		m.cfg.SmallTextTemplate = val
	case "largeImageKey":
		if val == "" {
			return fmt.Errorf("large image key cannot be empty")
		}
		m.cfg.LargeImageKey = val
	case "smallImageTemplate":
		if val == "" {
			return fmt.Errorf("small image key template cannot be empty")
		}
		m.cfg.SmallImageTemplate = val
	case "clientId":
		m.cfg.ClientID = val
	case "listenAddr":
		if val == "" || !strings.Contains(val, ":") {
			return fmt.Errorf("listenAddr must be host:port")
		}
		m.cfg.ListenAddr = val
	case "debounceMs":
		n, err := strconv.Atoi(val)
		if err != nil || n < 100 {
			return fmt.Errorf("debounceMs must be >= 100")
		}
		m.cfg.DebounceMs = n
	case "sessionStaleSeconds":
		n, err := strconv.Atoi(val)
		if err != nil || n < 5 {
			return fmt.Errorf("sessionStaleSeconds must be >= 5")
		}
		m.cfg.SessionStaleSec = n
	case "sessionDropSeconds":
		n, err := strconv.Atoi(val)
		if err != nil || n < 10 {
			return fmt.Errorf("sessionDropSeconds must be >= 10")
		}
		m.cfg.SessionDropSec = n
	case "daemonIdleSeconds":
		n, err := strconv.Atoi(val)
		if err != nil || n < 30 {
			return fmt.Errorf("daemonIdleSeconds must be >= 30")
		}
		m.cfg.DaemonIdleSec = n
	}
	return nil
}

func (m *Model) resetSelectedTemplate() {
	idx := m.cursors[tabTemplates]
	defs := templateFieldDefs()
	if idx >= 0 && idx < len(defs) {
		defs[idx].set(&m.cfg, defs[idx].defVal)
	}
}

func (m *Model) saveAndSyncCmd() tea.Cmd {
	cfg := m.cfg
	path := m.configPath
	return func() tea.Msg {
		if err := config.Save(path, cfg); err != nil {
			return actionResultMsg{err: fmt.Errorf("save config: %w", err)}
		}
		if daemon.HealthCheck(cfg.ListenAddr) {
			if err := daemon.Reload(cfg.ListenAddr); err != nil {
				return actionResultMsg{err: fmt.Errorf("saved, but reload failed: %w", err)}
			}
			state := "ON"
			if !cfg.Enabled {
				state = "OFF (presence cleared)"
			}
			return actionResultMsg{notice: "Saved & reloaded daemon — System " + state, savedCfg: &cfg}
		}
		if cfg.Enabled && cfg.ClientID != "" {
			if exe, err := resolveExecutable(); err == nil {
				if err := daemon.EnsureRunning(exe, cfg.ListenAddr); err != nil {
					return actionResultMsg{err: fmt.Errorf("saved, daemon start failed: %w", err), savedCfg: &cfg}
				}
				return actionResultMsg{notice: "Saved config & started daemon", savedCfg: &cfg}
			}
		}
		return actionResultMsg{notice: "Saved configuration", savedCfg: &cfg}
	}
}

func (m *Model) toggleDaemonCmd() tea.Cmd {
	addr := m.cfg.ListenAddr
	running := m.daemonRunning
	return func() tea.Msg {
		if running {
			if err := daemon.Shutdown(addr); err != nil {
				return actionResultMsg{err: err}
			}
			return actionResultMsg{notice: "Daemon stopped"}
		}
		exe, err := resolveExecutable()
		if err != nil {
			return actionResultMsg{err: err}
		}
		if err := daemon.EnsureRunning(exe, addr); err != nil {
			return actionResultMsg{err: err}
		}
		return actionResultMsg{notice: "Daemon started"}
	}
}

func (m *Model) sendTestPulseCmd() tea.Cmd {
	cfg := m.cfg
	return func() tea.Msg {
		if !cfg.Enabled {
			return actionResultMsg{err: fmt.Errorf("system is OFF — enable it first ('o')")}
		}
		if err := config.Save(m.configPath, cfg); err != nil {
			return actionResultMsg{err: err}
		}
		exe, err := resolveExecutable()
		if err != nil {
			return actionResultMsg{err: err}
		}
		if err := daemon.EnsureRunning(exe, cfg.ListenAddr); err != nil {
			return actionResultMsg{err: err}
		}
		_ = daemon.Reload(cfg.ListenAddr)

		ws := "agy-discord"
		if cwd, err := os.Getwd(); err == nil && cwd != "" {
			ws = filepath.Base(cwd)
		}
		err = daemon.SendEvent(cfg.ListenAddr, hook.SanitizedEvent{
			ConversationID: "tui-preview-pulse",
			Surface:        hook.SurfaceCLI,
			SurfaceLabel:   "CLI",
			WorkspaceName:  ws,
			ModelName:      "gemini-4-hydrogen-high",
			HookEventName:  "PostToolUse",
			ToolName:       "edit_file",
		})
		if err != nil {
			return actionResultMsg{err: err}
		}
		return actionResultMsg{notice: "Sent live Rich Presence test pulse to daemon"}
	}
}

func (m *Model) reinstallPluginCmd() tea.Cmd {
	cfg := m.cfg
	return func() tea.Msg {
		exe, err := os.Executable()
		if err != nil {
			return actionResultMsg{err: err}
		}
		res, err := installer.Install(installer.Options{
			BinarySource: exe,
			ClientID:     cfg.ClientID,
		})
		if err != nil {
			return actionResultMsg{err: err}
		}
		return actionResultMsg{notice: "Reinstalled global plugin at " + res.PluginDir}
	}
}

func resolveExecutable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if pluginDir, err := config.PluginDir(); err == nil {
		candidate := filepath.Join(pluginDir, "bin", filepath.Base(exe))
		if _, statErr := os.Stat(candidate); statErr == nil {
			return candidate, nil
		}
	}
	return exe, nil
}

// previewActivity computes what Discord Rich Presence will show given current unsaved TUI config.
func (m Model) previewActivity() *ipc.Activity {
	if !m.cfg.Enabled {
		return nil
	}
	var primary *daemon.Session
	activeCount := 0
	earliestStart := time.Now().Add(-4 * time.Minute)

	for i := range m.status.Sessions {
		s := &m.status.Sessions[i]
		if !m.cfg.IsSurfaceEnabled(s.Surface) {
			continue
		}
		if s.State == daemon.StateStarting || s.State == daemon.StateThinking || s.State == daemon.StateTool {
			activeCount++
		}
		if primary == nil {
			primary = s
		}
	}

	if primary == nil {
		sample := daemon.Session{
			ConversationID: "sample",
			Surface:        hook.SurfaceCLI,
			SurfaceLabel:   "CLI",
			WorkspaceName:  "agy-discord",
			ModelName:      "gemini-4-hydrogen-high",
			State:          daemon.StateTool,
			CurrentTool:    "edit_file",
			StartedAt:      earliestStart,
			UpdatedAt:      time.Now(),
		}
		if !m.cfg.IsSurfaceEnabled(sample.Surface) {
			return nil
		}
		return daemon.BuildActivityForSession(m.cfg, sample, 2, earliestStart)
	}

	if !m.cfg.ShowIdleSessions && activeCount == 0 {
		return nil
	}
	return daemon.BuildActivityForSession(m.cfg, *primary, activeCount, primary.StartedAt)
}
