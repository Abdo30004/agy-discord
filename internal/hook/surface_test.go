package hook

import "testing"

func TestDetectSurface(t *testing.T) {
	cases := []struct {
		name       string
		transcript string
		artifact   string
		want       string
	}{
		{
			name:       "cli windows path",
			transcript: `C:\Users\dev\.gemini\antigravity-cli\brain\123\transcript.jsonl`,
			want:       SurfaceCLI,
		},
		{
			name:       "ide unix path",
			transcript: `/home/dev/.gemini/antigravity-ide/brain/123/transcript.jsonl`,
			want:       SurfaceIDE,
		},
		{
			name:     "app artifact path",
			artifact: `/Users/dev/.gemini/antigravity/artifacts`,
			want:     SurfaceApp,
		},
		{
			name: "fallback",
			want: SurfaceAny,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _ := DetectSurface(tc.transcript, tc.artifact)
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestSanitizeStripsPromptsAndArgs(t *testing.T) {
	raw := []byte(`{
		"conversationId": "conv-1",
		"workspacePaths": ["C:\\Users\\dev\\repos\\agy-discord"],
		"transcriptPath": "C:\\Users\\dev\\.gemini\\antigravity-cli\\brain\\conv-1\\transcript.jsonl",
		"modelName": "gemini-3-pro",
		"lastUserInput": "SUPER SECRET PROMPT",
		"hookEventName": "PreToolUse",
		"toolCall": {
			"id": "toolu_1",
			"name": "run_command",
			"args": {"CommandLine": "echo secret_token"}
		}
	}`)

	p, err := ParsePayload(raw)
	if err != nil {
		t.Fatalf("ParsePayload failed: %v", err)
	}
	ev := p.Sanitize()
	if ev.WorkspaceName != "agy-discord" {
		t.Fatalf("expected workspaceName agy-discord, got %q", ev.WorkspaceName)
	}
	if ev.Surface != SurfaceCLI {
		t.Fatalf("expected surface cli, got %q", ev.Surface)
	}
	if ev.ToolName != "run_command" {
		t.Fatalf("expected toolName run_command, got %q", ev.ToolName)
	}

	if got := extractWorkspaceName([]string{"/home/dev/projects/my-app/"}, ""); got != "my-app" {
		t.Fatalf("expected my-app for posix path, got %q", got)
	}
}
