package daemon

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/kasep/agy-discord/internal/config"
	"github.com/kasep/agy-discord/internal/hook"
	"github.com/kasep/agy-discord/internal/ipc"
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
// Returns nil when no sessions are tracked.
func (r *Registry) BuildActivity(cfg config.Config) *ipc.Activity {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if len(r.sessions) == 0 {
		return nil
	}

	var primary *Session
	activeCount := 0
	earliestStart := time.Time{}

	for _, s := range r.sessions {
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

	details := "Antigravity Agent"
	if cfg.ShowWorkspace && primary.WorkspaceName != "" {
		details = "Working on " + primary.WorkspaceName
	}

	action := formatAction(primary, cfg.ShowTool)
	surfaceTag := primary.SurfaceLabel
	if surfaceTag == "" {
		surfaceTag = "Antigravity"
	}

	stateLine := fmt.Sprintf("%s • %s", action, surfaceTag)
	if activeCount > 1 {
		stateLine = fmt.Sprintf("%s • %s (%d active)", action, surfaceTag, activeCount)
	}

	largeText := "Antigravity"
	if cfg.ShowModel && primary.ModelName != "" {
		largeText = "Antigravity • " + primary.ModelName
	}

	act := &ipc.Activity{
		Details: clampRPCString(details),
		State:   clampRPCString(stateLine),
		Assets: &ipc.Assets{
			LargeImage: cfg.LargeImageKey,
			LargeText:  clampRPCString(largeText),
			SmallImage: primary.Surface,
			SmallText:  clampRPCString(surfaceTag),
		},
	}

	if !earliestStart.IsZero() {
		act.Timestamps = &ipc.Timestamps{
			Start: earliestStart.Unix(),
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
			return "Running tool"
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

func clampRPCString(s string) string {
	s = strings.TrimSpace(s)
	if len(s) == 1 {
		return s + " "
	}
	if len(s) > 128 {
		return s[:125] + "..."
	}
	return s
}
