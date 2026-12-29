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
	"time"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

func launchCommand(ctx context.Context, args []string, in io.Reader, out io.Writer) (err error) {
	action := args[0]
	fs := flag.NewFlagSet(action, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var l journal.Launch
	var confirm, machine bool
	var token string
	fs.StringVar(&l.Client, "client", "", "receiving client")
	if action == "hook" {
		fs.StringVar(&token, "binding", "", "private launch binding")
	} else {
		fs.Int64Var(&l.Task, "task", 0, "selected task")
		fs.Int64Var(&l.Generation, "generation", 0, "selected generation")
		fs.BoolVar(&confirm, "confirm", false, "operator decision")
		if action != "prepare" {
			fs.BoolVar(&machine, "json", false, "emit result")
		}
	}
	if err = fs.Parse(args[1:]); err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, handoffUsage)
		return err
	}
	if err != nil || fs.NArg() != 0 || l.Client != "codex-cli" && l.Client != "claude-code" ||
		action == "hook" && len(token) != 64 || action != "hook" && (!confirm || l.Task <= 0 || l.Generation <= 0) {
		return errUsage
	}
	if action == "hook" {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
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
	switch action {
	case "prepare":
		exe, err := os.Executable()
		if err != nil || !filepath.IsAbs(exe) || strings.ContainsAny(exe, "\r\n") {
			return journal.ErrDenied
		}
		key, err := c.PrepareHandoff(ctx, l)
		if err != nil {
			return err
		}
		command := "'" + strings.ReplaceAll(exe, "'", "'\\''") + "' handoff hook --client " + l.Client + " --binding " + key + " 2>/dev/null || :"
		hooks := map[string]any{}
		for _, name := range []string{"SessionStart", "UserPromptSubmit"} {
			hooks[name] = []any{map[string]any{"hooks": []any{map[string]any{"type": "command", "command": command, "timeout": 4}}}}
		}
		return json.NewEncoder(out).Encode(map[string]any{"hooks": hooks})
	case "hook":
		return deliverHook(ctx, c, root, l.Client, token, in, out)
	default:
		s, err := c.DecideHandoff(ctx, l, action == "continue")
		if err != nil {
			return err
		}
		if machine {
			return json.NewEncoder(out).Encode(map[string]any{"version": 1, "decision": action, "session": s.ID(), "task": l.Task, "generation": l.Generation})
		}
		_, err = fmt.Fprintf(out, "Task %d · %s · receiving session %d. No action executed.\n", l.Task, action, s.ID())
		return err
	}
}

func deliverHook(ctx context.Context, c journal.Checkout, root, client, token string, in io.Reader, out io.Writer) error {
	const limit = 1 << 20
	raw, err := io.ReadAll(io.LimitReader(in, limit+1))
	if err != nil || len(raw) > limit {
		return journal.ErrDenied
	}
	fields := stream.Object(raw)
	name, source := fields.Text("hook_event_name"), fields.Text("source")
	if fields.Bounded("cwd", 4096) != root || fields["agent_id"] != nil || fields["agent_type"] != nil {
		return journal.ErrDenied
	}
	switch name {
	case "SessionStart":
		if source != "startup" && source != "resume" && source != "compact" {
			return journal.ErrDenied
		}
	case "UserPromptSubmit":
		if fields["source"] != nil {
			return journal.ErrDenied
		}
	default:
		return journal.ErrDenied
	}
	message, err := c.Deliver(ctx, client, token, fields.Bounded("session_id", 256), name == "SessionStart" && source == "startup")
	if err != nil || message == "" {
		return err
	}
	return json.NewEncoder(out).Encode(map[string]any{"hookSpecificOutput": map[string]string{"hookEventName": name, "additionalContext": message}})
}
