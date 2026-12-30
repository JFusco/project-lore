package project

import (
	"bytes"
	"context"
	"sync"
)

type workspaceInventory struct {
	branch                   [32]byte
	index, staged, untracked []byte
}

// Only after verifying the physical checkout and revision, gather its
// branch and four independent inventories concurrently. Join every read
// before opening files. The next sample starts after this one completes.
func readInventory(ctx context.Context, root string) (workspaceInventory, error) {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	var files workspaceInventory
	var ignored []byte
	var group sync.WaitGroup
	group.Go(func() {
		anchor, err := InspectAnchor(ctx, root)
		if err != nil {
			cancel(err)
			return
		}
		files.branch = anchor.Branch
	})
	read := func(dst *[]byte, args ...string) {
		group.Go(func() {
			data, err := inventory(ctx, root, args...)
			if err != nil {
				cancel(err)
				return
			}
			*dst = data
		})
	}
	read(&files.index, "ls-files", "-z", "--stage")
	// Include status to distinguish deletion from edits. Intent-to-add
	// and a staged empty file may have identical ls-files entries.
	read(&files.staged, "diff", "--cached", "--name-status", "-z",
		"--no-renames", "--no-ext-diff", "--no-textconv", "--ita-invisible-in-index", "HEAD", "--")
	read(&files.untracked, "ls-files", "-z", "--others", "--exclude-standard")
	read(&ignored, "ls-files", "-z", "--others", "--ignored", "--exclude-standard", "--directory")
	group.Wait()

	// Preserve the original failure when a sibling was canceled.
	if context.Cause(ctx) == ErrCheckout {
		return workspaceInventory{}, ErrCheckout
	}
	// Never read ignored content or skip a possible input silently.
	if ctx.Err() != nil || len(ignored) != 0 {
		return workspaceInventory{}, ErrArtifact
	}
	for _, list := range [][]byte{files.index, files.staged, files.untracked} {
		if len(list) > 0 && list[len(list)-1] != 0 {
			return workspaceInventory{}, ErrArtifact
		}
	}
	// With renames disabled, staged entries have a status and a path.
	stagedFields := bytes.Count(files.staged, []byte{0})
	if stagedFields%2 != 0 || stagedFields > 2*maxPaths ||
		bytes.Count(files.index, []byte{0})+bytes.Count(files.untracked, []byte{0}) > maxPaths {
		return workspaceInventory{}, ErrArtifact
	}
	return files, nil
}

type inventoryDiagnostics struct{ seen bool }

func (d *inventoryDiagnostics) Write(p []byte) (int, error) {
	d.seen = d.seen || len(p) > 0
	return len(p), nil
}

type inventoryOutput []byte

func (out *inventoryOutput) Write(p []byte) (int, error) {
	if len(p) > maxInventory-len(*out) {
		return 0, ErrArtifact
	}
	*out = append(*out, p...)
	return len(p), nil
}

func inventory(ctx context.Context, root string, args ...string) ([]byte, error) {
	cmd := gitCommand(ctx, root, append([]string{"-c", "core.fsmonitor=false", "-c", "core.untrackedCache=false"}, args...)...)
	var diagnostics inventoryDiagnostics
	var data inventoryOutput
	cmd.Stdout, cmd.Stderr = &data, &diagnostics
	// Git may omit paths with a warning and still exit successfully.
	if err := cmd.Run(); err != nil || diagnostics.seen || ctx.Err() != nil {
		return nil, ErrArtifact
	}
	return data, nil
}
