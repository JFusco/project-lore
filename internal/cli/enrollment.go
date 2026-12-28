package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/project"
)

const enrollmentUsage = `Usage: lore enrollment preview|enable [--capture] [--handoff] [--injection] [--text] [--conversations] [--json]
       lore enrollment status|pause|remove [--json]
Enable and remove require --confirm from the trusted operator.
Enable writes a private grant and checks or installs an inert Git admin marker.
Preview lists intended permissions. It writes nothing and grants no access.
Use a disposable checkout with the registry and Git metadata protected from the worker.
Permissions expire after 24 hours. No client is installed or started.`

func enrollmentCommand(ctx context.Context, args []string, out io.Writer) (err error) {
	if len(args) == 0 || len(args) == 1 && help(args[0]) {
		_, err = fmt.Fprintln(out, enrollmentUsage)
		return err
	}
	action := args[0]
	flags := flag.NewFlagSet(action, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	machine := flags.Bool("json", false, "emit status")
	var confirm bool
	var options journal.Options
	switch action {
	case "enable", "preview":
		flags.BoolVar(&options.Capture, "capture", false, "session input")
		flags.BoolVar(&options.Handoff, "handoff", false, "handoff offers")
		flags.BoolVar(&options.Injection, "injection", false, "approved prompt context")
		flags.BoolVar(&options.Conversations, "conversations", false, "filtered model exchanges for authorized capture")
		flags.BoolVar(&options.Text, "text", false, "optional display text")
	case "status", "pause", "remove":
	default:
		return errUsage
	}
	if action == "enable" || action == "remove" {
		flags.BoolVar(&confirm, "confirm", false, "operator decision")
	}
	if err = flags.Parse(args[1:]); err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, enrollmentUsage)
		return err
	}
	if err != nil || flags.NArg() != 0 || (action == "enable" || action == "remove") && !confirm {
		return errUsage
	}
	result := journal.Enrollment{State: "preview", Options: options}
	if action == "preview" || action == "status" {
		root, err := os.Getwd()
		if err != nil {
			return err
		}
		if _, err = project.Inspect(ctx, root); err != nil {
			return err
		}
		if action == "preview" {
			if _, err = project.InspectAnchor(ctx, root); err != nil {
				return err
			}
		}
	}
	if action != "preview" {
		r, root, err := openRegistry(ctx, action == "enable")
		if action == "status" && errors.Is(err, journal.ErrDenied) {
			result.State = "absent"
		} else if err != nil {
			return err
		} else {
			switch action {
			case "enable":
				_, err = r.Enroll(ctx, root, options)
			case "pause", "remove":
				err = r.Disable(ctx, root, action == "remove")
			}
			if err == nil {
				result, err = r.Enrollment(ctx, root)
			}
			if err = errors.Join(err, r.Close()); err != nil {
				return err
			}
		}
	}
	if *machine {
		return json.NewEncoder(out).Encode(struct {
			Version int `json:"version"`
			journal.Enrollment
			Live bool `json:"live"`
		}{1, result, false})
	}
	_, err = fmt.Fprintf(out, "Enrollment %s · capture %t · handoff %t · injection %t · text %t · conversations %t · live off\n", result.State, result.Capture, result.Handoff, result.Injection, result.Text, result.Conversations)
	return err
}
