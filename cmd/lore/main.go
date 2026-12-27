// Command lore runs the local evidence journal.
package main

import (
	"context"
	"os"
	"os/signal"

	"github.com/JFusco/project-lore/internal/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Run(ctx, os.Args[1:], stdin{ctx}, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}
