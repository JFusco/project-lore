package journal

import (
	"bytes"
	"context"
	"database/sql"
	"path/filepath"
	"strings"

	"github.com/JFusco/project-lore/internal/project"
	"github.com/JFusco/project-lore/internal/trace"
)

// Keep the original target alias for stream replay. Bind write calls to
// normalized checkout-relative names separately, before dropping raw input.
// Never resolve ".." through a possible symlink in the working tree.
func (s Session) writeTarget(path string) []byte {
	for part := range strings.SplitSeq(path, "/") {
		if part == ".." {
			return nil
		}
	}
	path = filepath.Clean(path)
	if filepath.IsAbs(path) {
		root := s.parent.root
		if !strings.HasPrefix(path, root+"/") {
			var err error
			root, err = filepath.EvalSymlinks(root)
			if err != nil {
				return nil
			}
		}
		var ok bool
		path, ok = strings.CutPrefix(path, root+"/")
		if !ok {
			return nil
		}
	}
	if !project.ArtifactPath(path) {
		return nil
	}
	return fingerprint(s.source, s.id, nil, "write-file-v1", path)
}

// Older streams retain literal target fingerprints. A single write can
// still be verified against those exact names. Multiple writes require
// a binding for every write to rule out an alternate spelling.
func (s Session) uniqueWrite(ctx context.Context, tx *sql.Tx, calls []trace.Call, call int64, path string) error {
	rows, err := tx.QueryContext(ctx, "SELECT call,digest FROM write_targets WHERE session=?", s.id)
	if err != nil {
		return err
	}
	defer rows.Close()
	targets := map[int64][]byte{}
	for rows.Next() {
		var id int64
		var digest []byte
		if err := rows.Scan(&id, &digest); err != nil {
			return err
		}
		targets[id] = digest
	}
	if err := rows.Err(); err != nil {
		return err
	}
	expected := s.writeTarget(path)
	var selected int64
	writes := 0
	for _, item := range calls {
		if item.Operation != "write" {
			continue
		}
		writes++
		if item.ID == call {
			if selected != 0 || item.Response != "ok" || item.Disputed {
				return ErrCheck
			}
			selected = item.Target
		}
		if len(targets) > 0 {
			target, ok := targets[item.ID]
			if !ok || (item.ID == call) != bytes.Equal(target, expected) {
				return ErrCheck
			}
		}
	}
	if selected == 0 || len(expected) != 32 {
		return ErrCheck
	}
	if len(targets) > 0 {
		return nil
	}
	if writes != 1 {
		return ErrCheck
	}
	root, err := filepath.EvalSymlinks(s.parent.root)
	if err != nil {
		return project.ErrCheckout
	}
	key := func(name string) []byte { return fingerprint(s.source, s.id, nil, "target", name) }
	var matched bool
	err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM stream_keys
	  WHERE session=? AND alias=? AND fingerprint IN (?,?,?))`,
		s.id, selected, key(path), key(filepath.Join(s.parent.root, path)), key(filepath.Join(root, path))).Scan(&matched)
	if err != nil {
		return err
	}
	if !matched {
		return ErrCheck
	}
	return nil
}
