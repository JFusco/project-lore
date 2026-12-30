package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"

	"github.com/JFusco/project-lore/internal/capture"
	"github.com/JFusco/project-lore/internal/journal"
)

const desktopUsage = `Usage: lore desktop arm [--json]
       lore desktop recover --session ID [--stop-reported] [--json]
       lore desktop hooks --confirm
       lore desktop hook --binding KEY
       lore desktop status [--stop-reported] [--json]
One manual or callback exercise per capture enrollment in a disposable checkout.
Hooks prints private settings for the fixed test. It installs nothing.
Status checks the marker and reports callback evidence without a chat ID.
Arm records the absent marker. Recover checks it without repeating work.
Use --stop-reported only after a person pressed Stop in this exercise.
Automatic Desktop capture, continuation and context delivery are off.`

func desktopCommand(ctx context.Context, args []string, in io.Reader, out io.Writer) (err error) {
	if len(args) == 0 || len(args) == 1 && help(args[0]) {
		_, err = fmt.Fprintln(out, desktopUsage)
		return err
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var machine, confirm bool
	var binding string
	if args[0] != "hooks" && args[0] != "hook" {
		fs.BoolVar(&machine, "json", false, "emit result")
	}
	var session int64
	var stop bool
	switch args[0] {
	case "arm":
	case "hooks":
		fs.BoolVar(&confirm, "confirm", false, "enable disposable observation")
	case "hook":
		fs.StringVar(&binding, "binding", "", "private exercise binding")
	case "status":
		fs.BoolVar(&stop, "stop-reported", false, "operator report")
	case "recover":
		fs.Int64Var(&session, "session", 0, "local session")
		fs.BoolVar(&stop, "stop-reported", false, "operator report")
	default:
		return errUsage
	}
	if err = fs.Parse(args[1:]); err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, desktopUsage)
		return err
	}
	if err != nil || fs.NArg() != 0 || args[0] == "recover" && session <= 0 || args[0] == "hooks" && !confirm || args[0] == "hook" && len(binding) != 64 {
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
	switch args[0] {
	case "hooks":
		key, err := c.ArmDesktopLink(ctx)
		if err != nil {
			return err
		}
		return writeHookSettings(out, "desktop hook", key, false)
	case "hook":
		return capture.DesktopHook(ctx, c, root, binding, in)
	case "status":
		report, err := c.DesktopStatus(ctx, stop)
		if err != nil {
			return err
		}
		if machine {
			return json.NewEncoder(out).Encode(report)
		}
		var b bytes.Buffer
		fmt.Fprintf(&b, "Desktop exercise · Task %s · Bound %t · Resume callback %t · Continue callback %t · Closed %t\n",
			strconv.FormatInt(report.Task, 36), report.Bound, report.Resumed, report.Continued, report.Closed)
		fmt.Fprintf(&b, "Started %d · Returns %d · Interruptions %d · Stop callbacks %d · Stop reported %t · %s\n",
			report.Starts, report.Returns, report.Interruptions, report.Stops, report.StopReported, report.Status())
		fmt.Fprintf(&b, "Gaps %d · Conflicts %d\n", report.Trace.Gaps, report.Trace.Conflicts)
		for _, call := range report.Trace.Calls {
			if call.Disputed {
				fmt.Fprintf(&b, "  T%d/C%d  disputed call\n", call.Turn, call.ID)
			} else if call.Response == "unknown" {
				fmt.Fprintf(&b, "  T%d/C%d  no return observed\n", call.Turn, call.ID)
			}
		}
		printReturnIssues(&b, &report.Trace)
		fmt.Fprintln(&b, "Origin, author and exit unknown. Do not repeat the write.")
		_, err = io.Copy(out, &b)
		return err
	}
	var a *journal.Attempt
	if args[0] == "arm" {
		session, a, err = c.ArmDesktop(ctx)
	} else {
		a, err = c.RecoverDesktop(ctx, session, stop)
	}
	if err != nil {
		return err
	}
	if machine {
		return json.NewEncoder(out).Encode(struct {
			Version int   `json:"version"`
			Session int64 `json:"session"`
			Task    int64 `json:"task"`
			*journal.DesktopRecovery
			Mode   string `json:"mode"`
			Exit   string `json:"exit"`
			Author string `json:"author"`
			Origin string `json:"origin"`
		}{1, session, a.Task, a.Desktop, "manual", "unknown", "unknown", "unknown"})
	}
	d := a.Desktop
	_, err = fmt.Fprintf(out, "Manual Desktop exercise · Task %s · Session %d\n%s · Stop reported by operator: %t\nExit, author and prompt origin unknown. Do not repeat the write.\n", strconv.FormatInt(a.Task, 36), session, d.Status(), d.StopReported)
	return err
}
