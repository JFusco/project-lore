package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/JFusco/project-lore/internal/connection"
	"github.com/JFusco/project-lore/internal/journal"
)

var errConnect = errors.New("Local connection unverified. Check the installed client and local prerequisites.")

const connectUsage = `Usage: lore connect --local --client claude-code|codex-cli --approve-sample [--unrelated] [--json]
Launch one installed CLI with a temporary project, registry, hooks and local test provider.
--approve-sample permits two synthetic repairs and only this sample rule:
` + journal.LayoutAdvice + `
--unrelated checks that a different task receives no sample.
No existing project or account is needed. No release or application credit.`

func connectCommand(ctx context.Context, args []string, out io.Writer) error {
	flags := flag.NewFlagSet("connect", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	local := flags.Bool("local", false, "local test provider only")
	client := flags.String("client", "", "installed CLI")
	approve := flags.Bool("approve-sample", false, "approve sample layout")
	unrelated := flags.Bool("unrelated", false, "use an unrelated prompt")
	machine := flags.Bool("json", false, "emit result")
	if err := flags.Parse(args); err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, connectUsage)
		return err
	} else if err != nil || flags.NArg() != 0 || !*local || !*approve || (*client != "codex-cli" && *client != "claude-code") {
		return errUsage
	}
	copies, err := connection.Run(ctx, *client, !*unrelated)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return errConnect
	}
	state := "confirmed"
	if copies == 0 {
		state = "withheld"
	}
	if *machine {
		return json.NewEncoder(out).Encode(map[string]any{"version": 1, "mode": "local_sample", "client": *client, "delivery": state, "first_request_copies": copies})
	}
	_, err = fmt.Fprintf(out, "%s · local sample %s · first request copies %d. No live qualification.\n", *client, state, copies)
	return err
}
