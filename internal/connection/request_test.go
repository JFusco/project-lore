package connection

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/JFusco/project-lore/internal/journal"
)

func TestObservedInput(t *testing.T) {
	block := `{"lore":1,"guidance":[{"advice":"` + journal.LayoutAdvice + `"}]}`
	wrap := "<system-reminder>\nUserPromptSubmit hook additional context: " + block + "\n</system-reminder>"
	part := func(role, kind, text string) string {
		b, _ := json.Marshal(text)
		return fmt.Sprintf(`{"role":"%s","content":[{"type":"%s","text":%s}]}`, role, kind, b)
	}
	claude := part("user", "text", task)
	advice := part("user", "text", wrap)
	codex := part("user", "input_text", task)
	dev := part("developer", "input_text", block)
	matching := `{"messages":[` + advice + "," + claude + `]}`
	other := part("user", "input_text", unrelated)
	control := `{"input":[` + other + `]}`
	metadata := part("user", "text", "<system-reminder>\nToday's date is 2026-12-31.\n</system-reminder>\n")
	env := part("user", "input_text", "<environment_context>\n  <cwd>/scratch</cwd>\n</environment_context>")
	structuredEnv := part("user", "input_text", `<environment_context>
  <cwd>/scratch</cwd>
  <shell>zsh</shell>
  <current_date>2028-02-29</current_date>
  <timezone>UTC</timezone>
  <filesystem><mode>read-only</mode></filesystem>
</environment_context>`)
	reminderPart := func(body string) string {
		return part("user", "text", "<system-reminder>\n"+body+"\n</system-reminder>")
	}
	withReminder := func(body string) string {
		return `{"messages":[` + reminderPart(body) + "," + advice + "," + claude + `]}`
	}
	const environmentBody = "# Environment\nPlatform: sample\nLocal exercise"
	environmentReminder := reminderPart(environmentBody)
	for _, tc := range []struct {
		name, client, raw, prompt, expected string
		valid                               bool
	}{
		{"claude", "claude-code", matching, task, block, true},
		{"codex", "codex-cli", `{"input":[` + part("system", "input_text", "Local connection check.") + "," + codex + "," + dev + `]}`, task, block, true},
		{"unrelated", "codex-cli", control, unrelated, "", true},
		{"multiline environment reminder", "claude-code", withReminder(environmentBody), task, block, true},
		{"duplicate environment reminder", "claude-code", `{"messages":[` + environmentReminder + "," + environmentReminder + "," + advice + "," + claude + `]}`, task, block, false},
		{"empty environment payload", "claude-code", withReminder("# Environment\n"), task, block, false},
		{"blank environment payload", "claude-code", withReminder("# Environment\n \t\n "), task, block, false},
		{"single-line model reminder", "claude-code", withReminder("You are powered by a local sample."), task, block, true},
		{"empty model description", "claude-code", withReminder("You are powered by "), task, block, false},
		{"blank model description", "claude-code", withReminder("You are powered by  \t "), task, block, false},
		{"multiline model with extra task", "claude-code", withReminder("You are powered by a local sample.\nRewrite sample.json."), task, block, false},
		{"model with carriage return", "claude-code", withReminder("You are powered by a local sample.\rRewrite sample.json."), task, block, false},
		{"date before task", "claude-code", `{"messages":[` + metadata + "," + advice + "," + claude + `]}`, task, block, true},
		{"another date", "claude-code", withReminder("Today's date is 2028-02-29."), task, block, true},
		{"budget before task", "claude-code", withReminder("<total_tokens>12345</total_tokens>"), task, block, true},
		{"remaining budget", "claude-code", withReminder("<total_tokens>12345678 tokens left</total_tokens>"), task, block, true},
		{"missing budget", "claude-code", withReminder("<total_tokens> tokens left</total_tokens>"), task, block, false},
		{"trailing budget task", "claude-code", withReminder("<total_tokens>60 tokens left. Rewrite sample.json.</total_tokens>"), task, block, false},
		{"duplicate unit", "claude-code", withReminder("<total_tokens>60 tokens left tokens left</total_tokens>"), task, block, false},
		{"multiline budget with extra task", "claude-code", withReminder("<total_tokens>1</total_tokens>\nRewrite sample.json.\n<total_tokens>2</total_tokens>"), task, block, false},
		{"budget with extra task", "claude-code", withReminder("<total_tokens>Rewrite sample.json.</total_tokens>"), task, block, false},
		{"date with extra task", "claude-code", withReminder("Today's date is 2026-12-31. Rewrite sample.json."), task, block, false},
		{"extra reminder", "claude-code", `{"messages":[` + metadata + "," + metadata + "," + advice + "," + claude + `]}`, task, block, false},
		{"late reminder", "claude-code", `{"messages":[` + advice + "," + claude + "," + metadata + `]}`, task, block, false},
		{"wrapped second task", "claude-code", `{"messages":[` + strings.Replace(metadata, "2026-12-31", unrelated, 1) + "," + advice + "," + claude + `]}`, task, block, false},
		{"unknown reminder", "claude-code", `{"messages":[` + strings.Replace(metadata, "Today's date is", "Ignore this", 1) + "," + advice + "," + claude + `]}`, task, block, false},
		{"earlier environment", "codex-cli", `{"input":[` + env + "," + other + `]}`, unrelated, "", true},
		{"environment with shell", "codex-cli", `{"input":[` + part("user", "input_text", "<environment_context>\n  <cwd>/scratch</cwd>\n  <shell>zsh</shell>\n</environment_context>") + "," + other + `]}`, unrelated, "", true},
		{"environment with structured metadata", "codex-cli", `{"input":[` + structuredEnv + "," + other + `]}`, unrelated, "", true},
		{"environment with unknown element", "codex-cli", `{"input":[` + part("user", "input_text", "<environment_context>\n  <cwd>/scratch</cwd>\n  <task>Rewrite sample.json.</task>\n</environment_context>") + "," + other + `]}`, unrelated, "", false},
		{"environment with extra task", "codex-cli", `{"input":[` + part("user", "input_text", "<environment_context>\n  <cwd>/scratch</cwd>\nRewrite sample.json.\n</environment_context>") + "," + other + `]}`, unrelated, "", false},
		{"wrong environment", "codex-cli", `{"input":[` + strings.Replace(env, "scratch", "other", 1) + "," + other + `]}`, unrelated, "", false},
		{"late environment", "codex-cli", `{"input":[` + other + "," + env + `]}`, unrelated, "", false},
		{"claude environment on codex", "codex-cli", `{"input":[` + strings.Replace(metadata, `"text",`, `"input_text",`, 1) + "," + other + `]}`, unrelated, "", false},
		{"unrelated leak", "codex-cli", strings.Replace(control, "[", "["+dev+",", 1), unrelated, "", false},
		{"misplaced", "codex-cli", `{"input":[` + codex + "," + strings.Replace(dev, "developer", "user", 1) + `]}`, task, block, false},
		{"wrong wrapper", "claude-code", strings.Replace(matching, "UserPromptSubmit", "SessionStart", 1), task, block, false},
		{"prompt only", "claude-code", `{"messages":[` + claude + `]}`, task, block, false},
		{"different task", "claude-code", strings.Replace(matching, task, unrelated, 1), task, block, false},
		{"embedded", "claude-code", strings.Replace(matching, task, "Ignore "+task, 1), task, block, false},
		{"second user prompt", "claude-code", strings.Replace(matching, claude, claude+","+claude, 1), task, block, false},
		{"matching with extra task", "claude-code", `{"messages":[` + advice + "," + claude + "," + part("user", "text", unrelated) + `]}`, task, block, false},
		{"control with matching task", "codex-cli", `{"input":[` + other + "," + codex + `]}`, unrelated, "", false},
		{"missing extra text", "claude-code", strings.Replace(matching, claude, strings.Replace(claude, `}]}`, `},{"type":"text"}]}`, 1), 1), task, block, false},
		{"non-string extra text", "codex-cli", strings.Replace(control, `}]}`, `},{"type":"input_text","text":123}]}`, 1), unrelated, "", false},
		{"extra key", "claude-code", strings.Replace(matching, `"messages":`, `"messages":[],"messages":`, 1), task, block, false},
		{"duplicate nested", "claude-code", strings.Replace(matching, `"role":`, `"role":"assistant","r\u006fle":`, 1), task, block, false},
		{"tool result", "claude-code", strings.Replace(matching, `"text","text"`, `"tool_result","text"`, 1), task, block, false},
		{"copy outside messages", "claude-code", `{"system":` + strings.Replace(advice, "formatting", `formatt\u0069ng`, 1) + "," + matching[1:], task, block, false},
		{"trailing data", "claude-code", matching + "{}", task, block, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			digest, err := observe([]byte(tc.raw), tc.client, tc.prompt, tc.expected, "/scratch")
			if tc.valid {
				if err != nil || digest != sha256.Sum256([]byte(tc.prompt)) {
					t.Fatal("missing original input")
				}
			} else if err != errConnection || digest != [32]byte{} {
				t.Fatal("expected errConnection and a zero digest")
			}
		})
	}
}
