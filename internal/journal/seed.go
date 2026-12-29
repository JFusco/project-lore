package journal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/JFusco/project-lore/internal/event"
	"github.com/JFusco/project-lore/internal/project"
)

// History has no observations, recovery image, delivery or evidence keys.
// A batch owns only the variants it added. Forgetting removes its cursor too.
const seedDDL = `
CREATE TABLE IF NOT EXISTS seed_jobs(
 id INTEGER PRIMARY KEY, checkout INTEGER NOT NULL, generation INTEGER NOT NULL,
 created INTEGER NOT NULL, source TEXT NOT NULL, selection BLOB NOT NULL, digest BLOB NOT NULL,
 summary BLOB NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS seed_records(
 id INTEGER PRIMARY KEY, batch INTEGER NOT NULL, identity BLOB NOT NULL,
 variant BLOB NOT NULL, dispatch BLOB NOT NULL, position INTEGER NOT NULL, body BLOB NOT NULL,
 UNIQUE(identity,variant)
) STRICT;
CREATE TRIGGER IF NOT EXISTS drop_seed_records AFTER DELETE ON seed_jobs BEGIN
 DELETE FROM seed_records WHERE batch=OLD.id;
END;
CREATE TRIGGER IF NOT EXISTS drop_seed_jobs AFTER DELETE ON grants BEGIN
 DELETE FROM seed_jobs WHERE checkout=OLD.checkout;
END;
CREATE TRIGGER IF NOT EXISTS replace_seed_grant AFTER INSERT ON enrollments BEGIN
 DELETE FROM seed_jobs WHERE checkout=NEW.checkout AND generation<>NEW.generation;
END;
CREATE TRIGGER IF NOT EXISTS revoke_seed_grant AFTER UPDATE OF generation ON enrollments
 WHEN OLD.generation<>NEW.generation BEGIN
 DELETE FROM seed_jobs WHERE checkout=OLD.checkout;
END;`

type SeedScope struct {
	Checkout string `json:"checkout"`
	Revision string `json:"revision"`
}

func HistoryScope(id project.Identity) SeedScope {
	key := sha256.Sum256(append(id.Repository[:], id.Checkout[:]...))
	return SeedScope{hex.EncodeToString(key[:]), hex.EncodeToString(id.Revision[:])}
}

// ValidSeedKey requires the canonical spelling produced by HistoryScope.
func ValidSeedKey(key string) bool {
	if len(key) != sha256.Size*2 {
		return false
	}
	raw, err := hex.DecodeString(key)
	return err == nil && hex.EncodeToString(raw) == key
}

type SeedSelection struct {
	SeedScope
	Source  string `json:"source"`
	Days    int    `json:"days"`
	Content bool   `json:"content"`
}

type SeedCounts struct {
	Eligible    int `json:"eligible"`
	Excluded    int `json:"excluded"`
	Unsupported int `json:"unsupported"`
	Oversized   int `json:"oversized"`
	Bytes       int `json:"bytes"`
}

type SeedBatch struct {
	SeedSelection
	SeedCounts
	ID     int64  `json:"id"`
	Until  int64  `json:"until"`
	Cursor int    `json:"cursor"`
	Added  int    `json:"added"`
	State  string `json:"state"`
}

// SeedRow contains only the selected visible fields. Native keys are
// transient. They must never become display values or raw database keys.
type SeedRow struct {
	Dispatch
	Native, Call   string
	Turn, At       int64
	Request, Reply SeedSide
}

type SeedSide struct{ Kind, Model, Text string }

type SeedInput struct {
	SeedCounts
	Digest [32]byte
	Rows   []SeedRow
}

// SeedReader receives the exact immutable selection after authorization.
// No source file is opened by a UI request or a background worker.
type SeedReader func(context.Context, SeedBatch) (SeedInput, error)

func (c Checkout) authorizeSeed(ctx context.Context, b SeedBatch) error {
	if c.generation == 0 || !c.options.Capture || b.Content && !c.options.Conversations ||
		b.Checkout != HistoryScope(c.identity).Checkout || b.Days < 1 || b.Days > 30 {
		return ErrDenied
	}
	switch b.Source {
	case "codex-cli", "claude-code", "other-cli", "review-plan", "review-implementation", "codex-desktop":
	default:
		return ErrDenied
	}
	if !ValidSeedKey(b.Revision) {
		return ErrDenied
	}
	return c.access(ctx, func(*sql.Tx) error { return nil })
}

var ErrSeed = errors.New("invalid or changed history selection")

func (c Checkout) PreviewSeed(ctx context.Context, sel SeedSelection, path string, read SeedReader) (SeedBatch, error) {
	b := SeedBatch{SeedSelection: sel, ID: alias(), Until: c.registry.now().UnixMilli(), State: "preview"}
	if err := c.authorizeSeed(ctx, b); err != nil {
		return SeedBatch{}, err
	}
	input, err := read(ctx, b)
	if err != nil {
		return SeedBatch{}, err
	}
	b.SeedCounts = input.SeedCounts
	b.Eligible = len(input.Rows)
	body, err := json.Marshal(b)
	if err != nil {
		return SeedBatch{}, err
	}
	err = c.access(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, `INSERT INTO seed_jobs SELECT ?,?,?,?,?,?,?,?
 WHERE (SELECT count(*) FROM seed_jobs WHERE checkout=? AND source=?)<64`,
			b.ID, c.checkout, c.generation, b.Until, b.Source, c.rule("seed-path", path), input.Digest[:], body, c.checkout, b.Source)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n != 1 {
			return ErrLimit
		}
		return nil
	})
	return b, err
}

func (c Checkout) seedJob(ctx context.Context, tx *sql.Tx, id int64, path string) (SeedBatch, []byte, error) {
	var body, hash, selection []byte
	var b SeedBatch
	err := tx.QueryRowContext(ctx, `SELECT summary,digest,selection FROM seed_jobs
 WHERE id=? AND checkout=? AND generation=?`, id, c.checkout, c.generation).Scan(&body, &hash, &selection)
	if err != nil {
		return b, nil, available(err)
	}
	if !bytes.Equal(selection, c.rule("seed-path", path)) || json.Unmarshal(body, &b) != nil || b.ID != id {
		return b, nil, ErrDenied
	}
	return b, hash, nil
}

// ContinueSeed reopens only a confirmed selection. The prefix and cursor
// advance in one transaction. A canceled page can be retried as a unit.
func (c Checkout) ContinueSeed(ctx context.Context, id int64, path string, limit int, read SeedReader) (SeedBatch, error) {
	var b SeedBatch
	var hash []byte
	err := c.access(ctx, func(tx *sql.Tx) error {
		var err error
		b, hash, err = c.seedJob(ctx, tx, id, path)
		return err
	})
	if err != nil {
		return SeedBatch{}, err
	}
	if limit < 1 || limit > 64 {
		return SeedBatch{}, ErrSeed
	}
	if err = c.authorizeSeed(ctx, b); err != nil {
		return SeedBatch{}, err
	}
	if b.State == "complete" {
		return b, nil
	}
	in, err := read(ctx, b)
	if err != nil {
		return SeedBatch{}, err
	}
	if !bytes.Equal(hash, in.Digest[:]) || b.Eligible != len(in.Rows) {
		return SeedBatch{}, ErrSeed
	}
	err = c.access(ctx, func(tx *sql.Tx) error {
		current, digest, err := c.seedJob(ctx, tx, id, path)
		if err != nil {
			return err
		}
		if current != b || !bytes.Equal(hash, digest) {
			return ErrSeed
		}
		end := min(b.Eligible, b.Cursor+limit)
		for ; b.Cursor < end; b.Cursor++ {
			added, err := c.insertSeed(ctx, tx, b, in.Rows[b.Cursor])
			if err != nil {
				return fmt.Errorf("import record: %w", err)
			}
			b.Added += added
		}
		b.State = "paused"
		if b.Cursor == b.Eligible {
			b.State = "complete"
		}
		body, err := json.Marshal(b)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "UPDATE seed_jobs SET summary=? WHERE id=?", body, b.ID); err != nil {
			return err
		}
		if err = c.revalidate(ctx); err != nil {
			return err
		}
		if err = c.checkGrant(ctx, tx); err != nil {
			return fmt.Errorf("import grant: %w", err)
		}
		return nil
	})
	return b, err
}

func (c Checkout) ForgetSeed(ctx context.Context, id int64) error {
	return c.access(ctx, func(tx *sql.Tx) error {
		result, err := tx.ExecContext(ctx, "DELETE FROM seed_jobs WHERE id=? AND checkout=? AND generation=?", id, c.checkout, c.generation)
		if err != nil {
			return err
		}
		if n, err := result.RowsAffected(); err != nil || n != 1 {
			return ErrDenied
		}
		return nil
	})
}

type Imported struct {
	Copies []Imported `json:"copies,omitempty"`
	Exchange
	Batch    int64  `json:"batch"`
	Parent   string `json:"parent"`
	Revision string `json:"revision,omitempty"`
	At       int64  `json:"at"`
	Live     int64  `json:"live,omitempty"`
}

func (c Checkout) insertSeed(ctx context.Context, tx *sql.Tx, b SeedBatch, row SeedRow) (int, error) {
	if !row.Dispatch.valid() || !validKey(row.Native) || row.Turn < 1 || row.At > b.Until || row.At <= b.Until-int64(b.Days)*int64(24*time.Hour/time.Millisecond) {
		return 0, ErrSeed
	}
	position := row.Turn
	dispatch := "hook:" + row.Native
	if row.Call != "" {
		if row.Workflow != b.Source || !validKey(row.Call) {
			return 0, ErrSeed
		}
		position = 1
		dispatch = "review:" + row.Native + ":" + row.Call
	} else if row.Client != b.Source || row.Workflow != "conversation" {
		return 0, ErrSeed
	}
	live := c.dispatchKey(event.Live(row.Client), dispatch)
	if b.Revision != HistoryScope(c.identity).Revision {
		live = []byte{}
	}
	msg := func(side SeedSide) Message {
		s := Session{parent: c}
		s.parent.options.Conversations = b.Content
		m := s.message(side.Kind, side.Model, side.Text, row.Origin)
		if !b.Content {
			m.State = "withheld"
			return m
		}
		switch side.Kind {
		case "redacted":
			m.State = "redacted"
			m.Value = nil
		case "partial":
			if m.State == "available" {
				m.State = "partial"
			}
		}
		return m
	}
	item := Imported{Parent: hex.EncodeToString(c.rule("seed-parent", b.Source, row.Native)[:8]), Revision: b.Revision, At: row.At,
		Exchange: Exchange{Dispatch: row.Dispatch, Turn: row.Turn, Request: msg(row.Request), Reply: msg(row.Reply)}}
	turn := strconv.FormatInt(row.Turn, 10)
	key := c.rule("seed-item", b.Source, dispatch, turn)
	body, err := json.Marshal(item)
	if err != nil {
		return 0, err
	}
	variant := sha256.Sum256(body)

	// An exact repeat of a row with the old revision-scoped key still adds zero.
	legacyKey := c.rule("seed-item", b.Revision, b.Source, dispatch, turn)
	item.Parent = hex.EncodeToString(c.rule("seed-parent", b.Source, b.Revision, row.Native)[:8])
	item.Revision = ""
	legacyBody, err := json.Marshal(item)
	if err != nil {
		return 0, err
	}
	legacyVariant := sha256.Sum256(legacyBody)
	var exists bool
	if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM seed_records
 WHERE (identity=? AND variant=?) OR (identity=? AND variant=?))`, key, variant[:], legacyKey, legacyVariant[:]).Scan(&exists); err != nil || exists {
		return 0, err
	}
	var count, total, size int64
	if err = tx.QueryRowContext(ctx, `SELECT coalesce(sum(j.source=? AND j.checkout=?),0),count(*),coalesce(sum(length(r.body)),0)
 FROM seed_records r JOIN seed_jobs j ON j.id=r.batch`, b.Source, c.checkout).Scan(&count, &total, &size); err != nil {
		return 0, err
	}
	if count >= 64 || total >= 1024 || size+int64(len(body)) > min(c.registry.limit, 16<<20) {
		return 0, ErrLimit
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO seed_records VALUES(?,?,?,?,?,?,?)", alias(), b.ID, key, variant[:], live, position, body)
	return 1, err
}
