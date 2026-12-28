package project

import (
	"context"
	"errors"
	"os"
)

// DesktopMarker inspects only the type of one fixed leaf in a disposable
// checkout. It never opens the leaf or follows a link into another project.
func DesktopMarker(ctx context.Context, root string, id Identity) (present, unexpected bool, err error) {
	head, err := Head(ctx, root, id)
	if err != nil {
		return false, false, err
	}
	tag, err := head.File(ctx, "lore-desktop-probe")
	if err != nil || string(tag) != "disposable-v1\n" {
		return false, false, ErrArtifact
	}
	dir, err := os.OpenRoot(root)
	if err != nil {
		return false, false, err
	}
	defer dir.Close()
	info, err := dir.Lstat("lore-desktop-effect")
	if errors.Is(err, os.ErrNotExist) {
		return false, false, nil
	}
	if err != nil {
		return false, false, err
	}
	return true, !info.IsDir(), nil
}
