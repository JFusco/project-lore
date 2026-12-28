package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/JFusco/project-lore/internal/health"
)

var errHealthOutput = errors.New("could not write health report")

func healthCommand(ctx context.Context, out io.Writer, machine, watch bool) error {
	monitor := health.New()
	for {
		report, err := monitor.Read(ctx)
		if err != nil {
			return err
		}
		if err := printHealth(out, report, machine); err != nil {
			return errHealthOutput
		}
		if !watch {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(health.Interval):
		}
	}
}

func printHealth(out io.Writer, report health.Report, machine bool) error {
	if machine {
		return json.NewEncoder(out).Encode(report)
	}
	var buf strings.Builder
	for _, p := range report.Providers {
		fmt.Fprintf(&buf, "%s  %s  %s\n", p.Name, p.Checked.Format(time.RFC3339), p.URL)
		if p.Error != "" {
			if p.Observed == nil {
				fmt.Fprintf(&buf, "  Unavailable (%s)\n", p.Error)
				continue
			}
			fmt.Fprintf(&buf, "  Stale (%s), last successful check %s\n", p.Error, p.Observed.Format(time.RFC3339))
		}
		for _, s := range p.Services {
			state := strings.ReplaceAll(s.Status, "_", " ")
			if s.Status == "no_incidents" {
				state = "no active incident reported"
			}
			if p.Error != "" {
				state += " (stale)"
			}
			fmt.Fprintf(&buf, "  %s  %s\n", s.Name, state)
		}
	}
	_, err := io.WriteString(out, buf.String())
	return err
}
