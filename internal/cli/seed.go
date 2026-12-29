package cli

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/JFusco/project-lore/internal/capture"
	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/project"
)

const seedUsage = `Usage: lore seed scope|list [--json]
       lore seed preview --authorize --checkout KEY --revision KEY --source SOURCE --file PATH [--days 1..30] [--content] [--json]
       lore seed import --batch ID --confirm --file PATH [--limit 1..64] [--json]
       lore seed forget --batch ID --confirm [--json]
Select one trusted private export (codex-cli, claude-code, other-cli) or
one original completed run (review-plan, review-implementation). Attest
the export checkout and revision separately. Desktop is unsupported.
Preview saves counts only. Cancel with forget. Confirm each page to import.
Omit --content for a metadata-only export. Review runs require --content.`

func seedCommand(ctx context.Context, args []string, out io.Writer) (err error) {
	if len(args) == 0 || len(args) == 1 && help(args[0]) {
		_, err = fmt.Fprintln(out, seedUsage)
		return err
	}
	action := args[0]
	fs := flag.NewFlagSet(action, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	machine := fs.Bool("json", false, "structured result")
	var sel journal.SeedSelection
	var path string
	var id int64
	var confirm, authorize bool
	var limit int
	switch action {
	case "scope", "list":
	case "preview":
		fs.StringVar(&sel.Checkout, "checkout", "", "physical checkout")
		fs.StringVar(&sel.Revision, "revision", "", "historical revision")
		fs.StringVar(&sel.Source, "source", "", "source")
		fs.IntVar(&sel.Days, "days", 30, "lookback")
		fs.BoolVar(&sel.Content, "content", false, "include conversation text")
		fs.BoolVar(&authorize, "authorize", false, "approve historical read")
	case "import", "forget":
		fs.Int64Var(&id, "batch", 0, "preview identifier")
		fs.BoolVar(&confirm, "confirm", false, "operator decision")
		if action == "import" {
			fs.IntVar(&limit, "limit", 64, "records per transaction")
		}
	default:
		return errUsage
	}
	if action == "preview" || action == "import" {
		fs.StringVar(&path, "file", "", "selected input")
	}
	if err = fs.Parse(args[1:]); err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, seedUsage)
		return err
	}
	if err != nil || fs.NArg() != 0 {
		return errUsage
	}
	if action == "preview" {
		if !authorize || sel.Days < 1 || sel.Days > 30 || !journal.ValidSeedKey(sel.Revision) || !journal.ValidSeedKey(sel.Checkout) {
			return errUsage
		}
		switch sel.Source {
		case "codex-cli", "claude-code", "other-cli", "codex-desktop":
		case "review-implementation", "review-plan":
			if !sel.Content {
				return errUsage
			}
		default:
			return errUsage
		}
	}
	if (action == "import" || action == "forget") && (!confirm || id < 1) || action == "import" && (limit < 1 || limit > 64) ||
		(action == "import" || action == "preview") && (!filepath.IsAbs(path) || path != filepath.Clean(path) || strings.ContainsAny(path, "\r\n")) {
		return errUsage
	}
	if action == "scope" {
		root, err := os.Getwd()
		if err != nil {
			return err
		}
		identity, err := project.Inspect(ctx, root)
		if err != nil {
			return err
		}
		s := journal.HistoryScope(identity)
		if *machine {
			return seedJSON(out, s)
		}
		_, err = fmt.Fprintf(out, "Checkout %s\nRevision %s\n", s.Checkout, s.Revision)
		return err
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
	read := capture.SeedReader(root, path)
	var b journal.SeedBatch
	switch action {
	case "preview":
		b, err = c.PreviewSeed(ctx, sel, path, read)
	case "import":
		b, err = c.ContinueSeed(ctx, id, path, limit, read)
	case "forget":
		if err = c.ForgetSeed(ctx, id); err != nil {
			return err
		}
		if *machine {
			return seedJSON(out, "forgotten")
		}
		_, err = fmt.Fprintln(out, "Batch forgotten.")
		return err
	case "list":
		history, err := c.SeedHistory(ctx)
		if err != nil {
			return err
		}
		if *machine {
			return seedJSON(out, history.Batches)
		}
		for _, batch := range history.Batches {
			if err = printBatch(out, batch); err != nil {
				return err
			}
		}
		return nil
	}
	if err != nil {
		return err
	}
	if *machine {
		return seedJSON(out, b)
	}
	return printBatch(out, b)
}

func seedJSON(out io.Writer, v any) error {
	return json.NewEncoder(out).Encode(struct {
		Version int `json:"version"`
		Result  any `json:"result"`
	}{1, v})
}

func printBatch(out io.Writer, b journal.SeedBatch) error {
	category := "metadata"
	if b.Content {
		category += " and filtered conversations"
	}
	_, err := fmt.Fprintf(out, "Batch %d · %s · %s · %d days · %s\n%d eligible · %d excluded · %d unsupported · %d oversized · about %d bytes\n%d processed · %d added\n",
		b.ID, b.Source, b.State, b.Days, category, b.Eligible, b.Excluded, b.Unsupported, b.Oversized, b.Bytes, b.Cursor, b.Added)
	return err
}
