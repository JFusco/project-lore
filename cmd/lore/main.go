// Command lore runs the local evidence journal.
package main

import (
	"context"
	"io"
	"os"
	"os/signal"
	"time"

	"github.com/JFusco/project-lore/internal/cli"
)

func main() { os.Exit(run()) }

func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	// Share the hook budget with the interruptible pipe read. Leave the
	// host time to collect the exit before its two-second command timeout.
	if len(os.Args) >= 3 && (os.Args[1] == "capture" || os.Args[1] == "desktop") && os.Args[2] == "hook" {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 1800*time.Millisecond)
		defer cancel()
	}
	var out io.Writer = os.Stdout
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		out = stdout{ctx}
	}
	return cli.Run(ctx, os.Args[1:], stdin{ctx}, out, os.Stderr)
}
