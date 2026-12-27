package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/JFusco/project-lore/internal/journal"
	"github.com/JFusco/project-lore/internal/project"
)

const projectUsage = `Usage: lore project approve|status [--json]
       lore project forget --confirm [--json]
Approve the current Git root at HEAD, check its approval, or remove its approval
and retained sessions for this checkout. These commands never start capture.`

func projectCommand(ctx context.Context, cmd string, out io.Writer, machine bool) error {
	r, root, err := openRegistry(ctx, cmd == "project approve")
	if err != nil {
		return err
	}
	status := "approved"
	switch cmd {
	case "project approve":
		_, err = r.Approve(ctx, root)
	case "project status":
		_, err = r.Resolve(ctx, root)
	case "project forget":
		err = r.Forget(ctx, root)
		status = "forgotten"
	}
	if err = errors.Join(err, r.Close()); err != nil {
		return err
	}
	if machine {
		return json.NewEncoder(out).Encode(struct {
			Version int    `json:"version"`
			Status  string `json:"status"`
			Capture bool   `json:"live_capture"`
		}{1, status, false})
	}
	_, err = fmt.Fprintf(out, "Checkout %s · live capture off\n", status)
	return err
}

func openRegistry(ctx context.Context, approve bool) (*journal.Registry, string, error) {
	root, err := os.Getwd()
	if err != nil {
		return nil, "", err
	}
	base, err := os.UserConfigDir()
	if err != nil || !filepath.IsAbs(base) {
		return nil, "", journal.ErrPrivate
	}
	dir := filepath.Join(base, "Project Lore")
	if approve {
		if _, err := project.Inspect(ctx, root); err != nil {
			return nil, "", err
		}
		if err = os.MkdirAll(dir, 0700); err != nil {
			return nil, "", err
		}
	} else if _, err = os.Lstat(filepath.Join(dir, "registry.sqlite")); errors.Is(err, os.ErrNotExist) {
		return nil, "", journal.ErrDenied
	}
	r, err := journal.OpenRegistry(ctx, dir)
	if err != nil {
		return nil, "", err
	}
	return r, root, nil
}
