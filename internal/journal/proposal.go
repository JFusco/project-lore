package journal

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"unicode"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
)

var ErrProposal = errors.New("invalid proposal")
var ErrLimit = errors.New("local proposal limit reached")

// Only an operator's explicit, short, single-line text may reach a proposal.
// Refuse rather than store a masked or truncated substitute for the intent.
func validText(s string) bool {
	v := content.Filter(s)
	return len(s) > 0 && len(s) <= 480 && !v.Truncated && !v.Redacted && s == v.Text &&
		strings.IndexFunc(s, func(r rune) bool {
			return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '\u2028' || r == '\u2029'
		}) < 0
}

// Encode a fixed tuple to avoid ambiguous concatenation. The stored key
// is local to the grant and does not expose a path or expected file text.
func (c Checkout) rule(fields ...string) []byte {
	raw, _ := json.Marshal(fields)
	return fingerprint(event.Source{Client: "lore"}, c.checkout, nil, "rule", string(raw))
}

func (c Checkout) propose(ctx context.Context, tx *sql.Tx, client, kind, summary, reason string, key []byte) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM proposals WHERE checkout=? AND client=? AND rule=? AND version=1`, c.checkout, client, key).Scan(&id)
	if !errors.Is(err, sql.ErrNoRows) {
		return id, err
	}
	id = alias()
	res, err := tx.ExecContext(ctx, `INSERT INTO proposals(id,checkout,client,version,kind,summary,reason,rule)
		SELECT ?,?,?,1,?,?,?,? WHERE (SELECT count(*) FROM proposals WHERE checkout=?)<256`,
		id, c.checkout, client, kind, summary, reason, key, c.checkout)
	if err != nil {
		return 0, err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return 0, ErrLimit
	}
	return id, nil
}

func addCase(ctx context.Context, tx *sql.Tx, proposal, session, call, cursor int64, outcome string) (int64, error) {
	var id int64
	err := tx.QueryRowContext(ctx, "SELECT id FROM cases WHERE proposal=? AND session=? AND call=?", proposal, session, call).Scan(&id)
	if !errors.Is(err, sql.ErrNoRows) {
		return id, err
	}
	id = alias()
	res, err := tx.ExecContext(ctx, `INSERT INTO cases(id,proposal,session,call,cursor,outcome)
		SELECT ?,?,?,?,?,? WHERE (SELECT count(*) FROM cases WHERE proposal=?)<256`, id, proposal, session, call, cursor, outcome, proposal)
	if err != nil {
		return 0, err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return 0, ErrLimit
	}
	return id, nil
}

// Submit records an explicit statement, not a tool-derived verification.
// The current session fixes its source, scope, lifetime and provenance.
func (c Checkout) Submit(ctx context.Context, session int64, kind, summary, reason string) (Draft, error) {
	if (kind != "correction" && kind != "decision") || !validText(summary) || !validText(reason) {
		return Draft{}, ErrProposal
	}
	var draft Draft
	err := c.access(ctx, func(tx *sql.Tx) error {
		var src event.Source
		err := tx.QueryRowContext(ctx, `SELECT client,source,version FROM sessions
			WHERE checkout=? AND revision=? AND id=? AND size>0 AND id NOT IN (SELECT id FROM forgotten)`,
			c.checkout, c.identity.Revision[:], session).Scan(&src.Client, &src.Transport, &src.Version)
		if err != nil {
			return available(err)
		}
		if !src.IsStream() {
			return ErrDenied
		}
		id, err := c.propose(ctx, tx, src.Client, kind, summary, reason, c.rule(kind, summary, reason))
		if err != nil {
			return err
		}
		if _, err = addCase(ctx, tx, id, session, 0, 0, "submitted"); err != nil {
			return err
		}
		if err = trim(ctx, tx, c.registry.limit, session); err != nil {
			return err
		}
		draft, err = c.draft(ctx, tx, id)
		return err
	})
	if err != nil {
		return Draft{}, err
	}
	return draft, nil
}

// Dispute preserves the first objection. Retries cannot overwrite or clear it.
func (c Checkout) Dispute(ctx context.Context, id int64, reason string) (Draft, error) {
	if !validText(reason) {
		return Draft{}, ErrProposal
	}
	var draft Draft
	err := c.access(ctx, func(tx *sql.Tx) error {
		d, err := c.draft(ctx, tx, id)
		if err != nil {
			return err
		}
		if d.Objection != "" && d.Objection != reason {
			return ErrConflict
		}
		if _, err = tx.ExecContext(ctx, "UPDATE proposals SET objection=? WHERE id=? AND checkout=?", reason, id, c.checkout); err != nil {
			return err
		}
		if err = trim(ctx, tx, c.registry.limit, 0); err != nil {
			return err
		}
		draft, err = c.draft(ctx, tx, id)
		return err
	})
	if err != nil {
		return Draft{}, err
	}
	return draft, nil
}
