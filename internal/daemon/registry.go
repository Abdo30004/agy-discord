package daemon

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Abdo30004/agy-discord/internal/config"
	"github.com/Abdo30004/agy-discord/internal/hook"
	"github.com/Abdo30004/agy-discord/internal/ipc"
	"github.com/Abdo30004/agy-discord/internal/render"
)

// SessionState represents the current lifecycle phase of a tracked conversation.
type SessionState string

const (
	StateStarting SessionState = "starting"
	StateThinking SessionState = "thinking"
	StateTool     SessionState = "tool"
	StateIdle     SessionState = "idle"
	StateError    SessionState = "error"
)

// Session holds sanitized telemetry for one Antigravity conversation.
type Session struct {
	ConversationID string       `json:"conversationId"`
	Surface        string       `json:"surface"`
	SurfaceLabel   string       `json:"surfaceLabel"`
	WorkspaceName  string       `json:"workspaceName,omitempty"`
	ModelName      string       `json:"modelName,omitempty"`
	State          SessionState `json:"state"`
	CurrentTool    string       `json:"currentTool,omitempty"`
	StartedAt      time.Time    `json:"startedAt"`
	UpdatedAt      time.Time    `json:"updatedAt"`
}

// Registry tracks active and recently-idle Antigravity sessions across all surfaces.
type Registry struct {
	mu       sync.RWMutex
	sessions map[string]*Session
}

// NewRegistry creates an empty session registry.
func NewRegistry() *Registry {
	return &Registry{
		sessions: make(map[string]*Session),
	}
}

// Apply ingests a sanitized hook event and returns true if the event represents
// a major state transition (session start, turn stop, or first activity) that
// should flush immediately rather than waiting for the debounce window.
func (r *Registry) Apply(ev hook.SanitizedEvent, now time.Time) (immediate bool) {
	r.mu.Lock()
	defer r.mu.Unlock()

	id := ev.ConversationID
	if id == "" {
		id = fmt.Sprintf("anon-%s-%s", ev.Surface, ev.WorkspaceName)
	}

	sess, exists := r.sessions[id]
	if !exists {
		sess = &Session{
			ConversationID: id,
			StartedAt:      now,
		}
		r.sessions[id] = sess
		immediate = true
	}

	if ev.Surface != "" {
		sess.Surface = ev.Surface
	}
	if ev.SurfaceLabel != "" {
		sess.SurfaceLabel = ev.SurfaceLabel
	}
	if ev.WorkspaceName != "" {
		sess.WorkspaceName = ev.WorkspaceName
	}
	if ev.ModelName != "" {
		sess.ModelName = ev.ModelName
	}
	sess.UpdatedAt = now

	prevState := sess.State
	switch ev.HookEventName {
	case "SessionStart":
		sess.State = StateStarting
		sess.CurrentTool = ""
		immediate = true
	case "PreInvocation":
		sess.State = StateThinking
		sess.CurrentTool = ""
		if ev.InvocationNum == 0 || prevState == StateIdle {
			immediate = true
		}
	case "PreToolUse":
		sess.State = StateTool
		sess.CurrentTool = ev.ToolName
	case "PostToolUse":
		if ev.ToolError {
			sess.State = StateError
			sess.CurrentTool = ""
		} else if ev.ToolName != "" {
			sess.State = StateTool
			sess.CurrentTool = ev.ToolName
		} else {
			sess.State = StateThinking
			sess.CurrentTool = ""
		}
	case "PostInvocation":
		sess.State = StateThinking
		sess.CurrentTool = ""
	case "Stop":
		if ev.TerminationReason == "ERROR" || ev.ToolError {
			sess.State = StateError
		} else {
			sess.State = StateIdle
		}
		sess.CurrentTool = ""
		immediate = true
	default:
		if sess.State == "" {
			sess.State = StateThinking
		}
	}

	return immediate
}

// Reap transitions stale active sessions to idle and removes expired sessions.
func (r *Registry) Reap(now time.Time, staleTTL, dropTTL time.Duration) (changed bool, total int) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for id, s := range r.sessions {
		age := now.Sub(s.UpdatedAt)
		if age >= dropTTL {
			delete(r.sessions, id)
			changed = true
			continue
		}
		if s.State != StateIdle && age >= staleTTL {
			s.State = StateIdle
			s.CurrentTool = ""
			changed = true
		}
	}
	return changed, len(r.sessions)
}

// Snapshot returns a sorted copy of all tracked sessions (newest first).
func (r *Registry) Snapshot() []Session {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := make([]Session, 0, len(r.sessions))
	for _, s := range r.sessions {
		out = append(out, *s)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	return out
}

// BuildActivity computes the aggregated Discord Rich Presence activity across all sessions.
// Returns nil when disabled, no matching sessions exist, or idle sessions are hidden.
func (r *Registry) BuildActivity(cfg config.Config) *ipc.Activity {
	if !cfg.Enabled {
		return nil
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.sessions) == 0 {
		return nil
	}

	var primary *Session
	activeCount := 0
	earliestStart := time.Time{}

	for _, s := range r.sessions {
		if !cfg.IsSurfaceEnabled(s.Surface) {
			continue
		}
		if isActiveState(s.State) {
			activeCount++
		}
		if earliestStart.IsZero() || s.StartedAt.Before(earliestStart) {
			earliestStart = s.StartedAt
		}
		if primary == nil || sessionPriority(s) > sessionPriority(primary) {
			primary = s
		}
	}

	if primary == nil {
		return nil
	}
	if !cfg.ShowIdleSessions && activeCount == 0 {
		return nil
	}

	return BuildActivityForSession(cfg, *primary, activeCount, earliestStart)
}

// BuildActivityForSession renders an ipc.Activity for a single primary session
// and active session count. Used by both the daemon and the TUI live preview.
func BuildActivityForSession(cfg config.Config, primary Session, activeCount int, startAt time.Time) *ipc.Activity {
	if !cfg.Enabled {
		return nil
	}
	surfaceTag := primary.SurfaceLabel
	if surfaceTag == "" {
		surfaceTag = "Antigravity"
	}

	vars := render.Vars{
		Workspace:   primary.WorkspaceName,
		Model:       primary.ModelName,
		Action:      formatAction(&primary, cfg.ShowTool),
		Tool:        primary.CurrentTool,
		State:       string(primary.State),
		Surface:     surfaceTag,
		SurfaceKey:  primary.Surface,
		ActiveCount: activeCount,
	}

	act := &ipc.Activity{
		Details: render.Template(cfg.DetailsTemplate, cfg, vars),
		State:   render.Template(cfg.StateTemplate, cfg, vars),
	}

	if cfg.ShowLargeImage || cfg.ShowSmallImage {
		assets := &ipc.Assets{}
		if cfg.ShowLargeImage {
			assets.LargeImage = strings.TrimSpace(cfg.LargeImageKey)
			assets.LargeText = render.Template(cfg.LargeTextTemplate, cfg, vars)
		}
		if cfg.ShowSmallImage {
			assets.SmallImage = render.Template(cfg.SmallImageTemplate, cfg, vars)
			assets.SmallText = render.Template(cfg.SmallTextTemplate, cfg, vars)
		}
		act.Assets = assets
	}

	if cfg.ShowTimer && !startAt.IsZero() {
		act.Timestamps = &ipc.Timestamps{
			Start: startAt.Unix(),
		}
	}

	return act
}

func isActiveState(s SessionState) bool {
	return s == StateStarting || s == StateThinking || s == StateTool
}

func sessionPriority(s *Session) int64 {
	var tier int64
	switch s.State {
	case StateTool:
		tier = 4
	case StateThinking:
		tier = 3
	case StateStarting:
		tier = 2
	case StateError:
		tier = 1
	default:
		tier = 0
	}
	return tier*1_000_000_000_000 + s.UpdatedAt.UnixMilli()
}

func formatAction(s *Session, showTool bool) string {
	switch s.State {
	case StateStarting:
		return "Starting session"
	case StateThinking:
		return "Thinking"
	case StateTool:
		if !showTool || s.CurrentTool == "" {
			return "Working"
		}
		return friendlyToolLabel(s.CurrentTool)
	case StateError:
		return "Stopped with error"
	case StateIdle:
		return "Idle"
	default:
		return "Active"
	}
}

func friendlyToolLabel(name string) string {
	switch name {
	case "run_command", "command_status", "send_command_input":
		return "Running command"
	case "read_file", "view_file", "view_file_outline", "view_code_item":
		return "Reading code"
	case "write_file", "edit_file", "write_to_file", "replace_file_content", "multi_replace_file_content":
		return "Editing files"
	case "search_web", "read_url_content":
		return "Researching web"
	case "grep_search", "find_by_name", "list_dir":
		return "Searching codebase"
	case "invoke_subagent", "send_message":
		return "Coordinating subagent"
	default:
		if strings.HasPrefix(name, "browser_") {
			return "Using browser"
		}
		return "Running " + name
	}
}
