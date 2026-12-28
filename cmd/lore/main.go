// Command lore runs the local evidence journal.
package main

import (
	"context"
	"io"
	"os"
	"os/signal"

	"github.com/JFusco/project-lore/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	var out io.Writer = os.Stdout
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		out = stdout{ctx}
	}
	code := cli.Run(ctx, os.Args[1:], stdin{ctx}, out, os.Stderr)
	stop()
	os.Exit(code)
}
