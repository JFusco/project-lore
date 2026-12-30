package journal

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/JFusco/project-lore/internal/project"
)

var ErrDenied = errors.New("checkout or session unavailable")

// Registry owns a separate database. The unbound fixture API never opens it.
type Registry struct {
	j     *Journal
	now   func() time.Time
	limit int64
}

const registryDDL = `
CREATE TABLE IF NOT EXISTS grants(
 checkout INTEGER PRIMARY KEY, project INTEGER NOT NULL,
 repo BLOB NOT NULL, root BLOB UNIQUE NOT NULL, revision BLOB NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS sessions(
 id INTEGER PRIMARY KEY, checkout INTEGER NOT NULL, revision BLOB NOT NULL,
 client TEXT NOT NULL, source TEXT NOT NULL, version INTEGER NOT NULL,
 created INTEGER NOT NULL, size INTEGER NOT NULL DEFAULT 0, digest BLOB
) STRICT;
CREATE INDEX IF NOT EXISTS oldest ON sessions(created,id);
CREATE INDEX IF NOT EXISTS by_session ON observations(session,seq);
CREATE TABLE IF NOT EXISTS stream_keys(
 session INTEGER NOT NULL, alias INTEGER NOT NULL, fingerprint BLOB UNIQUE NOT NULL,
 PRIMARY KEY(session,alias)
) STRICT, WITHOUT ROWID;
CREATE TRIGGER IF NOT EXISTS delete_stream_keys AFTER DELETE ON sessions
 BEGIN DELETE FROM stream_keys WHERE session=OLD.id; END;
CREATE TABLE IF NOT EXISTS display_values(
 session INTEGER NOT NULL, seq INTEGER NOT NULL, body BLOB NOT NULL,
 PRIMARY KEY(session,seq)
) STRICT, WITHOUT ROWID;
CREATE TRIGGER IF NOT EXISTS delete_display_values AFTER DELETE ON sessions
 BEGIN DELETE FROM display_values WHERE session=OLD.id; END;
CREATE TABLE IF NOT EXISTS forgotten(id INTEGER PRIMARY KEY) STRICT;
CREATE TABLE IF NOT EXISTS export_queue(id INTEGER PRIMARY KEY) STRICT;
CREATE TABLE IF NOT EXISTS recovery.snapshot(
 session INTEGER NOT NULL, seq INTEGER NOT NULL, received_ms INTEGER NOT NULL,
 body BLOB NOT NULL, conflict INTEGER NOT NULL, PRIMARY KEY(session,seq)
) STRICT, WITHOUT ROWID;`

// OpenRegistry uses one connection for the attached recovery file. A lost
// attachment makes operations fail closed. Both databases use rollback journals.
func OpenRegistry(ctx context.Context, dir string) (*Registry, error) {
	if !private(dir, true) {
		return nil, ErrPrivate
	}
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil || !filepath.IsAbs(dir) {
		return nil, ErrPrivate
	}
	for p := dir; ; p = filepath.Dir(p) {
		if _, err := os.Lstat(filepath.Join(p, ".git")); !errors.Is(err, os.ErrNotExist) {
			return nil, ErrPrivate
		}
		if p == filepath.Dir(p) {
			break
		}
	}
	// Never initialize an empty authority over an existing recovery image.
	if image, err := os.Lstat(filepath.Join(dir, "recovery.sqlite")); err == nil && image.Size() > 0 {
		if db, err := os.Lstat(filepath.Join(dir, "registry.sqlite")); err != nil || db.Size() == 0 {
			return nil, ErrPrivate
		}
	}
	backup, err := privateFile(dir, "recovery.sqlite")
	if err != nil {
		return nil, err
	}
	j, err := openJournal(ctx, dir, "registry.sqlite")
	if err != nil {
		return nil, err
	}
	r := &Registry{j: j, now: time.Now, limit: 256 << 20}
	if err = r.initialize(ctx, backup); err == nil {
		err = r.sweepRecovery(ctx)
	}
	if err != nil {
		j.Close()
		return nil, err
	}
	return r, nil
}

func (r *Registry) initialize(ctx context.Context, backup string) error {
	db := r.j.db
	// The recovery file may be busy independently of the main file. Only
	// retry a blocked attachment or a single setup query, never a batch.
	if err := waitForLock(ctx, ordinaryWait, func() error {
		_, err := db.ExecContext(ctx, "ATTACH DATABASE ? AS recovery", backup)
		return err
	}); err != nil {
		return err
	}
	pragma := func(query string, dest any) error {
		return waitForLock(ctx, ordinaryWait, func() error {
			return db.QueryRowContext(ctx, query).Scan(dest)
		})
	}
	var version int
	if err := pragma("PRAGMA recovery.user_version", &version); err != nil {
		return err
	}
	if version != 0 {
		return ErrSchema
	}
	for _, query := range []string{"PRAGMA main.journal_mode=DELETE", "PRAGMA recovery.journal_mode=DELETE"} {
		var mode string
		if err := pragma(query, &mode); err != nil || mode != "delete" {
			return ErrPrivate
		}
	}
	if _, err := db.ExecContext(ctx, "PRAGMA temp_store=MEMORY; PRAGMA secure_delete=ON; PRAGMA recovery.synchronous=FULL; PRAGMA trusted_schema=OFF; PRAGMA busy_timeout=5000"); err != nil {
		return err
	}
	// Create the schema in a single transaction, with the same wait policy
	// as the subsequent recovery sweep. Never replay a partial DDL batch.
	write, err := r.begin(ctx)
	if err != nil {
		return err
	}
	defer write.release()
	defer write.tx.Rollback()
	if _, err := write.tx.ExecContext(ctx, registryDDL+evidenceDDL+lessonDDL+enrollmentDDL+taskDDL+callbackDDL+desktopDDL+desktopLinkDDL+handoffDDL+seedDDL+repairDDL+deliveryDDL+applicationDDL); err != nil {
		return err
	}
	return write.tx.Commit()
}

func (r *Registry) sweepRecovery(ctx context.Context) error {
	return r.update(ctx, func(tx *sql.Tx) error {
		// An old recovery file cannot supply its own grants or deletion history.
		_, err := tx.ExecContext(ctx, `DELETE FROM recovery.snapshot WHERE session IN (SELECT id FROM forgotten)
    OR session NOT IN (SELECT id FROM sessions WHERE digest IS NOT NULL)`)
		return err
	})
}

func (r *Registry) Close() error { return r.j.Close() }

// Use random private aliases small enough to round-trip through JSON numbers.
func alias() int64 {
	var b [8]byte
	rand.Read(b[:])
	return int64(binary.BigEndian.Uint64(b[:])%((1<<53)-1)) + 1
}

type Checkout struct {
	registry          *Registry
	root              string
	identity          project.Identity
	project, checkout int64
	generation        int64
	options           Options
}

func (r *Registry) Approve(ctx context.Context, root string) (Checkout, error) {
	return r.bind(ctx, root, true)
}

func (r *Registry) Resolve(ctx context.Context, root string) (Checkout, error) {
	return r.bind(ctx, root, false)
}

func (c *Checkout) grant(ctx context.Context, tx *sql.Tx) error {
	id := c.identity
	return tx.QueryRowContext(ctx, `INSERT INTO grants(checkout,project,repo,root,revision)
 VALUES(?,COALESCE((SELECT project FROM grants WHERE repo=? LIMIT 1),?),?,?,?)
 ON CONFLICT(root) DO UPDATE SET revision=excluded.revision WHERE repo=excluded.repo
 RETURNING project,checkout`, alias(), id.Repository[:], alias(), id.Repository[:], id.Checkout[:], id.Revision[:]).Scan(&c.project, &c.checkout)
}

func (r *Registry) bind(ctx context.Context, root string, approve bool) (Checkout, error) {
	c := Checkout{registry: r, root: root}
	err := r.update(ctx, func(tx *sql.Tx) error {
		id, err := project.Inspect(ctx, root)
		if err != nil {
			return err
		}
		c.identity = id
		if approve {
			var enrolled bool
			if err = tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM grants g JOIN enrollments e ON g.checkout=e.checkout WHERE g.root=?)`, id.Checkout[:]).Scan(&enrolled); err != nil {
				return err
			}
			if enrolled {
				return ErrDenied
			}
			return c.grant(ctx, tx)
		}
		err = tx.QueryRowContext(ctx, "SELECT project,checkout FROM grants WHERE repo=? AND root=? AND revision=?", id.Repository[:], id.Checkout[:], id.Revision[:]).Scan(&c.project, &c.checkout)
		if err != nil {
			return available(err)
		}
		p, err := loadPermission(ctx, tx, c.checkout)
		if err != nil {
			return err
		}
		c.generation, c.options = p.generation, p.Options
		return c.checkGrant(ctx, tx)
	})
	if err != nil {
		return Checkout{}, err
	}
	return c, nil
}

// Verify the physical checkout anew on every operation. Check the current grant
// inside the transaction that uses it, including calls from long-lived clients.
func (c Checkout) access(ctx context.Context, fn func(*sql.Tx) error) error {
	if c.registry == nil {
		return ErrDenied
	}
	return c.registry.update(ctx, func(tx *sql.Tx) error {
		id, err := project.Inspect(ctx, c.root)
		if err != nil {
			return err
		}
		if id != c.identity {
			return ErrDenied
		}
		if err = c.checkGrant(ctx, tx); err != nil {
			return err
		}
		return authorized(ctx, tx, "SELECT 1 FROM grants WHERE project=? AND checkout=? AND repo=? AND root=? AND revision=?",
			[]any{c.project, c.checkout, id.Repository[:], id.Checkout[:], id.Revision[:]}, fn)
	})
}

func authorized(ctx context.Context, tx *sql.Tx, query string, params []any, fn func(*sql.Tx) error) error {
	var found int
	err := tx.QueryRowContext(ctx, query, params...).Scan(&found)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrDenied
	}
	if err != nil {
		return err
	}
	return fn(tx)
}
