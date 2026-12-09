package render

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/Abdo30004/agy-discord/internal/config"
)

// PlaceholderDoc describes a supported template variable for display in the TUI.
type PlaceholderDoc struct {
	Token       string
	Description string
	Example     string
}

// Placeholders returns the documented list of template placeholders.
func Placeholders() []PlaceholderDoc {
	return []PlaceholderDoc{
		{Token: "{workspace}", Description: "Workspace folder name", Example: "agy-discord"},
		{Token: "{model}", Description: "Active model identifier", Example: "gemini-4-hydrogen-high"},
		{Token: "{action}", Description: "Friendly activity label", Example: "Editing files"},
		{Token: "{tool}", Description: "Raw tool name", Example: "edit_file"},
		{Token: "{state}", Description: "Session lifecycle state", Example: "tool"},
		{Token: "{surface}", Description: "Antigravity surface name", Example: "CLI"},
		{Token: "{surface_key}", Description: "Surface asset key", Example: "cli"},
		{Token: "{active_count}", Description: "Number of active sessions", Example: "2"},
		{Token: "{active_suffix}", Description: "Multi-session tag when >1", Example: " (2 active)"},
	}
}

// Vars holds the resolved values available to Rich Presence templates.
type Vars struct {
	Workspace   string
	Model       string
	Action      string
	Tool        string
	State       string
	Surface     string
	SurfaceKey  string
	ActiveCount int
}

var multiSpaceRe = regexp.MustCompile(`\s{2,}`)

// Template renders tpl with vars while honoring visibility toggles in cfg
// and cleaning up dangling separators or empty parentheses when fields are hidden.
func Template(tpl string, cfg config.Config, vars Vars) string {
	ws := ""
	if cfg.ShowWorkspace {
		ws = strings.TrimSpace(vars.Workspace)
	}
	model := ""
	if cfg.ShowModel {
		model = strings.TrimSpace(vars.Model)
	}
	tool := ""
	action := strings.TrimSpace(vars.Action)
	if cfg.ShowTool {
		tool = strings.TrimSpace(vars.Tool)
	} else if vars.State == "tool" {
		action = "Working"
	}
	surface := ""
	if cfg.ShowSurface {
		surface = strings.TrimSpace(vars.Surface)
	}

	activeSuffix := ""
	if cfg.ShowActiveCount && vars.ActiveCount > 1 {
		activeSuffix = fmt.Sprintf(" (%d active)", vars.ActiveCount)
	}

	replacer := strings.NewReplacer(
		"{workspace}", ws,
		"{model}", model,
		"{action}", action,
		"{tool}", tool,
		"{state}", strings.TrimSpace(vars.State),
		"{surface}", surface,
		"{surface_key}", strings.TrimSpace(vars.SurfaceKey),
		"{active_count}", fmt.Sprintf("%d", vars.ActiveCount),
		"{active_suffix}", activeSuffix,
	)

	out := replacer.Replace(tpl)
	out = cleanupText(out)
	return ClampRPC(out)
}

func cleanupText(s string) string {
	s = strings.TrimSpace(s)
	// Remove empty parens/brackets left by hidden placeholders.
	for _, empty := range []string{"()", "[]", "{}"} {
		s = strings.ReplaceAll(s, empty, "")
	}
	// Collapse dangling separator phrases such as "Working on " or "Antigravity • ".
	s = multiSpaceRe.ReplaceAllString(s, " ")
	for _, sep := range []string{"•", "|", "-", "—", ":"} {
		s = strings.ReplaceAll(s, sep+" "+sep, sep)
		s = strings.TrimSpace(s)
		s = strings.TrimPrefix(s, sep)
		s = strings.TrimSuffix(s, sep)
		s = strings.TrimSpace(s)
	}
	for _, prefix := range []string{"Working on", "In", "Using"} {
		if strings.EqualFold(s, prefix) {
			s = "Antigravity"
		}
	}
	return strings.TrimSpace(multiSpaceRe.ReplaceAllString(s, " "))
}

// ClampRPC enforces Discord's 2..128 character bounds for Rich Presence strings.
func ClampRPC(s string) string {
	s = strings.TrimSpace(s)
	if s == "" {
		return ""
	}
	if len(s) == 1 {
		return s + " "
	}
	if len(s) > 128 {
		return s[:125] + "..."
	}
	return s
}
