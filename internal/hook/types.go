package hook

import (
	"encoding/json"
	"path"
	"strings"
)

// ToolCall represents the tool invocation payload inside PreToolUse / PostToolUse.
type ToolCall struct {
	ID   string         `json:"id,omitempty"`
	Name string         `json:"name,omitempty"`
	Args map[string]any `json:"args,omitempty"`
}

// Payload represents the camelCase JSON sent by Antigravity hooks on stdin.
type Payload struct {
	ConversationID        string    `json:"conversationId"`
	WorkspacePaths        []string  `json:"workspacePaths,omitempty"`
	TranscriptPath        string    `json:"transcriptPath,omitempty"`
	ArtifactDirectoryPath string    `json:"artifactDirectoryPath,omitempty"`
	ModelName             string    `json:"modelName,omitempty"`
	LastUserInput         string    `json:"lastUserInput,omitempty"`
	HookEventName         string    `json:"hookEventName"`
	Cwd                   string    `json:"cwd,omitempty"`
	ToolCall              *ToolCall `json:"toolCall,omitempty"`
	StepIdx               int       `json:"stepIdx,omitempty"`
	InvocationNum         int       `json:"invocationNum,omitempty"`
	InitialNumSteps       int       `json:"initialNumSteps,omitempty"`
	ExecutionNum          int       `json:"executionNum,omitempty"`
	TerminationReason     string    `json:"terminationReason,omitempty"`
	Error                 string    `json:"error,omitempty"`
	FullyIdle             bool      `json:"fullyIdle,omitempty"`
	ContinuationActive    bool      `json:"continuationActive,omitempty"`
}

// SanitizedEvent is the privacy-preserving event sent from the emitter to the daemon.
// Raw prompts and tool arguments are intentionally stripped.
type SanitizedEvent struct {
	ConversationID    string `json:"conversationId"`
	Surface           string `json:"surface"`
	SurfaceLabel      string `json:"surfaceLabel"`
	WorkspaceName     string `json:"workspaceName,omitempty"`
	ModelName         string `json:"modelName,omitempty"`
	HookEventName     string `json:"hookEventName"`
	ToolName          string `json:"toolName,omitempty"`
	ToolError         bool   `json:"toolError,omitempty"`
	InvocationNum     int    `json:"invocationNum,omitempty"`
	TerminationReason string `json:"terminationReason,omitempty"`
}

// ParsePayload decodes an Antigravity hook stdin JSON object.
func ParsePayload(data []byte) (Payload, error) {
	var p Payload
	err := json.Unmarshal(data, &p)
	return p, err
}

// Sanitize converts a raw hook payload into a safe telemetry event.
func (p Payload) Sanitize() SanitizedEvent {
	surface, label := DetectSurface(p.TranscriptPath, p.ArtifactDirectoryPath)
	ev := SanitizedEvent{
		ConversationID:    strings.TrimSpace(p.ConversationID),
		Surface:           surface,
		SurfaceLabel:      label,
		WorkspaceName:     extractWorkspaceName(p.WorkspacePaths, p.Cwd),
		ModelName:         strings.TrimSpace(p.ModelName),
		HookEventName:     strings.TrimSpace(p.HookEventName),
		ToolError:         strings.TrimSpace(p.Error) != "",
		InvocationNum:     p.InvocationNum,
		TerminationReason: strings.TrimSpace(p.TerminationReason),
	}
	if p.ToolCall != nil {
		ev.ToolName = strings.TrimSpace(p.ToolCall.Name)
	}
	return ev
}

func extractWorkspaceName(paths []string, cwd string) string {
	target := ""
	if len(paths) > 0 && strings.TrimSpace(paths[0]) != "" {
		target = strings.TrimSpace(paths[0])
	} else if strings.TrimSpace(cwd) != "" {
		target = strings.TrimSpace(cwd)
	}
	if target == "" {
		return ""
	}
	normalized := strings.ReplaceAll(target, "\\", "/")
	cleaned := path.Clean(normalized)
	base := path.Base(cleaned)
	if base == "." || base == "/" {
		return cleaned
	}
	return base
}
