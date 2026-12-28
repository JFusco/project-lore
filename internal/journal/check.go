package journal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"path/filepath"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/project"
	"github.com/JFusco/project-lore/internal/trace"
)

var ErrCheck = errors.New("check does not match a completed targeted write and failed baseline")

type Condition struct {
	Path, Expected, Prerequisite, Goal string
}

// Valid reports whether the condition is acceptable before accessing a checkout.
func (q Condition) Valid() bool {
	return project.ArtifactPath(q.Path) && len(q.Expected) <= project.MaxArtifact && ValidProposalText(q.Goal) &&
		(q.Prerequisite == "" || project.ArtifactPath(q.Prerequisite) && q.Prerequisite != q.Path)
}

func (q Condition) key(ctx context.Context, c Checkout, base project.Commit) ([]byte, error) {
	key := q.request(c)
	if q.Prerequisite != "" {
		raw, err := base.File(ctx, q.Prerequisite)
		if err != nil {
			return nil, err
		}
		h := sha256.Sum256(raw)
		key = append(key, h[:]...)
	}
	return key, nil
}

// The fixed-size request digest precedes any prerequisite digest. Check
// the request before reading a caller-specified file at an older revision.
func (q Condition) request(c Checkout) []byte {
	return c.rule("exact-v1", q.Path, q.Expected, q.Prerequisite, q.Goal)
}

type Receipt struct {
	Case        int64  `json:"case"`
	Outcome     string `json:"outcome"`
	Group       int64  `json:"group"`
	State       string `json:"state"`
	Independent int    `json:"independent_cases"`
}

func (c Checkout) receipt(ctx context.Context, tx *sql.Tx, id, group int64) (Receipt, error) {
	d, err := c.draft(ctx, tx, group)
	if err != nil {
		return Receipt{}, err
	}
	for _, item := range d.Cases {
		if item.ID == id {
			return Receipt{id, item.Outcome, group, d.State, len(d.Support)}, nil
		}
	}
	return Receipt{}, ErrDenied
}

// Only the Claude adapter identifies file writes. Require a returned,
// unambiguous write in a closed turn. A fully replayed transport loss
// may remain in the trace, but an unresolved gap cannot establish credit.
func (s Session) matchWrite(ctx context.Context, tx *sql.Tx, call int64, path string) (int64, error) {
	if err := s.checkObservationSize(ctx, tx); err != nil {
		return 0, err
	}
	entries, err := readEntries(ctx, tx, s.scope())
	if err != nil {
		return 0, err
	}
	report := trace.Build(entries)
	if len(report.Turns) != 1 || report.Turns[0].Status != "completed" || report.Conflicts != 0 || report.Gaps != report.Disconnects {
		return 0, ErrCheck
	}
	physicalRoot, err := filepath.EvalSymlinks(s.parent.root)
	if err != nil {
		return 0, project.ErrCheckout
	}
	relative := fingerprint(s.source, s.id, nil, "target", path)
	absolute := fingerprint(s.source, s.id, nil, "target", filepath.Join(s.parent.root, path))
	physical := fingerprint(s.source, s.id, nil, "target", filepath.Join(physicalRoot, path))
	rows, err := tx.QueryContext(ctx, `SELECT k.alias FROM stream_keys k JOIN stream_tasks t ON k.session=t.session
		WHERE k.session=? AND k.alias>0 AND k.fingerprint IN (?,?,?)`, s.id, relative, absolute, physical)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	targets := make(map[int64]bool)
	for rows.Next() {
		var target int64
		if err := rows.Scan(&target); err != nil {
			return 0, err
		}
		targets[target] = true
	}
	if err := rows.Err(); err != nil {
		return 0, err
	}
	found := false
	for _, item := range report.Calls {
		if item.Operation != "write" || !targets[item.Target] {
			continue
		}
		if item.ID != call || item.Response != "ok" || item.Disputed || found {
			return 0, ErrCheck
		}
		found = true
	}
	if !found {
		return 0, ErrCheck
	}
	return report.Cursor, nil
}

func (c Checkout) StartCheck(ctx context.Context, session, call int64, q Condition) (Receipt, error) {
	if !q.Valid() {
		return Receipt{}, ErrProposal
	}
	s := Session{c, event.ClaudeCode(), session}
	var result Receipt
	err := s.access(ctx, func(tx *sql.Tx) error {
		cursor, err := s.matchWrite(ctx, tx, call, q.Path)
		if err != nil {
			return err
		}
		base, err := project.Head(ctx, c.root, c.identity)
		if err != nil {
			return err
		}
		content, err := base.File(ctx, q.Path)
		if err != nil {
			return err
		}
		if bytes.Equal(content, []byte(q.Expected)) {
			return ErrCheck
		}
		key, err := q.key(ctx, c, base)
		if err != nil {
			return err
		}
		var original []byte
		err = tx.QueryRowContext(ctx, "SELECT rule FROM proposals p JOIN cases x ON x.proposal=p.id WHERE x.session=? AND x.call=?", session, call).Scan(&original)
		if err == nil && !bytes.Equal(key, original) {
			return ErrCheck
		}
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		id, err := c.propose(ctx, tx, s.source.Client, "recovery", q.Goal, "Check the committed file against the expected content after a write.", key)
		if err != nil {
			return err
		}
		n, err := addCase(ctx, tx, id, session, call, cursor, "baseline_failed")
		if err != nil {
			return err
		}
		if err = trim(ctx, tx, c.registry.limit, session); err != nil {
			return err
		}
		result, err = c.receipt(ctx, tx, n, id)
		if err != nil {
			return err
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return Receipt{}, err
	}
	return result, nil
}

// Recheck identity after Git I/O. Use a rollback error if HEAD moved during
// the comparison, even if a proposal or observation has already been written.
func (c Checkout) revalidate(ctx context.Context) error {
	now, err := project.Inspect(ctx, c.root)
	if err != nil {
		return err
	}
	if now != c.identity {
		return project.ErrArtifact
	}
	return nil
}
