package journal

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"slices"
)

// PromptStatus is a historical receipt, never permission to read a lesson.
type PromptStatus struct {
	State     string          `json:"state"`
	Confirmed bool            `json:"confirmed"`
	Lessons   []PromptVersion `json:"lessons,omitempty"`
}

type PromptVersion struct {
	ID      int64 `json:"id"`
	Version int   `json:"version"`
	Sent    bool  `json:"sent"`
}

func (s Session) promptStatus(ctx context.Context, tx *sql.Tx) (*PromptStatus, error) {
	var p PromptStatus
	err := tx.QueryRowContext(ctx, "SELECT state,confirmed FROM first_requests WHERE session=?", s.id).Scan(&p.State, &p.Confirmed)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, `SELECT l.id,l.revision,p.sent FROM prompt_lessons p JOIN lessons l ON l.id=p.lesson
 WHERE p.session=? ORDER BY l.id LIMIT 3`, s.id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var v PromptVersion
		if err = rows.Scan(&v.ID, &v.Version, &v.Sent); err != nil {
			return nil, err
		}
		p.Lessons = append(p.Lessons, v)
	}
	return &p, rows.Err()
}

// FirstRequest is observed by the trusted transport at the model boundary.
// Digest the original user input and count exact context blocks in the
// first request before returning a tool call. The launcher checks the prompt
// digest in memory. A hook echo, model reply or later request cannot qualify.
type FirstRequest struct {
	Client, Native, Turn string
	Number, Copies       int
	BeforeAction         bool
	Context              string
	PromptDigest         [32]byte
}

type Delivery struct {
	layout             *LayoutVersion
	rule               *PromptRule
	binding            string
	session            Session
	native, turn, body [32]byte
	versions           []int64
	callbackTurn       []byte
}

func (d Delivery) SessionID() int64 { return d.session.id }

func (d Delivery) Confirm(ctx context.Context, p FirstRequest) error {
	s := d.session
	if s.id == 0 || p.Client != s.source.Client || p.Number != 1 || p.Copies != 1 || !p.BeforeAction || p.Context == "" || len(p.Context) >= 1500 ||
		sha256.Sum256([]byte(p.Context)) != d.body || !validKey(p.Native) || !validKey(p.Turn) ||
		sha256.Sum256([]byte(p.Native)) != d.native || sha256.Sum256([]byte(p.Turn)) != d.turn {
		return ErrDenied
	}
	return s.access(ctx, func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx, `SELECT f.session FROM first_requests f JOIN attempts a ON a.session=f.session
 WHERE f.session=? AND f.state IN ('reference','context','offer','choose','recovery') AND f.confirmed=0
 AND a.declined=0 AND a.disputed=0 AND a.high=0 AND a.turn=0
 AND NOT EXISTS(SELECT 1 FROM receiver_gaps WHERE session=f.session)
 AND NOT EXISTS(SELECT 1 FROM observations WHERE session=f.session)`, s.id).Scan(&id)
		if err != nil {
			return available(err)
		}
		if err = d.recheckLayout(ctx, tx); err != nil {
			return err
		}
		// A deleted or withdrawn version cannot be confirmed from a stale response.
		status, err := s.promptStatus(ctx, tx)
		if err != nil {
			return err
		}
		var ids []int64
		for _, l := range status.Lessons {
			if l.Sent {
				if _, err = s.parent.active(ctx, tx, l.ID); err != nil {
					return err
				}
				ids = append(ids, l.ID)
			}
		}
		if !slices.Equal(ids, d.versions) {
			return ErrStale
		}
		if err = s.parent.checkGrant(ctx, tx); err != nil {
			return err
		}
		if err = s.parent.revalidate(ctx); err != nil {
			return err
		}
		_, err = tx.ExecContext(ctx, "UPDATE first_requests SET confirmed=1 WHERE session=?", id)
		return err
	})
}
