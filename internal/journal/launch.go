package journal

import (
	"bytes"
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"

	"github.com/JFusco/project-lore/internal/event"
)

// Launch selects one task for a private, operator-controlled root. The
// launcher must isolate the settings from other clients and delegated work.
type Launch struct {
	Task, Generation int64
	Client           string
}

func (c Checkout) PrepareHandoff(ctx context.Context, l Launch) (string, error) {
	if !c.handoffEnabled() || !handoffClient(l.Client) {
		return "", ErrDenied
	}
	var raw [32]byte
	rand.Read(raw[:])
	token := hex.EncodeToString(raw[:])
	var duplicate bool
	err := c.access(ctx, func(tx *sql.Tx) error {
		h, err := c.preview(ctx, tx, l.Task)
		if err != nil {
			return err
		}
		if h.Generation != l.Generation || h.Source == l.Client || h.State == "consumed" {
			return ErrDenied
		}
		var parent int64
		err = tx.QueryRowContext(ctx, `SELECT attempt FROM attempts a JOIN checkpoints k ON k.session=a.session
 WHERE k.task=? AND k.generation=?`, l.Task, l.Generation).Scan(&parent)
		if err != nil {
			return available(err)
		}
		// Reserve lineage even if this launch never receives a callback.
		s := Session{id: alias(), parent: c, source: event.Live(l.Client)}
		key := c.rule("launch-v1", l.Client, token)
		res, err := tx.ExecContext(ctx, `INSERT INTO handoff_launches(task,generation,client,binding,session)
 VALUES(?,?,?,?,?) ON CONFLICT DO NOTHING`, l.Task, l.Generation, l.Client, key, s.id)
		if err != nil {
			return err
		}
		n, err := res.RowsAffected()
		if err != nil {
			return err
		}
		if n == 0 {
			// No reservation to roll back. Keep any drift preview observed.
			duplicate = true
			return nil
		}
		if n != 1 {
			return ErrStale
		}
		if err = s.insertAttempt(ctx, tx, key, l.Task, parent); err != nil {
			return fmt.Errorf("reserve receiver: %w", err)
		}
		if err = c.checkHandoff(ctx, tx); err != nil || c.registry.now().UnixMilli() >= h.Expires {
			return ErrStale
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	if duplicate {
		return "", ErrStale
	}
	return token, nil
}

// Deliver checks the selected generation on every start, resume, compaction
// and prompt. A missed hook is never evidence that the model saw an offer.
func (c Checkout) Deliver(ctx context.Context, client, token, native string, start bool) (string, error) {
	if !c.handoffEnabled() || !handoffClient(client) || len(token) != 64 || !validKey(native) {
		return "", ErrDenied
	}
	key := c.dispatchKey(event.Live(client), "hook:"+native)
	binding := c.rule("launch-v1", client, token)
	var msg string
	err := c.access(ctx, func(tx *sql.Tx) error {
		var task, generation int64
		var receiver []byte
		var delivered string
		err := tx.QueryRowContext(ctx, `SELECT l.task,l.generation,l.receiver,l.delivered FROM handoff_launches l
 JOIN sessions s ON s.id=l.session AND s.client=l.client JOIN session_grants g ON g.session=s.id
 WHERE l.client=? AND l.binding=? AND s.checkout=? AND s.revision=? AND g.generation=?
 AND s.source='live' AND s.version=1 AND NOT EXISTS(SELECT 1 FROM forgotten WHERE id=s.id)`,
			client, binding, c.checkout, c.identity.Revision[:], c.generation).Scan(&task, &generation, &receiver, &delivered)
		if err != nil {
			return available(err)
		}
		if receiver == nil && !start || receiver != nil && !bytes.Equal(key, receiver) {
			return ErrDenied
		}
		h, err := c.preview(ctx, tx, task)
		if err != nil {
			return err
		}
		// A newer selection cannot silently transfer to an existing conversation.
		if h.Generation != generation || h.Source == client {
			if delivered == "" {
				return ErrDenied
			}
			h.State = "recovery"
		}
		if h.State == "consumed" || h.State == delivered || delivered == "recovery" {
			return nil
		}
		// An accepted receiver now owns this dispatch. It can still
		// receive the one stale-generation warning on its own binding.
		res, err := tx.ExecContext(ctx, `UPDATE handoff_launches SET receiver=?,delivered=? WHERE binding=?
 AND NOT EXISTS(SELECT 1 FROM attempts WHERE dispatch=? AND session<>handoff_launches.session)`, key, h.State, binding, key)
		if err != nil {
			return err
		}
		if n, err := res.RowsAffected(); err != nil || n != 1 {
			return ErrDenied
		}
		msg = fmt.Sprintf("Lore recovery. Task %d. Work changed or remains unresolved. Discard earlier suggestions. Reconcile without retrying. No action authorized.", task)
		if h.State == "offer" {
			msg = "Lore handoff data only. No action authorized. Wait for explicit operator Continue. Never repeat a write.\n" + h.Summary()
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return msg, nil
}

// DecideHandoff records the receiving attempt atomically with the decision.
// The operator is the authority. No prompt or hook can call this via MCP.
// Even an accepted handoff never executes the sender's next suggestion.
func (c Checkout) DecideHandoff(ctx context.Context, l Launch, accept bool) (Session, error) {
	if !c.handoffEnabled() || !handoffClient(l.Client) {
		return Session{}, ErrDenied
	}
	s := Session{parent: c, source: event.Live(l.Client)}
	err := c.access(ctx, func(tx *sql.Tx) error {
		var key []byte
		var delivered string
		// A manually prepared launch has no first-request row. On an
		// automatic route, reserving the reply does not prove delivery.
		var witnessed bool
		err := tx.QueryRowContext(ctx, `SELECT l.session,l.receiver,l.delivered,
 (f.session IS NULL OR (f.state='offer' AND f.dispatch=l.receiver AND f.confirmed=1))
 FROM handoff_launches l LEFT JOIN first_requests f ON f.session=l.session
 JOIN attempts a ON a.session=l.session AND a.task=l.task AND a.dispatch=l.binding
 AND a.turn=0 AND a.declined=0 AND a.disputed=0 AND l.decided=0
 WHERE l.task=? AND l.generation=? AND l.client=? AND l.receiver IS NOT NULL
 AND NOT EXISTS(SELECT 1 FROM attempts WHERE dispatch=l.receiver)`, l.Task, l.Generation, l.Client).Scan(&s.id, &key, &delivered, &witnessed)
		if err != nil {
			return available(err)
		}
		h, err := c.preview(ctx, tx, l.Task)
		if err != nil {
			return err
		}
		if h.Generation != l.Generation || h.Source == l.Client || h.State == "consumed" ||
			accept && (!witnessed || h.State != "offer" || delivered != "offer") {
			return ErrDenied
		}
		if _, err = tx.ExecContext(ctx, "UPDATE handoff_launches SET decided=1 WHERE session=?", s.id); err != nil {
			return err
		}
		if accept {
			if _, err = tx.ExecContext(ctx, "UPDATE attempts SET dispatch=? WHERE session=?", key, s.id); err != nil {
				return err
			}
			if _, err = tx.ExecContext(ctx, "UPDATE stream_keys SET fingerprint=? WHERE session=? AND alias=0", key, s.id); err != nil {
				return err
			}
		} else {
			if _, err = tx.ExecContext(ctx, "UPDATE attempts SET declined=1 WHERE session=?", s.id); err != nil {
				return err
			}
		}
		if _, err = tx.ExecContext(ctx, "UPDATE handoff_heads SET consumed=1 WHERE task=?", l.Task); err != nil {
			return err
		}
		if err = c.checkHandoff(ctx, tx); err != nil || c.registry.now().UnixMilli() >= h.Expires {
			return ErrStale
		}
		return nil
	})
	if err != nil {
		return Session{}, err
	}
	return s, nil
}
