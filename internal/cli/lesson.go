package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/JFusco/project-lore/internal/journal"
)

const lessonUsage = `Usage: lore draft approve|reject|replace --id GROUP --stdin [--json]
       lore lesson search [--session N] --stdin [--json]
       lore lesson show|status|suspend --id VERSION [--json]
       lore lesson forget --id VERSION --confirm [--json]
       lore lesson expose --id VERSION --session N [--json]
       lore lesson link --id VERSION --case N [--json]
Inspect the group with lore draft show --id GROUP first.
For approve and replace supply {"v":1,"review":"TOKEN","advice":"..."}.
For reject use reason instead of advice. For search use {"v":1,"query":"..."}.
Expose acknowledges delivery. Link an observed later action before finishing its check.
Forget removes the entire lesson group, all versions and related receipts.`

var errLessonInput = errors.New("Invalid lesson input. See lore lesson --help.")

func lessonCommand(ctx context.Context, args []string, in io.Reader, out io.Writer) (err error) {
	if len(args) == 1 || len(args) == 2 && help(args[1]) {
		_, err = fmt.Fprintln(out, lessonUsage)
		return err
	}
	action := args[1]
	verb := args[0] + " " + action
	fs := flag.NewFlagSet(verb, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	machine := fs.Bool("json", false, "JSON report")
	var id, session, caseID int64
	var input, confirm bool
	var keys []string
	bind := func(name string, dest *int64) {
		fs.Func(name, "local alias", func(s string) error {
			if *dest != 0 {
				return errUsage
			}
			n, err := identifier(s)
			*dest = n
			return err
		})
	}
	if verb != "lesson search" {
		bind("id", &id)
	}
	switch verb {
	case "draft approve", "draft replace":
		keys = []string{"review", "advice"}
	case "draft reject":
		keys = []string{"review", "reason"}
	case "lesson search":
		keys = []string{"query"}
		bind("session", &session)
	case "lesson show", "lesson status", "lesson suspend":
	case "lesson forget":
		fs.BoolVar(&confirm, "confirm", false, "delete the group")
	case "lesson expose":
		bind("session", &session)
	case "lesson link":
		bind("case", &caseID)
	default:
		return errUsage
	}
	if keys != nil {
		fs.BoolVar(&input, "stdin", false, "read one v1 object")
	}
	if err := fs.Parse(args[2:]); err == flag.ErrHelp {
		_, err = fmt.Fprintln(out, lessonUsage)
		return err
	} else if err != nil || fs.NArg() != 0 || input != (keys != nil) ||
		(action != "search" && id == 0) || (action == "expose" && session == 0) ||
		(action == "link" && caseID == 0) || (action == "forget" && !confirm) {
		return errUsage
	}
	var decision journal.Decision
	var query string
	if input {
		fields, err := readPayload(in, keys...)
		if err != nil {
			if errors.Is(err, errEvidenceInput) {
				return errLessonInput
			}
			return err
		}
		if action == "search" {
			query = fields.Bounded("query", 480)
			if journal.SearchTerms(query) == "" {
				return errLessonInput
			}
		} else {
			decision = journal.Decision{Action: action, Review: fields.Text("review"), Text: fields.Bounded(keys[1], 480)}
			if !decision.Valid() {
				return errLessonInput
			}
		}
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
	switch action {
	case "approve", "replace", "reject", "show":
		var lesson journal.Lesson
		if action == "show" {
			lesson, err = c.Lesson(ctx, id)
		} else {
			lesson, err = c.Decide(ctx, id, decision)
		}
		if err != nil {
			return err
		}
		return printLessons(out, []journal.Lesson{lesson}, *machine)
	case "search":
		var lessons []journal.Lesson
		if session == 0 {
			lessons, err = c.Search(ctx, query)
		} else {
			lessons, err = c.Retrieve(ctx, query, session)
		}
		if err != nil {
			return err
		}
		return printLessons(out, lessons, *machine)
	case "status":
		report, err := c.Status(ctx, id)
		if err != nil {
			return err
		}
		return printUsageReport(out, report, *machine)
	case "suspend":
		err = c.Suspend(ctx, id)
	case "forget":
		err = c.ForgetLesson(ctx, id)
	case "expose":
		err = c.Expose(ctx, id, session)
	case "link":
		err = c.Link(ctx, id, caseID)
	}
	if err != nil {
		return err
	}
	return printLessonAction(out, id, action, *machine)
}
