package cli_test

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCaptureApproval(t *testing.T) {
	checkout(t)
	invoke(t, 0, nil, "capture", "--help")
	invoke(t, 2, nil, "capture", "hooks", "--client", "codex-desktop")
	invoke(t, 2, nil, "capture", "hook", "--client", "codex-cli")
	invoke(t, 2, nil, "capture", "review", "--run", "relative")
	invoke(t, 1, nil, "capture", "hooks", "--client", "codex-cli")
	invoke(t, 0, nil, "enrollment", "enable", "--capture", "--confirm")
	invoke(t, 1, nil, "capture", "review", "--run", t.TempDir())
	for _, client := range []string{"codex-cli", "claude-code"} {
		var settings struct {
			Hooks map[string][]struct {
				Hooks []struct {
					Command string
					Timeout int
				}
			}
		}
		data := invoke(t, 0, nil, "capture", "hooks", "--client", client)
		requireOK(t, json.Unmarshal([]byte(data), &settings))
		for _, name := range []string{"SessionStart", "UserPromptSubmit", "Stop", "PreToolUse", "PostToolUse"} {
			if len(settings.Hooks[name]) != 1 || len(settings.Hooks[name][0].Hooks) != 1 {
				t.Fatal("missing callback", name)
			}
			item := settings.Hooks[name][0].Hooks[0]
			if !strings.Contains(item.Command, " capture hook --client "+client+" --binding ") || item.Timeout > 2 || item.Timeout <= 0 {
				t.Fatal("unexpected hook")
			}
		}
		// A stale key must fail before the command tries to read any input.
		invoke(t, 1, nil, "capture", "hook", "--client", client, "--binding", "stale")
	}
	invoke(t, 0, nil, "enrollment", "pause")
	invoke(t, 1, nil, "capture", "hooks", "--client", "codex-cli")
}
