package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/JFusco/project-lore/internal/mcp"
)

const mcpUsage = `Usage: lore mcp serve
Serve read-only lesson search, lookup, task context and handoff previews over stdio.
Start in an approved checkout root. Close stdin to stop.`

func mcpCommand(ctx context.Context, args []string, in io.Reader, out io.Writer) (err error) {
	if len(args) == 0 || len(args) == 1 && help(args[0]) || len(args) == 2 && args[0] == "serve" && help(args[1]) {
		_, err = fmt.Fprintln(out, mcpUsage)
		return err
	}
	flags := flag.NewFlagSet("mcp serve", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	if args[0] != "serve" || flags.Parse(args[1:]) != nil || flags.NArg() != 0 {
		return errUsage
	}
	r, root, err := openRegistry(ctx, false)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	// Pin this grant. A replacement approval requires a new connection.
	c, err := r.Resolve(ctx, root)
	if err != nil {
		return err
	}
	return mcp.Serve(ctx, in, out, c)
}
