package journal

import (
	"bytes"
	"context"
	"database/sql"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/evidence"
	"github.com/JFusco/project-lore/internal/project"
)

// FinishCheck accepts only the approved direct child of the saved baseline.
// This grant can read a case across revisions, never the old session body.
func (c Checkout) FinishCheck(ctx context.Context, id int64, q Condition) (Receipt, error) {
	if !q.valid() {
		return Receipt{}, ErrProposal
	}
	var result Receipt
	err := c.access(ctx, func(tx *sql.Tx) error {
		var group int64
		var key, baseID, destination []byte
		var outcome string
		src := event.ClaudeCode()
		err := tx.QueryRowContext(ctx, `SELECT p.id,p.rule,s.revision,x.destination,x.outcome
			FROM cases x JOIN proposals p ON p.id=x.proposal JOIN sessions s ON x.session=s.id
			WHERE x.id=? AND p.checkout=? AND s.checkout=p.checkout AND p.client=s.client
			AND s.client=? AND s.source=? AND s.version=? AND p.kind='recovery' AND p.version=1
			AND s.id NOT IN (SELECT id FROM forgotten)`, id, c.checkout, src.Client, src.Transport, src.Version).
			Scan(&group, &key, &baseID, &destination, &outcome)
		if err != nil {
			return available(err)
		}
		if !bytes.HasPrefix(key, q.request(c)) || (destination != nil && !bytes.Equal(destination, c.identity.Revision[:])) {
			return ErrCheck
		}
		head, err := project.Head(ctx, c.root, c.identity)
		if err != nil {
			return err
		}
		base, err := head.Parent(ctx, baseID)
		if err != nil {
			return err
		}
		original, err := q.key(ctx, c, base)
		if err != nil {
			return err
		}
		if !bytes.Equal(original, key) {
			return ErrCheck
		}
		if outcome == "baseline_failed" {
			current, err := q.key(ctx, c, head)
			if err != nil {
				return err
			}
			next := evidence.Inconclusive
			if bytes.Equal(current, key) {
				before, err := base.File(ctx, q.Path)
				if err != nil {
					return err
				}
				after, err := head.File(ctx, q.Path)
				if err != nil {
					return err
				}
				next = evidence.Compare(before, after, []byte(q.Expected))
			}
			if _, err := tx.ExecContext(ctx, "UPDATE cases SET outcome=?,destination=? WHERE id=?", string(next), c.identity.Revision[:], id); err != nil {
				return err
			}
		}
		result, err = c.receipt(ctx, tx, id, group)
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
