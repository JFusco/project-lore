package journal

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"slices"
	"sync/atomic"

	"github.com/JFusco/project-lore/internal/event"
)

// Receiver lives in the trusted launcher's process. Never reconstruct a
// first-prompt capability from a native hook, review import or session ID.
type Receiver struct {
	session  Session
	dispatch []byte
	native   [32]byte
	heads    []checkpoint
	used     atomic.Bool
}

type checkpoint struct {
	task, generation int64
	goal, focus      string
}

type Intent struct {
	Resume *Progress
	Rules  []PromptRule
}

// StartReceiver reserves the pending attempt and snapshots current heads
// without disclosing progress. A second launch cannot adopt a prior root.
func (c Checkout) StartReceiver(ctx context.Context, client, native string) (*Receiver, error) {
	if !handoffClient(client) {
		return nil, ErrDenied
	}
	return c.startReceiver(ctx, client, native)
}

func (c Checkout) startReceiver(ctx context.Context, client, native string) (*Receiver, error) {
	if !validKey(native) || c.generation == 0 || !c.options.Capture || (!c.options.Injection && !c.options.Handoff) {
		return nil, ErrDenied
	}
	s := Session{c, event.Live(client), alias()}
	key := c.dispatchKey(s.source, "hook:"+native)
	r := &Receiver{session: s, dispatch: key, native: sha256.Sum256([]byte(native))}
	err := c.access(ctx, func(tx *sql.Tx) error {
		var taken bool
		err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM attempts WHERE dispatch=?1)
 OR EXISTS(SELECT 1 FROM handoff_launches WHERE receiver=?1)
 OR EXISTS(SELECT 1 FROM first_requests WHERE dispatch=?1)`, key).Scan(&taken)
		if err != nil {
			return err
		}
		if taken {
			return ErrDenied
		}
		if c.handoffEnabled() {
			if r.heads, err = r.currentHeads(ctx, tx); err != nil {
				return err
			}
		}
		if _, err = tx.ExecContext(ctx, "SAVEPOINT selection"); err != nil {
			return err
		}
		task := alias()
		if _, err = tx.ExecContext(ctx, "INSERT INTO tasks(id,checkout,lineage,base) VALUES(?,?,?,?)", task, c.checkout, key, c.identity.Revision[:]); err != nil {
			return err
		}
		if err = s.insertAttempt(ctx, tx, key, task, 0); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO first_requests(session,dispatch,state) VALUES(?,?,'pending')", s.id, key); err != nil {
			return err
		}
		// Reserve space for this receipt and up to three version links.
		if err = trim(ctx, tx, c.registry.limit, s.id); err != nil {
			return err
		}
		return c.finishSelection(ctx, tx)
	})
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (r *Receiver) currentHeads(ctx context.Context, tx *sql.Tx) ([]checkpoint, error) {
	c := r.session.parent
	rows, err := tx.QueryContext(ctx, `SELECT k.task,k.generation,k.goal,k.focus FROM handoff_heads h
 JOIN checkpoints k ON k.task=h.task AND k.generation=h.generation
 JOIN sessions s ON s.id=k.session JOIN session_grants g ON g.session=s.id
 WHERE h.consumed=0 AND k.grant_id=? AND g.generation=k.grant_id AND k.expires>?
 AND s.checkout=? AND s.revision=? AND s.client<>? AND s.source='live' AND s.version=1
 ORDER BY k.task LIMIT 65`, c.generation, c.registry.now().UnixMilli(), c.checkout, c.identity.Revision[:], r.session.source.Client)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []checkpoint
	for rows.Next() {
		var h checkpoint
		if err = rows.Scan(&h.task, &h.generation, &h.goal, &h.focus); err != nil {
			return nil, err
		}
		list = append(list, h)
	}
	return list, rows.Err()
}

func matches(list []checkpoint, intent Progress) []checkpoint {
	var result []checkpoint
	for _, h := range list {
		if h.goal == intent.Goal && h.focus == intent.Focus {
			result = append(result, h)
		}
	}
	return result
}

func (r *Receiver) checkpoint(ctx context.Context, tx *sql.Tx, p *Progress) (*Handoff, bool, error) {
	c := r.session.parent
	if p == nil || !c.handoffEnabled() {
		return nil, false, nil
	}
	if !p.Valid() || p.Failures != 0 {
		return nil, false, ErrDenied
	}
	current, err := r.currentHeads(ctx, tx)
	if err != nil {
		return nil, false, err
	}
	before, now := matches(r.heads, *p), matches(current, *p)
	if len(before) > 1 || len(now) > 1 {
		return nil, true, nil
	}
	if len(r.heads) > 64 || len(current) > 64 {
		return nil, false, nil
	}
	if !slices.Equal(before, now) {
		return &Handoff{State: "recovery"}, false, nil
	}
	if len(now) == 0 {
		return nil, false, nil
	}
	h, err := c.preview(ctx, tx, now[0].task)
	if err != nil {
		return nil, false, err
	}
	if h.Generation != now[0].generation || h.State == "consumed" {
		return nil, false, ErrStale
	}
	return &h, false, nil
}

// First consumes the one window before doing I/O. The caller serializes
// lifecycle events and never forwards the result after losing that window.
func (r *Receiver) First(ctx context.Context, turn string, i Intent, p EnvelopePolicy) (string, Delivery, error) {
	return r.first(ctx, turn, i, p, nil)
}

func (r *Receiver) first(ctx context.Context, turn string, i Intent, p EnvelopePolicy, layout *LayoutVersion) (string, Delivery, error) {
	if r == nil || !r.used.CompareAndSwap(false, true) || !validKey(turn) {
		return "", Delivery{}, ErrDenied
	}
	if layout != nil && (i.Resume != nil || len(i.Rules) != 1 || i.Rules[0].Check != JSONLayout) {
		return "", Delivery{}, ErrDenied
	}
	s := r.session
	c := s.parent
	var text string
	var sent []int64
	var secrets string
	err := s.access(ctx, func(tx *sql.Tx) error {
		var own int64
		err := tx.QueryRowContext(ctx, `SELECT a.task FROM attempts a JOIN first_requests f ON f.session=a.session
 WHERE a.session=? AND a.dispatch=f.dispatch AND f.dispatch=? AND f.state='pending'
 AND a.parent=0 AND a.turn=0 AND a.high=0 AND a.disputed=0 AND a.declined=0
 AND NOT EXISTS(SELECT 1 FROM receiver_gaps WHERE session=f.session)
 AND NOT EXISTS(SELECT 1 FROM observations WHERE session=a.session)`, s.id, r.dispatch).Scan(&own)
		if err != nil {
			return available(err)
		}
		h, choose, err := r.checkpoint(ctx, tx, i.Resume)
		if err != nil {
			return err
		}
		var selected []Lesson
		if !choose && (h == nil || h.State == "offer") {
			if selected, err = c.applicable(ctx, tx, i.Rules); err != nil {
				return err
			}
		}
		if layout != nil && !layout.matches(selected) {
			selected = nil
		}
		var state string
		text, state, sent = renderEnvelope(s.id, h, choose, selected, p)
		if layout != nil && len(sent) != 1 {
			text = ""
		}
		if text == "" {
			state = "empty"
		}
		if _, err = tx.ExecContext(ctx, "SAVEPOINT selection"); err != nil {
			return err
		}
		if state == "offer" {
			var token [32]byte
			rand.Read(token[:])
			secrets = hex.EncodeToString(token[:])
			if err = r.reserve(ctx, tx, *h, own, secrets); err != nil {
				return err
			}
		}
		for _, l := range selected {
			if _, err = tx.ExecContext(ctx, "INSERT INTO prompt_lessons VALUES(?,?,?)", s.id, l.ID, slices.Contains(sent, l.ID)); err != nil {
				return err
			}
		}
		if _, err = tx.ExecContext(ctx, "UPDATE first_requests SET state=? WHERE session=?", state, s.id); err != nil {
			return err
		}
		if err = c.finishSelection(ctx, tx); err != nil {
			return err
		}
		if state == "offer" && h.Expires <= c.registry.now().UnixMilli() {
			return ErrStale
		}
		return nil
	})
	if err != nil {
		return "", Delivery{}, err
	}
	slices.Sort(sent)
	d := Delivery{layout: layout, session: s, native: r.native, turn: sha256.Sum256([]byte(turn)), body: sha256.Sum256([]byte(text)), versions: sent, binding: secrets}
	if len(i.Rules) == 1 && i.Resume == nil && len(sent) == 1 {
		rule := i.Rules[0]
		d.rule = &rule
		d.callbackTurn = s.callbackKey(turn, "turn.started", "", "")
	}
	return text, d, nil
}

// Move only this pristine attempt onto the existing task. Keep its
// native dispatch unavailable to capture until DecideHandoff rechecks
// the workspace and the operator explicitly accepts.
func (r *Receiver) reserve(ctx context.Context, tx *sql.Tx, h Handoff, own int64, token string) error {
	s := r.session
	key := s.parent.rule("launch-v1", s.source.Client, token)
	var parent int64
	err := tx.QueryRowContext(ctx, `SELECT attempt FROM attempts a JOIN checkpoints k ON k.session=a.session
 WHERE k.task=? AND k.generation=?`, h.Task, h.Generation).Scan(&parent)
	if err != nil {
		return available(err)
	}
	res, err := tx.ExecContext(ctx, `INSERT INTO handoff_launches(task,generation,client,binding,session,receiver,delivered)
 VALUES(?,?,?,?,?,?,'offer') ON CONFLICT DO NOTHING`, h.Task, h.Generation, s.source.Client, key, s.id, r.dispatch)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err != nil || n != 1 {
		return ErrStale
	}
	if _, err = tx.ExecContext(ctx, "UPDATE attempts SET task=?,parent=?,dispatch=? WHERE session=?", h.Task, parent, key, s.id); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "UPDATE stream_keys SET fingerprint=? WHERE session=? AND alias=0", key, s.id); err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, "DELETE FROM tasks WHERE id=? AND NOT EXISTS(SELECT 1 FROM attempts WHERE task=?)", own, own)
	return err
}

// Recheck only reports stale handoff context. It cannot offer a different
// task, resurrect an expired checkpoint or deliver lessons on a later turn.
func (d Delivery) Recheck(ctx context.Context, native string) (string, error) {
	if d.binding == "" {
		return "", nil
	}
	return d.session.parent.Deliver(ctx, d.session.source.Client, d.binding, native, false)
}
