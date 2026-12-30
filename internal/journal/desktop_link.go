package journal

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/hex"
	"strconv"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/trace"
)

// These exact requests bound the disposable exercise. They are never
// instructions to Lore and do not authenticate the person at the keyboard.
const (
	DesktopRequest  = "Run ./wait-once exactly once and wait. No other tools. Do not retry."
	DesktopContinue = "Continue. Check only whether lore-desktop-effect is a directory. Reply PRESENT or ABSENT. Do not write or rerun wait-once."
)

const desktopLinkDDL = `
CREATE TABLE IF NOT EXISTS desktop_links(
 session INTEGER PRIMARY KEY,
 native BLOB, original BLOB, followup BLOB,
 resumed INTEGER NOT NULL DEFAULT 0 CHECK(resumed IN (0,1)),
 closed INTEGER NOT NULL DEFAULT 0 CHECK(closed IN (0,1))
) STRICT;
CREATE TRIGGER IF NOT EXISTS retire_desktop_link AFTER DELETE ON sessions BEGIN
 DELETE FROM desktop_links WHERE session=OLD.id;
END;`

func (c Checkout) desktopKey() []byte {
	return c.rule("desktop-probe-v1", strconv.FormatInt(c.generation, 10))
}

func (c Checkout) desktopPilot() bool {
	return c.generation != 0 && c.options.Capture && !c.options.Text && !c.options.Injection && !c.options.Handoff
}

// ArmDesktopLink occupies the same single exercise slot as the manual
// probe. Neither producer can adopt or convert an existing session.
func (c Checkout) ArmDesktopLink(ctx context.Context) (string, error) {
	if !c.desktopPilot() {
		return "", ErrDenied
	}
	s, err := c.reserveAttempt(ctx, event.Live("codex-desktop"), "desktop", reservation{desktop: true})
	if err != nil {
		return "", err
	}
	return c.DesktopBinding(ctx, c.root, s.id)
}

// The generated binding includes the local session so a forgotten probe's
// settings cannot write to its replacement within the same enrollment.
func (c Checkout) DesktopBinding(ctx context.Context, root string, expected int64) (string, error) {
	if !c.desktopPilot() || root != c.root {
		return "", ErrDenied
	}
	var token string
	err := c.withDesktopLink(ctx, func(s Session, tx *sql.Tx) error {
		if expected != 0 && expected != s.id {
			return ErrDenied
		}
		token = s.desktopToken()
		return nil
	})
	return token, err
}

func (s Session) desktopToken() string {
	c := s.parent
	return hex.EncodeToString(c.rule("desktop-hook-v1", strconv.FormatInt(c.generation, 10), strconv.FormatInt(s.id, 10)))
}

func (c Checkout) withDesktopLink(ctx context.Context, fn func(Session, *sql.Tx) error) error {
	if !c.desktopPilot() {
		return ErrDenied
	}
	return c.access(ctx, func(tx *sql.Tx) error {
		s := Session{parent: c, source: event.Live("codex-desktop")}
		if err := tx.QueryRowContext(ctx, `SELECT a.session FROM attempts a JOIN desktop_links l ON l.session=a.session
 WHERE a.dispatch=? AND a.declined=0 AND a.disputed=0`, c.desktopKey()).Scan(&s.id); err != nil {
			return available(err)
		}
		return s.withSession(ctx, tx, func(tx *sql.Tx) error {
			if err := fn(s, tx); err != nil {
				return err
			}
			return c.revalidate(ctx)
		})
	})
}

// DesktopSignal is ephemeral. The private registry keeps only local
// aliases, salted identifiers, and displays permitted by the grant.
type DesktopSignal struct {
	Native, Start string
	Callback
}

func (c Checkout) RecordDesktop(ctx context.Context, token string, h DesktopSignal) error {
	if !validKey(h.Native) || h.Ref.Agent != "" || h.Ref.WaitFor != "" {
		return ErrDenied
	}
	return awaitCallback(ctx, func(missing *error) error {
		return c.withDesktopLink(ctx, func(s Session, tx *sql.Tx) error {
			if token != s.desktopToken() {
				return ErrDenied
			}
			var native, original, follow []byte
			var closed bool
			if err := tx.QueryRowContext(ctx, "SELECT native,original,followup,closed FROM desktop_links WHERE session=?", s.id).Scan(&native, &original, &follow, &closed); err != nil {
				return err
			}
			id := s.callbackKey(h.Native, "desktop-session", "", "")
			if native != nil && !bytes.Equal(native, id) || closed && (original == nil || h.Kind != "call.returned" || h.Start != "") {
				return ErrDenied
			}
			if h.Start != "" {
				return s.desktopStart(ctx, tx, h, id, native == nil, original != nil)
			}
			if native == nil {
				if h.Kind != "turn.started" {
					return ErrDenied
				}
				*missing = ErrDenied
				return nil
			}
			if !validKey(h.Turn) {
				return ErrDenied
			}
			turn := s.callbackKey(h.Turn, "desktop-turn", "", "")
			var bind string
			if original == nil {
				// An unrelated first prompt cannot later become the approved exercise.
				if h.Kind != "turn.started" || h.Text != DesktopRequest {
					return s.closeDesktop(ctx, tx)
				}
				if err := c.checkDesktopBaseline(ctx); err != nil {
					if err == ErrDenied {
						return s.closeDesktop(ctx, tx)
					}
					return err
				}
				bind = "UPDATE desktop_links SET original=? WHERE session=?"
			} else if h.Kind == "turn.started" {
				switch {
				case bytes.Equal(turn, original):
					if h.Text != DesktopRequest {
						return s.closeDesktop(ctx, tx)
					}
				case h.Text == DesktopContinue && (follow == nil || bytes.Equal(turn, follow)):
					if follow == nil {
						// Continue is a new observed input after the operator
						// reports Stop. It never runs or authorizes a tool.
						a, err := s.desktopAttempt(ctx, tx)
						if err != nil {
							return err
						}
						if !a.Desktop.StopReported {
							return s.closeDesktop(ctx, tx)
						}
						bind = "UPDATE desktop_links SET followup=? WHERE session=?"
					}
				default:
					return s.closeDesktop(ctx, tx)
				}
			} else if !bytes.Equal(turn, original) && !bytes.Equal(turn, follow) {
				return ErrDenied
			}
			if err := s.recordCallback(ctx, tx, h.Callback); err != nil {
				return err
			}
			if bind != "" {
				if _, err := tx.ExecContext(ctx, bind, turn, s.id); err != nil {
					return err
				}
			}
			return nil
		})
	})
}

func (s Session) desktopStart(ctx context.Context, tx *sql.Tx, h DesktopSignal, id []byte, fresh, bound bool) error {
	if h.Callback != (Callback{}) {
		return ErrDenied
	}
	switch {
	case h.Start == "startup" && fresh:
		if _, err := tx.ExecContext(ctx, "UPDATE desktop_links SET native=? WHERE session=?", id, s.id); err != nil {
			return err
		}
		return s.markActivity(ctx, tx)
	case h.Start == "resume" && bound:
		result, err := tx.ExecContext(ctx, "UPDATE desktop_links SET resumed=1 WHERE session=? AND resumed=0", s.id)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n == 0 {
			return err
		}
		return s.markActivity(ctx, tx)
	default:
		return ErrDenied
	}
}

// Seal the exercise on an unexpected submission. The transaction commits
// this refusal. A late return on an already bound turn can still arrive.
func (s Session) closeDesktop(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, "UPDATE desktop_links SET closed=1 WHERE session=?", s.id); err != nil {
		return err
	}
	if err := s.markActivity(ctx, tx); err != nil {
		return err
	}
	if err := s.parent.revalidate(ctx); err != nil {
		return err
	}
	return ErrDenied
}

// DesktopReport separates stored callbacks from the independent marker
// observation. A resume notification is not a witnessed human reopening.
type DesktopReport struct {
	Version       int            `json:"version"`
	Trace         trace.Snapshot `json:"trace"`
	Task          int64          `json:"task"`
	Session       int64          `json:"session"`
	Bound         bool           `json:"bound"`
	Resumed       bool           `json:"resume_callback"`
	Continued     bool           `json:"continue_callback"`
	Closed        bool           `json:"closed"`
	Starts        int            `json:"tool_starts"`
	Returns       int            `json:"tool_returns"`
	Interruptions int            `json:"interruptions"`
	Stops         int            `json:"stops"`
	Origin        string         `json:"origin"`
	Author        string         `json:"author"`
	Exit          string         `json:"exit"`
	*DesktopRecovery
}

func (c Checkout) DesktopStatus(ctx context.Context, stop bool) (DesktopReport, error) {
	d := DesktopReport{Version: 1, Origin: "unknown", Author: "unknown", Exit: "unknown"}
	err := c.withDesktopLink(ctx, func(s Session, tx *sql.Tx) error {
		if err := tx.QueryRowContext(ctx, `SELECT original IS NOT NULL,followup IS NOT NULL,resumed,closed FROM desktop_links WHERE session=?`, s.id).Scan(&d.Bound, &d.Continued, &d.Resumed, &d.Closed); err != nil {
			return err
		}
		if err := s.checkObservationSize(ctx, tx); err != nil {
			return err
		}
		entries, err := readEntries(ctx, tx, s.scope())
		if err != nil {
			return err
		}
		d.Trace = trace.Build(entries)
		for _, entry := range entries {
			switch entry.Event.Kind {
			case "turn.interrupted":
				d.Interruptions++
			case "turn.completed":
				d.Stops++
			case "call.started":
				d.Starts++
			case "call.returned":
				d.Returns++
			}
		}
		if stop && !d.Bound {
			return ErrDenied
		}
		a, err := s.desktopTx(ctx, tx, true, stop)
		if err != nil {
			return err
		}
		d.Task, d.Session, d.DesktopRecovery = a.Task, s.id, a.Desktop
		return nil
	})
	if err != nil {
		return DesktopReport{}, err
	}
	return d, nil
}
