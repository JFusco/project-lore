// Package cli owns argument parsing, presentation and process status.
package cli

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/project"
)

const usage = `Usage: lore doctor|demo|replay [--json]
       lore project approve|status [--json]
       lore project forget --confirm [--json]
Replay reads synthetic v1 observations from stdin. No live capture.`

var errUsage = errors.New(usage)

// Run never echoes external errors. Paths and rejected values can occur
// in errors from flag parsing, Git, SQLite and readers.
func Run(ctx context.Context, args []string, in io.Reader, out, diagnostics io.Writer) int {
	err := run(ctx, args, in, out)
	var rejected *inputError
	switch {
	case err == nil:
		return 0
	case errors.Is(err, errUsage):
		fmt.Fprintln(diagnostics, usage)
		return 2
	case errors.Is(err, errInput):
		if errors.As(err, &rejected) {
			fmt.Fprintln(diagnostics, rejected)
		} else {
			fmt.Fprintln(diagnostics, errInput)
		}
		return 2
	case ctx.Err() != nil || errors.Is(err, context.Canceled):
		fmt.Fprintln(diagnostics, "Interrupted.")
	case errors.Is(err, project.ErrCheckout):
		fmt.Fprintln(diagnostics, "Run this command at a Git checkout root with a commit.")
	case errors.Is(err, journal.ErrDenied):
		fmt.Fprintln(diagnostics, "No approval for this checkout and revision.")
	case errors.Is(err, errFixtureRead):
		fmt.Fprintln(diagnostics, errFixtureRead)
	default:
		fmt.Fprintln(diagnostics, "Local journal operation failed.")
	}
	return 1
}

func help(s string) bool { return s == "--help" || s == "-h" || s == "help" }

func run(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	if len(args) == 1 && help(args[0]) {
		_, err := fmt.Fprintln(out, usage)
		return err
	}
	cmd, rest := args[0], args[1:]
	if cmd == "project" {
		if len(rest) == 0 || len(rest) == 1 && help(rest[0]) {
			_, err := fmt.Fprintln(out, projectUsage)
			return err
		}
		cmd, rest = "project "+rest[0], rest[1:]
	}
	flags := flag.NewFlagSet(cmd, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	machine := flags.Bool("json", false, "emit JSON")
	var confirm bool
	switch cmd {
	case "project forget":
		flags.BoolVar(&confirm, "confirm", false, "remove checkout data")
	case "project approve", "project status", "doctor", "replay", "demo":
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
	case "project forget", "project status", "project approve":
		if cmd == "project forget" && !confirm {
			return errUsage
		}
		return projectCommand(ctx, cmd, out, *machine)
	case "demo":
		in = bytes.NewReader(demo)
	}
	r, err := exercise(ctx, cmd, in)
	if err != nil {
		return err
	}
	return display(out, r, *machine)
}
