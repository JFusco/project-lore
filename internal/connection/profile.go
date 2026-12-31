package connection

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/JFusco/project-lore/internal/delivery"
)

func command(ctx context.Context, binary, home string, l delivery.Launch, hook, provider string, editing bool) (*exec.Cmd, error) {
	// -q suppresses curl configuration. All shell arguments are constants
	// except a loopback URL formed only from a port and a random hex token.
	relay := "/usr/bin/curl -q --silent --fail --noproxy '*' --max-time 1.85 --data-binary @- " + hook
	hooks := map[string]any{}
	events := []string{"SessionStart", "UserPromptSubmit", "PreToolUse", "Stop"}
	if editing && l.Client == "codex-cli" {
		events = append(events, "PostToolUse")
	}
	for _, name := range events {
		command := relay
		if editing && name == "PreToolUse" {
			command += " || exit 2"
		}
		hooks[name] = []any{map[string]any{"hooks": []any{map[string]any{"type": "command", "command": command, "timeout": 2}}}}
	}
	settings, err := json.Marshal(map[string]any{"hooks": hooks})
	if err != nil {
		return nil, err
	}
	env := []string{"HOME=" + home, "PATH=" + os.Getenv("PATH"), "TMPDIR=" + home, "CI=true", "TERM=dumb", "NO_PROXY=127.0.0.1", "GIT_ALLOW_PROTOCOL=", "GIT_CONFIG_NOSYSTEM=1", "GIT_CONFIG_GLOBAL=/dev/null"}
	var args []string
	if l.Client == "claude-code" {
		env = append(env, "CLAUDE_CONFIG_DIR="+filepath.Join(home, ".claude"), "ANTHROPIC_API_KEY=synthetic", "ANTHROPIC_BASE_URL="+provider, "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1", "CLAUDE_CODE_DISABLE_AUTO_MEMORY=1", "CLAUDE_CODE_DISABLE_BACKGROUND_TASKS=1", "DISABLE_AUTOUPDATER=1", "DISABLE_ERROR_REPORTING=1")
		tools, system := "", "Local connection check. No tools."
		if editing {
			tools = "Read,Write"
			system = "Operate on the isolated copy only. Use Read once on " + workFile(l.Root) + ", then Write once to that same absolute path to correct the JSON layout. The operator rechecks the result. Use no other tools."
		}
		args = []string{"-p", "--no-chrome", "--no-session-persistence", "--setting-sources", "", "--settings", string(settings), "--strict-mcp-config", "--tools", tools, "--permission-mode", "dontAsk", "--disable-slash-commands", "--system-prompt", system, "--model", "claude-sonnet-4-6", l.Prompt}
		if editing {
			args = append([]string{"--verbose", "--output-format", "stream-json", "--max-turns", "4"}, args...)
		}
	} else {
		dir := filepath.Join(home, ".codex")
		if err := os.Mkdir(dir, 0700); err != nil {
			return nil, err
		}
		// The editing profile uses bundled freeform patch metadata. The
		// provider remains local and the shell is disabled.
		profile := `model="gpt-5.4"
sandbox_mode="read-only"
[features]
`
		args = []string{"exec", "--ephemeral", "--no-read-memories", "--no-subagents", "--web-search", "disabled"}
		if editing {
			profile = `model="gpt-5.5"
approval_policy="never"
default_permissions="lore"
[permissions.lore.filesystem]
":minimal"="read"
[permissions.lore.filesystem.":workspace_roots"]
"."="read"
"work/sample.json"="write"
[permissions.lore.network]
enabled=false
[features]
shell_tool=false
`
			args = append(args, "--strict-config", "--json")
		} else {
			args = append(args, "--sandbox", "read-only")
		}
		config := `model_provider="sample"
` + profile + `apps=false
plugins=false
remote_plugin=false
[model_providers.sample]
name="sample"
base_url="` + provider + `/v1"
wire_api="responses"
[analytics]
enabled=false
`
		if err := os.WriteFile(filepath.Join(dir, "config.toml"), []byte(config), 0600); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dir, "hooks.json"), settings, 0600); err != nil {
			return nil, err
		}
		env = append(env, "CODEX_HOME="+dir)
		// Only our new profile and generated checkout exist in this launch.
		args = append(args, "--dangerously-bypass-hook-trust", l.Prompt)
	}
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir, cmd.Env = l.Root, env
	cmd.WaitDelay = 100 * time.Millisecond
	return cmd, nil
}
