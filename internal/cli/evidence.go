package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/stream"
)

const evidenceUsage = `Usage: lore check start --session N --call N --stdin [--json]
       lore check finish --id CASE --stdin [--json]
       lore draft decision|correction --session N --stdin [--json]
       lore draft list [--all] [--json]
       lore draft show --id GROUP [--json]
       lore draft dispute --id GROUP --stdin [--json]
Supply one v1 JSON object on stdin. Both check steps use the same input:
  {"v":1,"path":"state.txt","expected":"ready","goal":"Verify the ready marker"}
An optional prerequisite names another committed file that must remain unchanged.
Decisions and corrections require summary and reason. Disputes require reason.
List --all to include unfinished or reviewed groups.
Use lore lesson --help for review decisions and recall.`

var errEvidenceInput = errors.New("Invalid check or draft input. See lore check --help.")

type evidenceArgs struct {
	all             bool
	verb            string
	id, call        int64
	machine         bool
	condition       journal.Condition
	summary, reason string
}

func identifier(text string) (int64, error) {
	n, err := strconv.ParseInt(text, 10, 54)
	if err != nil || n <= 0 || strconv.FormatInt(n, 10) != text {
		return 0, errUsage
	}
	return n, nil
}

// Keep arbitrary paths, expected bytes and operator text out of argv.
func readPayload(in io.Reader, keys ...string) (stream.Fields, error) {
	const max = 64 << 10
	if in == nil {
		return nil, errEvidenceInput
	}
	raw, err := io.ReadAll(io.LimitReader(in, max+1))
	if err != nil {
		return nil, errFixtureRead
	}
	f := stream.Object(raw)
	if len(raw) > max || string(f["v"]) != "1" {
		return nil, errEvidenceInput
	}
	delete(f, "v")
	if f["prerequisite"] != nil && keys[0] == "path" {
		keys = append(keys, "prerequisite")
	}
	if len(f) != len(keys) {
		return nil, errEvidenceInput
	}
	for _, key := range keys {
		v := f[key]
		if len(v) == 0 || v[0] != '"' {
			return nil, errEvidenceInput
		}
		s := f.Bounded(key, max)
		if s == "" && (key != "expected" || string(v) != `""`) {
			return nil, errEvidenceInput
		}
	}
	return f, nil
}

func evidenceCommand(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	if len(args) == 1 || len(args) == 2 && help(args[1]) {
		_, err := fmt.Fprintln(out, evidenceUsage)
		return err
	}
	req := evidenceArgs{verb: args[0] + " " + args[1]}
	flags := flag.NewFlagSet(req.verb, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.BoolVar(&req.machine, "json", false, "JSON report")
	var id, call string
	var input bool
	var keys []string
	switch req.verb {
	case "check start", "check finish":
		keys = []string{"path", "expected", "goal"}
		if req.verb == "check start" {
			flags.StringVar(&id, "session", "", "session alias")
			flags.StringVar(&call, "call", "", "file write alias")
		} else {
			flags.StringVar(&id, "id", "", "case alias")
		}
	case "draft decision", "draft correction":
		keys = []string{"summary", "reason"}
		flags.StringVar(&id, "session", "", "session alias")
	case "draft dispute", "draft show":
		flags.StringVar(&id, "id", "", "proposal alias")
		if req.verb == "draft dispute" {
			keys = []string{"reason"}
		}
	case "draft list":
		flags.BoolVar(&req.all, "all", false, "include collecting groups")
	default:
		return errUsage
	}
	if keys != nil {
		flags.BoolVar(&input, "stdin", false, "read a single object")
	}
	if err := flags.Parse(args[2:]); err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, evidenceUsage)
		return err
	} else if err != nil || flags.NArg() != 0 || input != (keys != nil) {
		return errUsage
	}
	var err error
	if req.verb != "draft list" {
		if req.id, err = identifier(id); err != nil {
			return err
		}
	}
	if req.verb == "check start" {
		if req.call, err = identifier(call); err != nil {
			return err
		}
	}
	if input {
		payload, err := readPayload(in, keys...)
		if err != nil {
			return err
		}
		text := func(k string) string { return payload.Bounded(k, 64<<10) }
		switch req.verb {
		case "check start", "check finish":
			req.condition = journal.Condition{Path: text("path"), Expected: text("expected"), Goal: text("goal"), Prerequisite: text("prerequisite")}
			if !req.condition.Valid() {
				return errEvidenceInput
			}
		case "draft decision", "draft correction", "draft dispute":
			req.summary, req.reason = text("summary"), text("reason")
			if !journal.ValidProposalText(req.reason) ||
				(req.verb != "draft dispute" && !journal.ValidProposalText(req.summary)) {
				return errEvidenceInput
			}
		}
	}
	return req.execute(ctx, out)
}

func (req evidenceArgs) execute(ctx context.Context, out io.Writer) (err error) {
	r, root, err := openRegistry(ctx, false)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	c, err := r.Resolve(ctx, root)
	if err != nil {
		return err
	}
	switch req.verb {
	case "check start", "check finish":
		var result journal.Receipt
		if req.verb == "check start" {
			result, err = c.StartCheck(ctx, req.id, req.call, req.condition)
		} else {
			result, err = c.FinishCheck(ctx, req.id, req.condition)
		}
		if err != nil {
			return err
		}
		return printCheck(out, result, req.machine)
	case "draft list", "draft show":
		ds, err := c.Drafts(ctx, req.id, req.all)
		if err != nil {
			return err
		}
		return printDrafts(out, ds, req.machine)
	}
	var d journal.Draft
	if req.verb == "draft dispute" {
		d, err = c.Dispute(ctx, req.id, req.reason)
	} else {
		d, err = c.Submit(ctx, req.id, strings.TrimPrefix(req.verb, "draft "), req.summary, req.reason)
	}
	if err != nil {
		return err
	}
	return printDrafts(out, []journal.Draft{d}, req.machine)
}
