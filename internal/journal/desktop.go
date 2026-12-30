package journal

import (
	"context"
	"database/sql"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/project"
)

const desktopDDL = `
CREATE TABLE IF NOT EXISTS desktop_probes(
 session INTEGER PRIMARY KEY,
 checked INTEGER NOT NULL DEFAULT 0 CHECK(checked IN (0,1)),
 drift INTEGER NOT NULL DEFAULT 0 CHECK(drift IN (0,1) AND drift<=checked),
 disputed INTEGER NOT NULL DEFAULT 0 CHECK(disputed IN (0,1) AND disputed<=drift),
 stop_reported INTEGER NOT NULL DEFAULT 0 CHECK(stop_reported IN (0,1) AND stop_reported<=checked)
) STRICT;
CREATE TRIGGER IF NOT EXISTS retire_desktop_probe AFTER DELETE ON sessions BEGIN
 DELETE FROM desktop_probes WHERE session=OLD.id;
END;`

// An operator probe has no event producer. It cannot accept live callbacks,
// exchanges, handoffs or stream imports.
func desktopSource() event.Source {
	return event.Source{Client: "codex-desktop", Transport: "probe", Version: 1}
}

type DesktopRecovery struct {
	Checked      bool `json:"checked"`
	Drift        bool `json:"drift"`
	Disputed     bool `json:"disputed"`
	StopReported bool `json:"stop_reported"`
}

func (c Checkout) checkDesktopBaseline(ctx context.Context) error {
	present, _, err := project.DesktopMarker(ctx, c.root, c.identity)
	if err != nil {
		return err
	}
	if present {
		return ErrDenied
	}
	return nil
}

// ArmDesktop reserves one manual exercise per enrollment. Repeating arm
// returns the original IDs and never resets an existing observation.
func (c Checkout) ArmDesktop(ctx context.Context) (int64, *Attempt, error) {
	s, err := c.reserveAttempt(ctx, desktopSource(), "desktop", reservation{desktop: true})
	if err != nil {
		return 0, nil, err
	}
	a, err := s.desktop(ctx, false, false)
	if err != nil {
		return 0, nil, err
	}
	return s.id, a, nil
}

// RecoverDesktop checks the effect without executing or resuming work.
// The operator's Stop report is never a native interruption or exit receipt.
func (c Checkout) RecoverDesktop(ctx context.Context, id int64, stopReported bool) (*Attempt, error) {
	s := Session{parent: c, source: desktopSource(), id: id}
	return s.desktop(ctx, true, stopReported)
}

func (s Session) desktop(ctx context.Context, recoverMarker, stopReported bool) (*Attempt, error) {
	var result *Attempt
	err := s.withGrant(ctx, func(tx *sql.Tx) error {
		var err error
		result, err = s.desktopTx(ctx, tx, recoverMarker, stopReported)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s Session) desktopTx(ctx context.Context, tx *sql.Tx, recoverMarker, stopReported bool) (*Attempt, error) {
	c := s.parent
	a, err := s.desktopAttempt(ctx, tx)
	if err != nil {
		return nil, err
	}
	if recoverMarker {
		present, unexpected, err := project.DesktopMarker(ctx, c.root, c.identity)
		if err != nil {
			return nil, err
		}
		d := a.Desktop
		previous := *d
		d.Checked = true
		d.Disputed = d.Disputed || unexpected || (d.Drift && !present)
		d.Drift = d.Drift || present
		d.StopReported = d.StopReported || stopReported
		if *d != previous {
			if err := s.markActivity(ctx, tx); err != nil {
				return nil, err
			}
			if _, err := tx.ExecContext(ctx, "UPDATE desktop_probes SET checked=1,drift=?,disputed=?,stop_reported=? WHERE session=?", d.Drift, d.Disputed, d.StopReported, s.id); err != nil {
				return nil, err
			}
		}
	}
	return a, c.revalidate(ctx)
}

func (s Session) desktopAttempt(ctx context.Context, tx *sql.Tx) (*Attempt, error) {
	c := s.parent
	if c.generation == 0 || !c.options.Capture {
		return nil, ErrDenied
	}
	var d DesktopRecovery
	a := Attempt{Desktop: &d}
	err := tx.QueryRowContext(ctx, `SELECT t.id,a.attempt,p.checked,p.drift,p.disputed,p.stop_reported
 FROM desktop_probes p JOIN attempts a ON a.session=p.session JOIN tasks t ON t.id=a.task
 WHERE p.session=? AND t.checkout=? AND t.base=? AND a.disputed=0 AND a.declined=0`,
		s.id, c.checkout, c.identity.Revision[:]).Scan(&a.Task, &a.ID, &d.Checked, &d.Drift, &d.Disputed, &d.StopReported)
	if err != nil {
		return nil, available(err)
	}
	return &a, nil
}

// Status describes the observed marker, never the native turn or process.
func (d DesktopRecovery) Status() string {
	switch {
	case d.Disputed:
		return "Drift disputed"
	case d.Drift:
		return "Drift observed"
	case d.Checked:
		return "No change observed"
	default:
		return "Awaiting check"
	}
}
