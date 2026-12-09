package tui

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/Abdo30004/agy-discord/internal/config"
	"github.com/Abdo30004/agy-discord/internal/render"
	"github.com/charmbracelet/lipgloss"
)

type templateFieldDef struct {
	key    string
	label  string
	defVal string
	get    func(config.Config) string
	set    func(*config.Config, string)
}

func templateFieldDefs() []templateFieldDef {
	return []templateFieldDef{
		{
			key:    "detailsTemplate",
			label:  "Details (Line 1)",
			defVal: config.DefaultDetailsTemplate,
			get:    func(c config.Config) string { return c.DetailsTemplate },
			set:    func(c *config.Config, v string) { c.DetailsTemplate = v },
		},
		{
			key:    "stateTemplate",
			label:  "State (Line 2)",
			defVal: config.DefaultStateTemplate,
			get:    func(c config.Config) string { return c.StateTemplate },
			set:    func(c *config.Config, v string) { c.StateTemplate = v },
		},
		{
			key:    "largeTextTemplate",
			label:  "Large Image Hover Text",
			defVal: config.DefaultLargeTextTemplate,
			get:    func(c config.Config) string { return c.LargeTextTemplate },
			set:    func(c *config.Config, v string) { c.LargeTextTemplate = v },
		},
		{
			key:    "smallTextTemplate",
			label:  "Small Image Hover Text",
			defVal: config.DefaultSmallTextTemplate,
			get:    func(c config.Config) string { return c.SmallTextTemplate },
			set:    func(c *config.Config, v string) { c.SmallTextTemplate = v },
		},
		{
			key:    "largeImageKey",
			label:  "Large Image Asset Key",
			defVal: config.DefaultLargeImageKey,
			get:    func(c config.Config) string { return c.LargeImageKey },
			set:    func(c *config.Config, v string) { c.LargeImageKey = v },
		},
		{
			key:    "smallImageTemplate",
			label:  "Small Image Asset Key",
			defVal: config.DefaultSmallImageTpl,
			get:    func(c config.Config) string { return c.SmallImageTemplate },
			set:    func(c *config.Config, v string) { c.SmallImageTemplate = v },
		},
	}
}

type visibilityToggleDef struct {
	label  string
	desc   string
	get    func(config.Config) bool
	toggle func(*config.Config)
}

func visibilityToggleDefs() []visibilityToggleDef {
	return []visibilityToggleDef{
		{
			label:  "Show Workspace ({workspace})",
			desc:   "Display project folder name",
			get:    func(c config.Config) bool { return c.ShowWorkspace },
			toggle: func(c *config.Config) { c.ShowWorkspace = !c.ShowWorkspace },
		},
		{
			label:  "Show Model ({model})",
			desc:   "Display active Gemini model name",
			get:    func(c config.Config) bool { return c.ShowModel },
			toggle: func(c *config.Config) { c.ShowModel = !c.ShowModel },
		},
		{
			label:  "Show Tool / Action ({action}, {tool})",
			desc:   "Show current action vs generic 'Working'",
			get:    func(c config.Config) bool { return c.ShowTool },
			toggle: func(c *config.Config) { c.ShowTool = !c.ShowTool },
		},
		{
			label:  "Show Surface ({surface})",
			desc:   "Show CLI / IDE / App badge in text",
			get:    func(c config.Config) bool { return c.ShowSurface },
			toggle: func(c *config.Config) { c.ShowSurface = !c.ShowSurface },
		},
		{
			label:  "Show Elapsed Timer",
			desc:   "Include session start timestamp",
			get:    func(c config.Config) bool { return c.ShowTimer },
			toggle: func(c *config.Config) { c.ShowTimer = !c.ShowTimer },
		},
		{
			label:  "Show Active Count ({active_suffix})",
			desc:   "Append '(N active)' when >1 session is busy",
			get:    func(c config.Config) bool { return c.ShowActiveCount },
			toggle: func(c *config.Config) { c.ShowActiveCount = !c.ShowActiveCount },
		},
		{
			label:  "Show Idle Presence",
			desc:   "Off clears Discord status when all sessions are idle",
			get:    func(c config.Config) bool { return c.ShowIdleSessions },
			toggle: func(c *config.Config) { c.ShowIdleSessions = !c.ShowIdleSessions },
		},
		{
			label:  "Show Large Image Asset",
			desc:   "Include large_image and large_text",
			get:    func(c config.Config) bool { return c.ShowLargeImage },
			toggle: func(c *config.Config) { c.ShowLargeImage = !c.ShowLargeImage },
		},
		{
			label:  "Show Small Surface Icon",
			desc:   "Include small_image and small_text",
			get:    func(c config.Config) bool { return c.ShowSmallImage },
			toggle: func(c *config.Config) { c.ShowSmallImage = !c.ShowSmallImage },
		},
		{
			label:  "Surface Filter: Antigravity CLI",
			desc:   "Track sessions from agy CLI",
			get:    func(c config.Config) bool { return c.EnableCLI },
			toggle: func(c *config.Config) { c.EnableCLI = !c.EnableCLI },
		},
		{
			label:  "Surface Filter: Antigravity IDE / VS Code",
			desc:   "Track sessions from IDE & VS Code extension",
			get:    func(c config.Config) bool { return c.EnableIDE },
			toggle: func(c *config.Config) { c.EnableIDE = !c.EnableIDE },
		},
		{
			label:  "Surface Filter: Antigravity 2.0 App",
			desc:   "Track sessions from desktop Antigravity App",
			get:    func(c config.Config) bool { return c.EnableApp },
			toggle: func(c *config.Config) { c.EnableApp = !c.EnableApp },
		},
	}
}

type connectionFieldDef struct {
	key   string
	label string
	get   func(config.Config) string
}

func connectionFieldDefs() []connectionFieldDef {
	return []connectionFieldDef{
		{key: "clientId", label: "Discord Application Client ID", get: func(c config.Config) string { return c.ClientID }},
		{key: "listenAddr", label: "Daemon Listen Address", get: func(c config.Config) string { return c.ListenAddr }},
		{key: "debounceMs", label: "Discord Debounce Window (ms)", get: func(c config.Config) string { return strconv.Itoa(c.DebounceMs) }},
		{key: "sessionStaleSeconds", label: "Session Stale Timeout (s)", get: func(c config.Config) string { return strconv.Itoa(c.SessionStaleSec) }},
		{key: "sessionDropSeconds", label: "Session Drop Timeout (s)", get: func(c config.Config) string { return strconv.Itoa(c.SessionDropSec) }},
		{key: "daemonIdleSeconds", label: "Daemon Auto-Exit Idle (s)", get: func(c config.Config) string { return strconv.Itoa(c.DaemonIdleSec) }},
	}
}

// View renders the complete TUI frame.
func (m Model) View() string {
	var sections []string
	sections = append(sections, m.renderHeader())
	sections = append(sections, m.renderTabs())

	switch m.activeTab {
	case tabOverview:
		sections = append(sections, m.renderOverviewTab())
	case tabTemplates:
		sections = append(sections, m.renderTemplatesTab())
	case tabVisibility:
		sections = append(sections, m.renderVisibilityTab())
	case tabConnection:
		sections = append(sections, m.renderConnectionTab())
	}

	sections = append(sections, m.renderFooter())
	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

func (m Model) renderHeader() string {
	title := styleTitle.Render(" agy-discord ") + " " + styleSubtitle.Render("Antigravity Rich Presence Control Center")

	sysPill := stylePillRed.Render("SYSTEM OFF")
	if m.cfg.Enabled {
		sysPill = stylePillGreen.Render("SYSTEM ON")
	}

	daemonPill := stylePillMuted.Render("DAEMON STOPPED")
	if m.daemonRunning {
		daemonPill = stylePillGreen.Render(fmt.Sprintf("DAEMON PID %d", m.status.PID))
	}

	discordPill := stylePillMuted.Render("DISCORD IDLE")
	if m.cfg.ClientID == "" {
		discordPill = stylePillYellow.Render("NO CLIENT ID")
	} else if m.daemonRunning && m.status.DiscordConnected {
		discordPill = stylePillGreen.Render("DISCORD CONNECTED")
	} else if m.daemonRunning && m.status.DiscordError != "" {
		discordPill = stylePillRed.Render("DISCORD ERR")
	}

	sessPill := stylePillMuted.Render(fmt.Sprintf("SESSIONS: %d", len(m.status.Sessions)))

	dirtyPill := ""
	if m.dirty {
		dirtyPill = " " + stylePillYellow.Render("UNSAVED")
	}

	pills := strings.Join([]string{sysPill, daemonPill, discordPill, sessPill}, " ") + dirtyPill
	return title + "\n" + pills
}

func (m Model) renderTabs() string {
	names := []string{
		"[1] Overview",
		"[2] Templates",
		"[3] Visibility & Surfaces",
		"[4] Connection & Timing",
	}
	var rendered []string
	for i, name := range names {
		if tabID(i) == m.activeTab {
			rendered = append(rendered, styleTabActive.Render(name))
		} else {
			rendered = append(rendered, styleTabInactive.Render(name))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, rendered...)
}

func (m Model) renderOverviewTab() string {
	actions := []struct {
		label string
		val   string
	}{
		{label: "Master System Switch", val: boolBadge(m.cfg.Enabled, "ON (active)", "OFF (muted)")},
		{label: "Background Daemon", val: boolBadge(m.daemonRunning, "Running — press Enter to stop", "Stopped — press Enter to start")},
		{label: "Send Live Test Pulse", val: "Push sample Rich Presence event"},
		{label: "Save & Reload Daemon", val: "Write config.json & refresh Discord"},
		{label: "Reinstall Global Hooks", val: "Sync ~/.gemini/config/plugins/agy-discord"},
	}

	var leftLines []string
	leftLines = append(leftLines, styleSectionHeader.Render("System Controls"))
	leftLines = append(leftLines, "")
	for i, act := range actions {
		prefix := "  "
		label := styleNormalRow.Render(act.label)
		if i == m.cursors[tabOverview] {
			prefix = styleCursor.Render("▸ ")
			label = styleSelectedRow.Render(act.label)
		}
		leftLines = append(leftLines, fmt.Sprintf("%s%-26s %s", prefix, label, act.val))
	}

	leftPanel := stylePanel.Width(58).Render(strings.Join(leftLines, "\n"))
	rightPanel := m.renderPreviewCard(44)

	topRow := lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, " ", rightPanel)

	var sessLines []string
	sessLines = append(sessLines, styleSectionHeader.Render("Live Tracked Sessions (CLI / IDE / VS Code / App)"))
	if !m.daemonRunning {
		sessLines = append(sessLines, styleHint.Render("Daemon is stopped. Start it or run any Antigravity hook to track live sessions."))
	} else if len(m.status.Sessions) == 0 {
		sessLines = append(sessLines, styleHint.Render("Daemon is running with 0 active sessions. Press 't' to send a test pulse."))
	} else {
		for _, s := range m.status.Sessions {
			age := time.Since(s.UpdatedAt).Round(time.Second)
			tool := s.CurrentTool
			if tool == "" {
				tool = "-"
			}
			sessLines = append(sessLines, fmt.Sprintf("  %-4s %-18s %-22s state=%-8s tool=%-14s (%s ago)",
				strings.ToUpper(s.Surface), truncate(s.WorkspaceName, 18), truncate(s.ModelName, 22), s.State, truncate(tool, 14), age))
		}
	}
	if m.status.DiscordError != "" {
		sessLines = append(sessLines, styleError.Render("Discord IPC: "+m.status.DiscordError))
	}

	bottomPanel := stylePanel.Width(104).Render(strings.Join(sessLines, "\n"))
	return lipgloss.JoinVertical(lipgloss.Left, topRow, bottomPanel)
}

func (m Model) renderTemplatesTab() string {
	defs := templateFieldDefs()
	var leftLines []string
	leftLines = append(leftLines, styleSectionHeader.Render("Rich Presence Part Templates"))
	leftLines = append(leftLines, styleHint.Render("Enter: edit   r: reset field to default   s: save & reload"))
	leftLines = append(leftLines, "")

	for i, d := range defs {
		prefix := "  "
		label := styleNormalRow.Render(d.label)
		if i == m.cursors[tabTemplates] {
			prefix = styleCursor.Render("▸ ")
			label = styleSelectedRow.Render(d.label)
		}
		val := d.get(m.cfg)
		if m.editing && m.editField == d.key {
			leftLines = append(leftLines, fmt.Sprintf("%s%s", prefix, label))
			leftLines = append(leftLines, "    "+m.input.View())
		} else {
			leftLines = append(leftLines, fmt.Sprintf("%s%-24s %s", prefix, label, stylePillMuted.Render(val)))
		}
	}

	leftPanel := styleActivePanel.Width(60).Render(strings.Join(leftLines, "\n"))

	var rightLines []string
	rightLines = append(rightLines, m.renderPreviewCard(42))
	rightLines = append(rightLines, "")

	var phLines []string
	phLines = append(phLines, styleSectionHeader.Render("Available Variable Placeholders"))
	for _, ph := range render.Placeholders() {
		phLines = append(phLines, fmt.Sprintf("%-16s %s", styleSelectedRow.Render(ph.Token), styleHint.Render(ph.Description+" (e.g. "+ph.Example+")")))
	}
	rightLines = append(rightLines, stylePanel.Width(42).Render(strings.Join(phLines, "\n")))

	return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, " ", lipgloss.JoinVertical(lipgloss.Left, rightLines...))
}

func (m Model) renderVisibilityTab() string {
	defs := visibilityToggleDefs()
	var leftLines []string
	leftLines = append(leftLines, styleSectionHeader.Render("Visibility & Surface Toggles"))
	leftLines = append(leftLines, styleHint.Render("Space/Enter: toggle   s: save & apply to Discord"))
	leftLines = append(leftLines, "")

	for i, d := range defs {
		prefix := "  "
		label := styleNormalRow.Render(d.label)
		if i == m.cursors[tabVisibility] {
			prefix = styleCursor.Render("▸ ")
			label = styleSelectedRow.Render(d.label)
		}
		badge := stylePillMuted.Render("OFF")
		if d.get(m.cfg) {
			badge = stylePillGreen.Render("ON ")
		}
		leftLines = append(leftLines, fmt.Sprintf("%s%s %-40s %s", prefix, badge, label, styleHint.Render(d.desc)))
	}

	leftPanel := stylePanel.Width(64).Render(strings.Join(leftLines, "\n"))
	rightPanel := m.renderPreviewCard(39)
	return lipgloss.JoinHorizontal(lipgloss.Top, leftPanel, " ", rightPanel)
}

func (m Model) renderConnectionTab() string {
	defs := connectionFieldDefs()
	var lines []string
	lines = append(lines, styleSectionHeader.Render("Discord Connection & Timing"))
	lines = append(lines, styleHint.Render("Enter: edit value   s: save & reload daemon"))
	lines = append(lines, "")

	for i, d := range defs {
		prefix := "  "
		label := styleNormalRow.Render(d.label)
		if i == m.cursors[tabConnection] {
			prefix = styleCursor.Render("▸ ")
			label = styleSelectedRow.Render(d.label)
		}
		val := d.get(m.cfg)
		if val == "" {
			val = "(not set)"
		}
		if m.editing && m.editField == d.key {
			lines = append(lines, fmt.Sprintf("%s%s", prefix, label))
			lines = append(lines, "    "+m.input.View())
		} else {
			lines = append(lines, fmt.Sprintf("%s%-32s %s", prefix, label, stylePillMuted.Render(val)))
		}
	}

	lines = append(lines, "")
	lines = append(lines, styleHint.Render("Config file: "+m.configPath))
	return stylePanel.Width(80).Render(strings.Join(lines, "\n"))
}

func (m Model) renderPreviewCard(width int) string {
	act := m.previewActivity()
	var lines []string
	lines = append(lines, styleSectionHeader.Render("LIVE DISCORD PREVIEW"))
	lines = append(lines, "")

	if !m.cfg.Enabled {
		lines = append(lines, styleError.Render("Rich Presence Disabled"))
		lines = append(lines, styleHint.Render("Press 'o' to turn system ON."))
		return styleDiscordCard.Width(width).Render(strings.Join(lines, "\n"))
	}
	if act == nil {
		lines = append(lines, styleHint.Render("Presence Cleared (Hidden)"))
		lines = append(lines, styleHint.Render("All active surfaces hidden or idle."))
		return styleDiscordCard.Width(width).Render(strings.Join(lines, "\n"))
	}

	lines = append(lines, styleSelectedRow.Render("Antigravity"))
	if act.Details != "" {
		lines = append(lines, styleNormalRow.Render(act.Details))
	}
	if act.State != "" {
		lines = append(lines, styleNormalRow.Render(act.State))
	}
	if act.Timestamps != nil && act.Timestamps.Start > 0 {
		lines = append(lines, styleHint.Render("04:12 elapsed"))
	}
	if act.Assets != nil {
		lines = append(lines, "")
		if act.Assets.LargeImage != "" || act.Assets.LargeText != "" {
			lines = append(lines, styleHint.Render(fmt.Sprintf("Large [%s]: %s", act.Assets.LargeImage, act.Assets.LargeText)))
		}
		if act.Assets.SmallImage != "" || act.Assets.SmallText != "" {
			lines = append(lines, styleHint.Render(fmt.Sprintf("Small [%s]: %s", act.Assets.SmallImage, act.Assets.SmallText)))
		}
	}
	return styleDiscordCard.Width(width).Render(strings.Join(lines, "\n"))
}

func (m Model) renderFooter() string {
	msgLine := ""
	if m.notice != "" {
		if m.noticeErr {
			msgLine = styleError.Render("Error: "+m.notice) + "\n"
		} else {
			msgLine = styleSuccess.Render(m.notice) + "\n"
		}
	} else if m.lastFetchErr != "" {
		msgLine = styleError.Render("Status fetch: "+m.lastFetchErr) + "\n"
	}

	help := "Tab/1-4: switch tab • ↑/↓: navigate • Space/Enter: toggle/edit • o: system ON/OFF • s: save & reload • t: test pulse • q: quit"
	if m.editing {
		help = "Editing field — Enter: apply • Esc: cancel"
	}
	return msgLine + styleHint.Render(help)
}

func boolBadge(v bool, onLabel, offLabel string) string {
	if v {
		return stylePillGreen.Render(onLabel)
	}
	return stylePillRed.Render(offLabel)
}

func truncate(s string, max int) string {
	if s == "" {
		return "-"
	}
	if len(s) <= max {
		return s
	}
	return s[:max-1] + "…"
}
