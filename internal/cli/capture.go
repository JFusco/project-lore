package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/JFusco/project-lore/internal/capture"
	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
)

const captureUsage = `Usage: lore capture review --run DIR
       lore capture hooks --client codex-cli|claude-code
       lore capture hook --client CLIENT --binding KEY
Review observes one fresh private helper run. Start before dispatch.
Hooks prints private JSON for one trusted profile. It installs nothing.
Hook reads one callback. No history scan, tool execution or lesson delivery.`

func captureCommand(ctx context.Context, args []string, in io.Reader, out io.Writer) (err error) {
	if len(args) == 0 || len(args) == 1 && help(args[0]) {
		_, err = fmt.Fprintln(out, captureUsage)
		return err
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var dir, client, binding string
	switch args[0] {
	case "review":
		fs.StringVar(&dir, "run", "", "fresh review directory")
	case "hooks", "hook":
		fs.StringVar(&client, "client", "", "installed producer")
		if args[0] == "hook" {
			fs.StringVar(&binding, "binding", "", "enrollment binding")
		}
	default:
		return errUsage
	}
	if err = fs.Parse(args[1:]); err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, captureUsage)
		return err
	}
	if err != nil || fs.NArg() != 0 || args[0] == "review" && !filepath.IsAbs(dir) ||
		args[0] != "review" && client != "codex-cli" && client != "claude-code" ||
		args[0] == "hook" && binding == "" {
		return errUsage
	}
	r, root, err := openRegistry(ctx, false)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	c, err := r.Resolve(ctx, root)
	if err != nil {
		return err
	}
	src := event.Live(client)
	switch args[0] {
	case "review":
		return capture.Review(ctx, c, root, dir, func() error { _, err := fmt.Fprintln(out, "Ready for this review."); return err })
	case "hooks":
		return hookSettings(ctx, c, root, src, out)
	default:
		return capture.Hook(ctx, c, root, src, binding, in)
	}
}

func hookSettings(ctx context.Context, c journal.Checkout, root string, src event.Source, out io.Writer) error {
	key, err := c.CallbackBinding(ctx, root, src)
	if err != nil {
		return err
	}
	return writeHookSettings(out, "capture hook --client "+src.Client, key, src.Client == "claude-code")
}

func writeHookSettings(out io.Writer, action, key string, claude bool) error {
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	if !filepath.IsAbs(executable) || strings.ContainsAny(executable, "\r\n") {
		return journal.ErrDenied
	}
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
	command := quote(executable) + " " + action + " --binding " + key + " >/dev/null 2>&1 || :"
	names := []string{"SessionStart", "UserPromptSubmit", "PreToolUse", "PostToolUse", "Stop", "Interrupt"}
	if claude {
		names = append(names, "PostToolUseFailure", "PermissionDenied", "StopFailure")
	}
	hooks := map[string]any{}
	for _, name := range names {
		script := command
		// Codex expects JSON from Stop even when there is no last message.
		// The neutral object neither continues the turn nor attests storage.
		if name == "Stop" && !claude {
			script += "; printf '%s\\n' '{}'"
		}
		hooks[name] = []any{map[string]any{"hooks": []any{map[string]any{"type": "command", "command": script, "timeout": 2}}}}
	}
	return json.NewEncoder(out).Encode(map[string]any{"hooks": hooks})
}
