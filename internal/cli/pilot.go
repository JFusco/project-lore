package cli

import (
	"context"
	"encoding/json"
	jsonv2 "encoding/json/v2"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/JFusco/project-lore/internal/evaluation"
)

const pilotUsage = `Usage: lore pilot freeze|tickets|score|compare --stdin --json
Use one private v1 JSON document. Freeze once before assignment and retain
the pin separately. Keep schedules and audits away from blind scoring.
These commands never start clients, access the journal or grant approval.`

var errPilot = errors.New("Invalid pilot input. Check the v1 document, frozen assignment and evidence.")
var errPilotOutput = errors.New("Could not write pilot output.")

func pilotHelp(out io.Writer) error {
	if _, err := fmt.Fprintln(out, pilotUsage); err != nil {
		return errPilotOutput
	}
	return nil
}

func pilotCommand(ctx context.Context, args []string, in io.Reader, out io.Writer) error {
	if len(args) == 0 || len(args) == 1 && help(args[0]) {
		return pilotHelp(out)
	}
	var request any
	switch args[0] {
	case "freeze":
		request = &evaluation.Study{}
	case "tickets":
		request = &evaluation.Frozen{}
	case "score":
		request = &evaluation.Observation{}
	case "compare":
		request = &evaluation.ComparisonInput{}
	default:
		return errUsage
	}
	flags := flag.NewFlagSet("pilot "+args[0], flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	stdin := flags.Bool("stdin", false, "read one private document")
	machine := flags.Bool("json", false, "emit one v1 result")
	if err := flags.Parse(args[1:]); err == flag.ErrHelp {
		return pilotHelp(out)
	} else if err != nil || flags.NArg() != 0 || !*stdin || !*machine || in == nil {
		return errUsage
	}
	const limit = 2 << 20
	raw, err := io.ReadAll(io.LimitReader(in, limit+1))
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err != nil {
		return errFixtureRead
	}
	if len(raw) > limit || jsonv2.Unmarshal(raw, request, jsonv2.RejectUnknownMembers(true)) != nil {
		return errPilot
	}
	var result any
	switch v := request.(type) {
	case *evaluation.Study:
		result, err = evaluation.Freeze(*v)
	case *evaluation.Frozen:
		var tickets []string
		tickets, err = v.Tickets()
		result = struct {
			Version int      `json:"v"`
			Tickets []string `json:"tickets"`
		}{1, tickets}
	case *evaluation.Observation:
		result, err = v.Score()
	case *evaluation.ComparisonInput:
		result, err = v.Compare()
	}
	if err != nil {
		return errPilot
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err := json.NewEncoder(out).Encode(result); err != nil {
		return errPilotOutput
	}
	return nil
}
