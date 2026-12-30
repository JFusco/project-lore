package journal

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"strconv"
	"unicode/utf8"

	"github.com/JFusco/project-lore/internal/event"
)

// Stage records a controller dispatch before any action. A new attempt
// owns a fresh client session. Resume that session across turns or a restart.
// Dispatch is a stable delivery key, never a prompt or a display label.
func (c Checkout) Stage(ctx context.Context, src event.Source, dispatch string, failure *Condition) (Session, error) {
	return c.reserveAttempt(ctx, src, dispatch, reservation{failure: failure})
}

// Receive reserves the next attempt even when no receiver event ever arrives.
func (s Session) Receive(ctx context.Context, src event.Source, dispatch string) (Session, error) {
	if !s.source.IsLive() || !s.parent.options.Handoff {
		return Session{}, ErrDenied
	}
	return s.parent.reserveAttempt(ctx, src, dispatch, reservation{parent: s})
}

// StageReview groups the delegated calls of a single approved review. It
// neither offers a handoff nor grants access to any other session.
func (c Checkout) StageReview(ctx context.Context, src event.Source, run, call string) (Session, error) {
	if !validKey(run) || !validKey(call) || !c.options.Conversations {
		return Session{}, ErrDenied
	}
	return c.reserveAttempt(ctx, src, "review:"+run+":"+call, reservation{group: run})
}

func validKey(v string) bool { return len(v) > 0 && len(v) <= 256 && utf8.ValidString(v) }

type reservation struct {
	failure       *Condition
	parent        Session
	group         string
	desktop       bool
	callbackStart bool
}

func (c Checkout) reserveAttempt(ctx context.Context, src event.Source, dispatch string, plan reservation) (Session, error) {
	failure, parent, group := plan.failure, plan.parent, plan.group
	if (!src.IsLive() && !(plan.desktop && src == desktopSource())) || c.generation == 0 || !c.options.Capture {
		return Session{}, ErrDenied
	}
	// A startup replay can have a full-length native key plus the hook
	// prefix. Keep the normal limit for new allocations.
	validDispatch := validKey(dispatch)
	if !validDispatch && !plan.callbackStart || failure != nil && (!failure.Valid() || !utf8.ValidString(failure.Expected)) {
		return Session{}, event.ErrInvalid
	}
	key := c.dispatchKey(src, dispatch)
	s := Session{parent: c, source: src}
	if plan.desktop {
		key = c.desktopKey()
	}
	access := c.access
	if parent.id != 0 {
		access = parent.access
	}
	err := access(ctx, func(tx *sql.Tx) error {
		var task, previous int64
		if parent.id != 0 {
			err := tx.QueryRowContext(ctx, "SELECT task,attempt FROM attempts WHERE session=? AND declined=0 AND disputed=0", parent.id).Scan(&task, &previous)
			if err != nil {
				return available(err)
			}
		}
		// A pending receiver cannot become a fresh root via a second
		// capture hook while Continue is undecided or declined.
		var held bool
		if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM first_requests f JOIN attempts a ON a.session=f.session WHERE f.dispatch=? AND a.dispatch<>f.dispatch)`, key).Scan(&held); err != nil {
			return err
		}
		if held {
			return ErrDenied
		}
		var original, prev int64
		var lineage []byte
		var disputed bool
		err := tx.QueryRowContext(ctx, `SELECT a.session,a.task,a.parent,t.lineage,a.disputed FROM attempts a JOIN tasks t ON t.id=a.task WHERE a.dispatch=?`, key).Scan(&s.id, &original, &prev, &lineage, &disputed)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		// A startup callback supplies no parent claim. Reuse the lineage
		// assigned by Continue or the existing root with a prefixed long key.
		if plan.callbackStart && s.id != 0 && !disputed && (prev != 0 || !validDispatch) {
			var replay bool
			err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM attempts a
 JOIN sessions s ON s.id=a.session JOIN session_grants g ON g.session=s.id
 WHERE a.session=? AND a.declined=0
 AND s.client=? AND s.checkout=? AND s.revision=? AND g.generation=?
 AND s.source='live' AND s.version=1 AND NOT EXISTS(SELECT 1 FROM forgotten WHERE id=s.id)
 AND ((a.parent<>0 AND EXISTS(SELECT 1 FROM handoff_launches l
       WHERE l.session=a.session AND l.task=a.task AND l.decided=1 AND l.client=s.client))
   OR (a.parent=0 AND a.dispatch=? AND EXISTS(SELECT 1 FROM first_requests f
       WHERE f.session=a.session AND f.dispatch=a.dispatch))))`,
				s.id, src.Client, c.checkout, c.identity.Revision[:], c.generation, key).Scan(&replay)
			if err != nil {
				return err
			}
			if replay {
				return c.revalidate(ctx)
			}
		}
		if !validDispatch {
			return event.ErrInvalid
		}
		if disputed {
			return ErrConflict
		}
		var base baseline
		if parent.id == 0 {
			lineageKey := key
			if group != "" {
				lineageKey = c.rule("review-group-v1", strconv.FormatInt(c.generation, 10), group)
			}
			base, err = c.baseline(ctx, lineageKey, failure)
			if err != nil {
				return err
			}
		}
		if s.id != 0 {
			if prev != previous || (task != 0 && original != task) || (task == 0 && !bytes.Equal(lineage, base.lineage)) {
				if _, err = tx.ExecContext(ctx, "UPDATE attempts SET disputed=1 WHERE session=?", s.id); err != nil {
					return err
				}
				return ErrConflict
			}
			if plan.desktop && src == event.Live("codex-desktop") {
				var unused bool
				if err := tx.QueryRowContext(ctx, "SELECT original IS NULL FROM desktop_links WHERE session=?", s.id).Scan(&unused); err != nil {
					return available(err)
				}
				if unused {
					if err := c.checkDesktopBaseline(ctx); err != nil {
						return err
					}
				}
			}
			return c.revalidate(ctx)
		}
		if plan.desktop {
			if err := c.checkDesktopBaseline(ctx); err != nil {
				return err
			}
		}
		if task == 0 {
			if _, err := tx.ExecContext(ctx, `INSERT INTO tasks(id,checkout,lineage,base,rule,before) VALUES (?,?,?,?,?,?) ON CONFLICT(lineage) DO NOTHING`,
				alias(), c.checkout, base.lineage, c.identity.Revision[:], base.rule, base.before); err != nil {
				return err
			}
			if err := tx.QueryRowContext(ctx, "SELECT id FROM tasks WHERE checkout=? AND lineage=?", c.checkout, base.lineage).Scan(&task); err != nil {
				return err
			}
		}
		s.id = alias()
		if err = s.insertAttempt(ctx, tx, key, task, previous); err != nil {
			return err
		}
		if plan.desktop {
			if _, err := tx.ExecContext(ctx, "INSERT INTO desktop_probes(session) VALUES (?)", s.id); err != nil {
				return err
			}
			if src == event.Live("codex-desktop") {
				if _, err := tx.ExecContext(ctx, "INSERT INTO desktop_links(session) VALUES(?)", s.id); err != nil {
					return err
				}
				if err := trim(ctx, tx, c.registry.limit, s.id); err != nil {
					return err
				}
			}
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return Session{}, err
	}
	return s, nil
}

func (s Session) Decline(ctx context.Context) error {
	if !s.source.IsLive() {
		return ErrDenied
	}
	return s.access(ctx, func(tx *sql.Tx) error {
		var id int64
		err := tx.QueryRowContext(ctx, `UPDATE attempts SET declined=1 WHERE session=? AND parent<>0 AND disputed=0
   AND NOT EXISTS (SELECT 1 FROM observations WHERE session=?) RETURNING session`, s.id, s.id).Scan(&id)
		return available(err)
	})
}

func (c Checkout) dispatchKey(src event.Source, dispatch string) []byte {
	return c.rule("live-dispatch-v1", strconv.FormatInt(c.generation, 10), src.Client, dispatch)
}

func (s *Session) insertAttempt(ctx context.Context, tx *sql.Tx, key []byte, task, previous int64) error {
	var err error
	// Version 2 enrollments can stage after an upgrade. Older writers must
	// refuse this registry before any new producer can be observed.
	if _, err = tx.ExecContext(ctx, "PRAGMA user_version=3"); err != nil {
		return err
	}
	if err = s.create(ctx, tx); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "INSERT INTO stream_keys VALUES (?,0,?)", s.id, key); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO attempts(session,task,attempt,parent,dispatch) VALUES(?,?,?,?,?)`, s.id, task, alias(), previous, key); err != nil {
		return err
	}
	return nil
}
