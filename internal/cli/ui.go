package cli

import (
	"context"
	"errors"
	"io"

	"github.com/JFusco/project-lore/internal/webui"
)

func uiCommand(ctx context.Context, out io.Writer, examples bool) (err error) {
	if examples {
		load, err := webui.Demo(demo)
		if err != nil {
			return err
		}
		return webui.Serve(ctx, out, load)
	}
	r, root, err := openRegistry(ctx, false)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, r.Close()) }()
	checkout, err := r.Resolve(ctx, root)
	if err != nil {
		return err
	}
	return webui.Serve(ctx, out, webui.Recent(checkout))
}
