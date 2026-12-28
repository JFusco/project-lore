package journal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"unicode/utf8"

	"github.com/JFusco/project-lore/internal/project"
)

type baseline struct{ lineage, rule, before []byte }

// Names, client changes, a new dispatch and a revert to the same failure
// cannot turn one observed failure into independent support.
func (c Checkout) baseline(ctx context.Context, dispatch []byte, q *Condition) (baseline, error) {
	if q == nil {
		return baseline{lineage: dispatch}, nil
	}
	head, err := project.Head(ctx, c.root, c.identity)
	if err != nil {
		return baseline{}, err
	}
	rule, err := failureRule(ctx, c, head, *q)
	if err != nil {
		return baseline{}, err
	}
	raw, err := head.File(ctx, q.Path)
	if err != nil {
		return baseline{}, err
	}
	if bytes.Equal(raw, []byte(q.Expected)) {
		return baseline{}, ErrCheck
	}
	before := sha256.Sum256(raw)
	return baseline{lineage: c.rule("failure-v1", hex.EncodeToString(rule), hex.EncodeToString(before[:])), rule: rule, before: before[:]}, nil
}

func failureRule(ctx context.Context, c Checkout, head project.Commit, q Condition) ([]byte, error) {
	// A human-readable goal is mutable. Bind the target and condition bytes.
	q.Goal = ""
	return q.key(ctx, c, head)
}

// ObserveChange reads the current authorized commit only. Record the first
// direct child with a changed target and identical prerequisites, once.
// This does not prove authorship, grant a read or establish success.
func (c Checkout) ObserveChange(ctx context.Context, q Condition) error {
	if !q.Valid() || !utf8.ValidString(q.Expected) || c.generation == 0 || !c.options.Capture {
		return ErrDenied
	}
	return c.access(ctx, func(tx *sql.Tx) error {
		head, err := project.Head(ctx, c.root, c.identity)
		if err != nil {
			return err
		}
		rule, err := failureRule(ctx, c, head, q)
		if err != nil {
			return err
		}
		raw, err := head.File(ctx, q.Path)
		if err != nil {
			return err
		}
		after := sha256.Sum256(raw)
		rows, err := tx.QueryContext(ctx, `SELECT id,base FROM tasks WHERE checkout=? AND rule=? AND before<>?
   AND (transition IS NULL OR transition=?)`, c.checkout, rule, after[:], c.identity.Revision[:])
		if err != nil {
			return err
		}
		defer rows.Close()
		var matched int64
		for rows.Next() {
			var id int64
			var base []byte
			if err := rows.Scan(&id, &base); err != nil {
				return err
			}
			if _, err := head.Parent(ctx, base); err == nil {
				matched = id
				break
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if err := rows.Close(); err != nil {
			return err
		}
		if matched == 0 {
			return ErrCheck
		}
		if _, err := tx.ExecContext(ctx, "UPDATE tasks SET transition=? WHERE id=? AND transition IS NULL", c.identity.Revision[:], matched); err != nil {
			return err
		}
		return c.revalidate(ctx)
	})
}
