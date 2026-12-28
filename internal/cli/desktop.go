package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"

	"github.com/JFusco/project-lore/internal/journal"
)

const desktopUsage = `Usage: lore desktop arm [--json]
       lore desktop recover --session ID [--stop-reported] [--json]
One manual exercise per capture enrollment in a disposable checkout.
Arm records the absent marker. Recover checks it without repeating work.
Use --stop-reported only after a person pressed Stop in this exercise.
Automatic Desktop capture, continuation and context delivery are off.`

func desktopCommand(ctx context.Context, args []string, out io.Writer) (err error) {
	if len(args) == 0 || len(args) == 1 && help(args[0]) {
		_, err = fmt.Fprintln(out, desktopUsage)
		return err
	}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	machine := fs.Bool("json", false, "emit result")
	var session int64
	var stop bool
	switch args[0] {
	case "arm":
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
	if err != nil || fs.NArg() != 0 || args[0] == "recover" && session <= 0 {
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
	var a *journal.Attempt
	if args[0] == "arm" {
		session, a, err = c.ArmDesktop(ctx)
	} else {
		a, err = c.RecoverDesktop(ctx, session, stop)
	}
	if err != nil {
		return err
	}
	if *machine {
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
