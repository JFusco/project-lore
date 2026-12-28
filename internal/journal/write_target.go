package journal

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unicode"

	"github.com/JFusco/project-lore/internal/project"
	"github.com/JFusco/project-lore/internal/trace"
	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// Keep the original target alias for stream replay. Bind write calls to
// normalized checkout-relative names separately, before dropping raw input.
// Never resolve ".." through a possible symlink in the working tree.
func (s Session) writeTarget(path string) (exact, folded []byte, hardlinked bool) {
	if last := path[strings.LastIndexByte(path, '/')+1:]; last == "" || last == "." {
		return nil, nil, false
	}
	for part := range strings.SplitSeq(path, "/") {
		if part == ".." {
			return nil, nil, false
		}
	}
	path = filepath.Clean(path)
	if filepath.IsAbs(path) {
		root := s.parent.root
		if !strings.HasPrefix(path, root+"/") {
			var err error
			root, err = filepath.EvalSymlinks(root)
			if err != nil {
				return nil, nil, false
			}
		}
		var ok bool
		path, ok = strings.CutPrefix(path, root+"/")
		if !ok {
			return nil, nil, false
		}
	}
	if !project.ArtifactPath(path) {
		return nil, nil, false
	}
	prefix := s.parent.root
	for part := range strings.SplitSeq(path, "/") {
		prefix = filepath.Join(prefix, part)
		info, err := os.Lstat(prefix)
		if errors.Is(err, os.ErrNotExist) {
			break
		}
		if err != nil || info.Mode()&os.ModeSymlink != 0 {
			return nil, nil, false
		}
		if info.Mode().IsRegular() {
			stat, ok := info.Sys().(*syscall.Stat_t)
			hardlinked = !ok || stat.Nlink > 1
		}
	}
	// Git path identity stays byte-exact. Compare competing spellings
	// with full folding, then keep simple folds from Go's newer Unicode tables.
	foldedPath := cases.Fold().String(norm.NFD.String(path))
	foldedPath = strings.Map(func(r rune) rune {
		first := r
		for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
			first = min(first, next)
		}
		return first
	}, foldedPath)
	return fingerprint(s.source, s.id, nil, "write-file-v1", path),
		fingerprint(s.source, s.id, nil, "write-file-folded-v1", norm.NFD.String(foldedPath)), hardlinked
}

// A missing row is eligible only for a lone legacy write. A rejected row is
// never eligible. Multiple writes need bindings that establish distinctness.
func writeBinding(ctx context.Context, tx *sql.Tx, session, call int64) ([]byte, error) {
	var digest []byte
	err := tx.QueryRowContext(ctx, `WITH writes AS (
		SELECT json_extract(CAST(body AS TEXT),'$.call') AS call FROM observations
		WHERE session=?1 AND json_extract(CAST(body AS TEXT),'$.op')='write'
	)
	SELECT selected.digest FROM writes
	LEFT JOIN write_targets selected ON selected.session=?1 AND selected.call=writes.call
	WHERE writes.call=?2 AND selected.binding IS NOT 'rejected'
	AND ((SELECT count(*) FROM writes)=1 OR (
		selected.binding='bound' AND NOT EXISTS(
			SELECT 1 FROM writes other
			LEFT JOIN write_targets bound ON bound.session=?1 AND bound.call=other.call
			WHERE other.call<>writes.call AND
				(bound.binding IS NOT 'bound' OR bound.folded=selected.folded OR bound.digest=selected.digest)
		)
	))`, session, call).Scan(&digest)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCheck
	}
	return digest, err
}

func (s Session) uniqueWrite(ctx context.Context, tx *sql.Tx, calls []trace.Call, call int64, path string) error {
	var selected int64
	for _, item := range calls {
		if item.ID != call || item.Operation != "write" {
			continue
		}
		if selected != 0 || item.Response != "ok" || item.Disputed {
			return ErrCheck
		}
		selected = item.Target
	}
	expected, _, _ := s.writeTarget(path)
	if selected == 0 || expected == nil {
		return ErrCheck
	}
	digest, err := writeBinding(ctx, tx, s.id, call)
	if err != nil {
		return err
	}
	if digest != nil {
		if !bytes.Equal(digest, expected) {
			return ErrCheck
		}
		return nil
	}
	// Fall back to literal aliases for a single write imported by an older reader.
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
