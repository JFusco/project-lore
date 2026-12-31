package cli

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/JFusco/project-lore/internal/connection"
	"github.com/JFusco/project-lore/internal/journal"
)

const learnUsage = `Usage: lore learn --local --client claude-code|codex-cli [--json]
Run two synthetic repairs using a temporary profile and a local scripted provider.
Review the pending lesson before a third task can receive it. The operator
checks each direct child once and reviews the result on a new disposable base.
No real account, saved memory, automatic use or effectiveness credit.`

var errLearn = errors.New("Learning exercise stopped without a verified result.")

func learnCommand(ctx context.Context, args []string, in io.Reader, out, diagnostics io.Writer) error {
	flags := flag.NewFlagSet("learn", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	local := flags.Bool("local", false, "local script only")
	client := flags.String("client", "", "installed CLI")
	machine := flags.Bool("json", false, "emit result")
	if err := flags.Parse(args); err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, learnUsage)
		return err
	} else if err != nil || flags.NArg() != 0 || !*local || (*client != "claude-code" && *client != "codex-cli") {
		return errUsage
	}
	name := "Claude Code"
	if *client == "codex-cli" {
		name = "Codex CLI"
	}
	err := connection.Learn(ctx, *client, func() bool {
		var challenge [8]byte
		rand.Read(challenge[:])
		line := "approve " + hex.EncodeToString(challenge[:])
		if in == nil {
			return false
		}
		if _, err := fmt.Fprintf(diagnostics, "%s · local scripted exercise\nTwo independent JSON layout failures recovered on distinct bases.\nPending lesson for sample.json\n%s\nTo approve this version for one new disposable task, type %s\n", name, journal.LayoutAdvice, line); err != nil {
			return false
		}
		input, err := bufio.NewReader(io.LimitReader(in, 128)).ReadString('\n')
		return err == nil && (input == line+"\n" || input == line+"\r\n")
	})
	if err != nil {
		return errLearn
	}
	if *machine {
		return json.NewEncoder(out).Encode(map[string]any{"version": 1, "client": *client, "mode": "local_script", "independent_recoveries": 2, "lesson_version": 1, "first_request_copies": 1, "application": "matched", "outcome": "recovered", "support_after": 2})
	}
	_, err = fmt.Fprintln(out, "Local script · 2 independent recoveries · lesson v1 delivered once · matched edit · layout recheck passed · support remains 2. Effectiveness unmeasured.")
	return err
}
