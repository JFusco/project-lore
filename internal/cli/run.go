// Package cli owns argument parsing, presentation and process status.
package cli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/project"
	"github.com/JFusco/project-lore/internal/stream"
)

const usage = `Usage: lore doctor|replay [--json]
       lore demo [--checks|--effectiveness [--stdin]] [--json]
       lore pilot freeze|tickets|score|compare --stdin --json
       lore seed --help
       lore connect --help
       lore learn --help
       lore capture --help
       lore desktop --help
       lore handoff --help
       lore enrollment --help
       lore project approve|status [--json]
       lore project forget --confirm [--json]
       lore watch --stdin [--client codex-cli|claude-code] [--details] [--json]
       lore session ID [--client codex-cli|claude-code] [--json]
       lore check start|finish --help
       lore draft list|show|correction|decision|dispute --help
       lore draft approve|reject|replace --help
       lore lesson search|show|status|suspend|forget|expose|link --help
       lore mcp serve
       lore ui [--demo]
       lore health [--watch] [--json]
UI prints a private local URL. Use --demo for synthetic examples.
Health reads public provider feeds. No project approval or API key is needed.
Watch reads Codex exec JSON (default) or Claude Code stream-json in an approved checkout.
Replay reads synthetic v1 observations. Neither command starts a client.`

var errUsage = errors.New(usage)

// Run never echoes external errors. Paths and rejected values can occur
// in errors from flag parsing, Git, SQLite and readers.
func Run(ctx context.Context, args []string, in io.Reader, out, diagnostics io.Writer) int {
	err := run(ctx, args, in, out, diagnostics)
	var rejected *inputError
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		fmt.Fprintln(diagnostics, usage)
		return 2
	case errors.Is(err, errLearn):
		fmt.Fprintln(diagnostics, errLearn)
	case errors.Is(err, errConnect):
		fmt.Fprintln(diagnostics, errConnect)
	case errors.Is(err, errPilot):
		fmt.Fprintln(diagnostics, errPilot)
		return 2
	case errors.Is(err, errComparison):
		fmt.Fprintln(diagnostics, errComparison)
		return 2
	case errors.Is(err, errLessonInput):
		fmt.Fprintln(diagnostics, errLessonInput)
		return 2
	case errors.Is(err, journal.ErrReview):
		fmt.Fprintln(diagnostics, "Stale review or ineligible evidence. Inspect the latest draft and lesson status.")
	case errors.Is(err, errEvidenceInput), errors.Is(err, journal.ErrProposal):
		fmt.Fprintln(diagnostics, errEvidenceInput)
		return 2
	case errors.Is(err, journal.ErrCheck):
		fmt.Fprintln(diagnostics, "No matching completed write and failed baseline for this check.")
	case errors.Is(err, journal.ErrSeed):
		fmt.Fprintln(diagnostics, "Invalid or changed import selection. Check the export and preview it again.")
		return 2
	case errors.Is(err, journal.ErrLimit):
		fmt.Fprintln(diagnostics, "Local storage limit reached.")
	case errors.Is(err, project.ErrArtifact):
		fmt.Fprintln(diagnostics, "Cannot verify the committed file or direct revision link.")
	case errors.Is(err, errInput):
		if errors.As(err, &rejected) {
			fmt.Fprintln(diagnostics, rejected)
		} else {
			fmt.Fprintln(diagnostics, errInput)
		}
		return 2
	case ctx.Err() != nil || errors.Is(err, context.Canceled):
		fmt.Fprintln(diagnostics, "Interrupted.")
	case errors.Is(err, errHealthOutput):
		fmt.Fprintln(diagnostics, errHealthOutput)
	case errors.Is(err, errPilotOutput):
		fmt.Fprintln(diagnostics, errPilotOutput)
	case errors.Is(err, stream.ErrStream):
		fmt.Fprintln(diagnostics, "Invalid or oversized client stream.")
		return 2
	case errors.Is(err, journal.ErrStale):
		fmt.Fprintln(diagnostics, "Handoff changed or unavailable. Check the current task and generation.")
	case errors.Is(err, journal.ErrConflict):
		fmt.Fprintln(diagnostics, "Conflicting observation. Inspect the saved session.")
	case errors.Is(err, project.ErrMarkerConflict):
		fmt.Fprintln(diagnostics, "Enrollment marker conflict. Inspect ownership before enabling again.")
	case errors.Is(err, project.ErrCheckout):
		fmt.Fprintln(diagnostics, "Run this command at a Git checkout root with a commit.")
	case errors.Is(err, journal.ErrDenied):
		fmt.Fprintln(diagnostics, "Checkout, revision or session unavailable. Check project approval.")
	case errors.Is(err, errFixtureRead):
		fmt.Fprintln(diagnostics, errFixtureRead)
	default:
		fmt.Fprintln(diagnostics, "Local journal operation failed.")
	}
	return 1
}

func help(s string) bool { return s == "--help" || s == "-h" || s == "help" }

func run(ctx context.Context, args []string, in io.Reader, out, diagnostics io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	if len(args) == 1 && help(args[0]) {
		_, err := fmt.Fprintln(out, usage)
		return err
	}
	cmd, rest := args[0], args[1:]
	if cmd == "lesson" || cmd == "draft" && len(rest) > 0 && (rest[0] == "approve" || rest[0] == "reject" || rest[0] == "replace") {
		return lessonCommand(ctx, args, in, out)
	}
	if cmd == "check" || cmd == "draft" {
		return evidenceCommand(ctx, args, in, out)
	}
	if cmd == "mcp" {
		return mcpCommand(ctx, rest, in, out)
	}
	if cmd == "handoff" {
		return handoffCommand(ctx, rest, in, out)
	}
	if cmd == "desktop" {
		return desktopCommand(ctx, rest, in, out)
	}
	if cmd == "learn" {
		return learnCommand(ctx, rest, in, out, diagnostics)
	}
	if cmd == "connect" {
		return connectCommand(ctx, rest, out)
	}
	if cmd == "pilot" {
		return pilotCommand(ctx, rest, in, out)
	}
	if cmd == "seed" {
		return seedCommand(ctx, rest, out)
	}
	if cmd == "capture" {
		return captureCommand(ctx, rest, in, out)
	}
	if cmd == "enrollment" {
		return enrollmentCommand(ctx, rest, out)
	}
	if cmd == "project" {
		if len(rest) == 0 || len(rest) == 1 && help(rest[0]) {
			_, err := fmt.Fprintln(out, projectUsage)
			return err
		}
		cmd, rest = "project "+rest[0], rest[1:]
	}
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	if cmd == "ui" {
		examples := flags.Bool("demo", false, "show synthetic sessions")
		if err := flags.Parse(rest); err == flag.ErrHelp {
			_, err = fmt.Fprintln(out, usage)
			return err
		} else if err != nil || flags.NArg() != 0 {
			return errUsage
		}
		return uiCommand(ctx, out, *examples)
	}
	machine := flags.Bool("json", false, "emit JSON")
	var confirm, stdin, details, continuous, checks, effectiveness bool
	var id int64
	var client string
	if cmd == "watch" || cmd == "session" {
		flags.StringVar(&client, "client", event.CodexCLI().Client, "select the client")
	}
	switch cmd {
	case "watch":
		flags.BoolVar(&details, "details", false, "retain filtered display text for this input")
		flags.BoolVar(&stdin, "stdin", false, "read a client stream")
	case "session":
		if len(rest) == 0 {
			return errUsage
		}
		if !help(rest[0]) {
			var err error
			id, err = strconv.ParseInt(rest[0], 10, 54)
			if err != nil || id <= 0 || strconv.FormatInt(id, 10) != rest[0] {
				return errUsage
			}
			rest = rest[1:]
		}
	case "project forget":
		flags.BoolVar(&confirm, "confirm", false, "remove checkout data")
	case "health":
		flags.BoolVar(&continuous, "watch", false, "repeat public status checks once a minute")
	case "demo":
		flags.BoolVar(&stdin, "stdin", false, "read a synthetic task batch")
		flags.BoolVar(&effectiveness, "effectiveness", false, "compare synthetic held-out tasks")
		flags.BoolVar(&checks, "checks", false, "compare synthetic artifact checks")
	case "project approve", "project status", "doctor", "replay":
	default:
		return errUsage
	}
	if err := flags.Parse(rest); err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, usage)
		return err
	} else if err != nil || flags.NArg() != 0 {
		return errUsage
	}
	switch cmd {
	case "health":
		return healthCommand(ctx, out, *machine, continuous)
	case "watch", "session":
		if cmd == "watch" && !stdin || cmd == "session" && id == 0 {
			return errUsage
		}
		src := event.CodexCLI()
		switch client {
		case src.Client:
		case event.ClaudeCode().Client:
			src = event.ClaudeCode()
		default:
			return errUsage
		}
		return sessionCommand(ctx, src, id, in, out, *machine, details)
	case "project forget", "project status", "project approve":
		if cmd == "project forget" && !confirm {
			return errUsage
		}
		return projectCommand(ctx, cmd, out, *machine)
	case "demo":
		if checks && effectiveness || stdin && !effectiveness {
			return errUsage
		}
		if effectiveness {
			return displayComparison(in, out, *machine, stdin)
		}
		if checks {
			return displayChecks(out, *machine)
		}
		in = bytes.NewReader(demo)
	}
	r, err := exercise(ctx, cmd, in)
	if err != nil {
		return err
	}
	return display(out, r, *machine)
}
