package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/JFusco/project-lore/internal/journal"
)

const handoffUsage = `Usage: lore handoff list [--json]
       lore handoff save --session ID --expected N --goal GOAL --focus AREA
            [--failures N] [--reconciled] --confirm [--json]
       lore handoff preview --task ID [--json]
       lore handoff prepare --task ID --generation N --client CLIENT --confirm
       lore handoff continue|decline --task ID --generation N --client CLIENT --confirm [--json]
       lore handoff hook --client CLIENT --binding KEY
Prepare emits private settings for one trusted codex-cli or claude-code root.
Use only in an isolated operator launch. Never share or install globally.
Goals: repair, implement, review, test, document.
Areas: api, build, configuration, data, docs, migration, storage, tests, ui, validation.
Start at generation 0. Only attest reconciliation after checking the work
and confirming no writer can still act. Saves expire after one hour.
A preview cannot authorize an action.`

func handoffCommand(ctx context.Context, args []string, in io.Reader, out io.Writer) (err error) {
	helpText := func() error { _, err := fmt.Fprintln(out, handoffUsage); return err }
	if len(args) == 0 || len(args) == 1 && help(args[0]) {
		return helpText()
	}
	action := args[0]
	flags := flag.NewFlagSet(action, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	machine := flags.Bool("json", false, "emit result")
	var session, task, expected int64
	var p journal.Progress
	var confirm, reconciled bool
	switch action {
	case "prepare", "hook", "continue", "decline":
		return launchCommand(ctx, args, in, out)
	case "list":
	case "save":
		flags.Int64Var(&session, "session", 0, "local source session")
		flags.Int64Var(&expected, "expected", -1, "current generation")
		flags.StringVar(&p.Goal, "goal", "", "goal")
		flags.StringVar(&p.Focus, "focus", "", "area")
		flags.IntVar(&p.Failures, "failures", 0, "operator-reported failing checks")
		flags.BoolVar(&reconciled, "reconciled", false, "operator verified quiescence")
		flags.BoolVar(&confirm, "confirm", false, "approve checkpoint")
	case "preview":
		flags.Int64Var(&task, "task", 0, "local task")
	default:
		return errUsage
	}
	if err = flags.Parse(args[1:]); err == flag.ErrHelp {
		return helpText()
	}
	if err != nil || flags.NArg() != 0 || action == "save" && (session <= 0 || expected < 0 || !confirm || !p.Valid()) || action == "preview" && task <= 0 {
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
	if action == "list" {
		items, err := c.HandoffSources(ctx)
		if err != nil {
			return err
		}
		if *machine {
			return json.NewEncoder(out).Encode(struct {
				Version int                     `json:"version"`
				Sources []journal.HandoffSource `json:"sources"`
			}{1, items})
		}
		if len(items) == 0 {
			_, err = fmt.Fprintln(out, "No eligible sources.")
			return err
		}
		for _, s := range items {
			if _, err = fmt.Fprintf(out, "Task %d · session %d · %s · generation %d · reconcile %t\n", s.Task, s.Session, s.Client, s.Generation, s.Reconcile); err != nil {
				return err
			}
		}
		return nil
	}
	var h journal.Handoff
	if action == "save" {
		h, err = c.SaveHandoff(ctx, session, expected, p, reconciled)
	} else {
		h, err = c.Handoff(ctx, task)
	}
	if err != nil {
		return err
	}
	if *machine {
		return json.NewEncoder(out).Encode(h)
	}
	_, err = fmt.Fprintln(out, h.Summary())
	return err
}
