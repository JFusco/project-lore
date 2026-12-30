// Package journal persists only validated, project-scoped observations.
package journal

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/url"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"github.com/JFusco/project-lore/internal/event"
	_ "modernc.org/sqlite"
)

var (
	ErrGap      = errors.New("noncontiguous source position")
	ErrConflict = errors.New("conflicting source position")
	ErrPrivate  = errors.New("private storage required")
	ErrSchema   = errors.New("unsupported journal version")
)

type Journal struct{ db *sql.DB }

func private(p string, dir bool) bool {
	info, err := os.Lstat(p)
	if err != nil || (dir && !info.IsDir()) || (!dir && !info.Mode().IsRegular()) || info.Mode().Perm()&0077 != 0 {
		return false
	}
	st, ok := info.Sys().(*syscall.Stat_t)
	return ok && int(st.Uid) == os.Geteuid() && (dir || st.Nlink == 1)
}

// Open requires an existing owner-only directory. The public CLI supplies
// only a fresh OS temporary directory, never an input-controlled pathname.
func Open(ctx context.Context, dir string) (*Journal, error) {
	return openJournal(ctx, dir, "lore.sqlite")
}

func privateFile(dir, name string) (string, error) {
	if !filepath.IsAbs(dir) || !private(dir, true) {
		return "", ErrPrivate
	}
	path := filepath.Join(dir, name)
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0600)
	if err == nil {
		if err = f.Close(); err != nil {
			return "", err
		}
	} else if !errors.Is(err, os.ErrExist) {
		return "", ErrPrivate
	}
	if !private(path, false) {
		return "", ErrPrivate
	}
	return path, nil
}

// SQLite lock waits can outlive the calling context. Use the time left
// at each phase of opening a managed store and reserve time for cleanup.
func openingWait(ctx context.Context) string {
	if deadline, ok := ctx.Deadline(); ok {
		return lockWait(deadline, 5000)
	}
	return "5000"
}

func openJournal(ctx context.Context, dir, name string) (*Journal, error) {
	path, err := privateFile(dir, name)
	if err != nil {
		return nil, err
	}
	wait := "5000"
	if name == "registry.sqlite" {
		wait = openingWait(ctx)
	}
	u := url.URL{Scheme: "file", Path: path, RawQuery: "_txlock=immediate&_pragma=busy_timeout(" + wait + ")&_pragma=synchronous(FULL)"}
	db, err := sql.Open("sqlite", u.String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	j := &Journal{db}
	if err = j.init(ctx, name == "registry.sqlite"); err != nil {
		db.Close()
		return nil, err
	}
	return j, nil
}

func (j *Journal) Close() error { return j.db.Close() }

func (j *Journal) init(ctx context.Context, managed bool) error {
	tx, err := j.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err = tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	switch version {
	case 0:
		_, err = tx.ExecContext(ctx, `CREATE TABLE observations (
  project INTEGER NOT NULL, checkout INTEGER NOT NULL,
  client TEXT NOT NULL, session INTEGER NOT NULL,
  seq INTEGER NOT NULL CHECK(seq>0), received_ms INTEGER NOT NULL,
  body BLOB NOT NULL, conflict INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY(project,checkout,client,session,seq)
  ) STRICT, WITHOUT ROWID;
  PRAGMA user_version=1;`)
		if err != nil {
			return err
		}
	case 1:
	case 2, 3:
		// An older binary must never interpret a paused enrollment as a manual grant.
		if !managed {
			return ErrSchema
		}
		var n int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE type='table' AND name IN ('enrollments','session_grants')").Scan(&n); err != nil || n != 2 {
			return ErrSchema
		}
		if version == 3 {
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_schema WHERE type='table' AND name IN ('conversation_grants','tasks','attempts','exchanges')").Scan(&n); err != nil || n != 4 {
				return ErrSchema
			}
		}
	default:
		return ErrSchema
	}
	return tx.Commit()
}

// ProbeFTS exercises the linked SQLite engine, including its MATCH query.
func (j *Journal) ProbeFTS(ctx context.Context) error {
	tx, err := j.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, `CREATE VIRTUAL TABLE temp.probe USING fts5(term);
 INSERT INTO temp.probe VALUES ('lore');`); err != nil {
		return err
	}
	var ok int
	return tx.QueryRowContext(ctx, "SELECT 1 FROM temp.probe WHERE probe MATCH 'lore'").Scan(&ok)
}

const predicate = "project=? AND checkout=? AND client=? AND session=?"

func args(s event.Scope) []any { return []any{s.Project, s.Checkout, s.Client, s.Session} }

// The last contiguous row IS the cursor. It cannot outlive a rolled-back
// insert. A conflicting replay durably flags the original without replacing it.
func (j *Journal) Append(ctx context.Context, s event.Scope, line []byte) (bool, error) {
	if !s.Valid() {
		return false, event.ErrInvalid
	}
	e, err := event.Decode(line)
	if err != nil {
		return false, err
	}
	body, err := json.Marshal(e)
	if err != nil {
		return false, event.ErrInvalid
	}
	tx, err := j.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	added, _, err := appendObservation(ctx, tx, s, e.Seq, body, time.Now().UnixMilli())
	if err != nil && !errors.Is(err, ErrConflict) {
		return false, err
	}
	if commitErr := tx.Commit(); commitErr != nil {
		return false, commitErr
	}
	return added, err
}

func appendObservation(ctx context.Context, tx *sql.Tx, s event.Scope, seq int64, body []byte, ms int64) (inserted, changed bool, err error) {
	var last int64
	if err := tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(seq),0) FROM observations WHERE "+predicate, args(s)...).Scan(&last); err != nil {
		return false, false, err
	}
	key := append(args(s), seq)
	if seq <= last {
		var prev []byte
		var conflict bool
		if err := tx.QueryRowContext(ctx, "SELECT body,conflict FROM observations WHERE "+predicate+" AND seq=?", key...).Scan(&prev, &conflict); err != nil {
			return false, false, err
		}
		if conflict {
			return false, false, ErrConflict
		}
		if bytes.Equal(prev, body) {
			return false, false, nil
		}
		if _, err := tx.ExecContext(ctx, "UPDATE observations SET conflict=1 WHERE "+predicate+" AND seq=?", key...); err != nil {
			return false, false, err
		}
		return false, true, ErrConflict
	}
	if seq != last+1 {
		return false, false, ErrGap
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO observations(project,checkout,client,session,seq,received_ms,body) VALUES(?,?,?,?,?,?,?)", append(key, ms, body)...); err != nil {
		return false, false, err
	}
	return true, true, nil
}

func (j *Journal) Read(ctx context.Context, s event.Scope) ([]event.Entry, error) {
	if !s.Valid() {
		return nil, event.ErrInvalid
	}
	return readEntries(ctx, j.db, s)
}

type querier interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func readEntries(ctx context.Context, q querier, s event.Scope) ([]event.Entry, error) {
	rows, err := q.QueryContext(ctx, "SELECT seq,received_ms,body,conflict FROM observations WHERE "+predicate+" ORDER BY seq", args(s)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var entries []event.Entry
	for rows.Next() {
		var r event.Entry
		var seq int64
		var data []byte
		if err = rows.Scan(&seq, &r.ReceivedMS, &data, &r.Conflicted); err != nil {
			return nil, err
		}
		e, err := event.Decode(data)
		if err != nil || seq != e.Seq || seq != int64(len(entries))+1 {
			return nil, event.ErrInvalid
		}
		canonical, err := json.Marshal(e)
		if err != nil || !bytes.Equal(canonical, data) {
			return nil, event.ErrInvalid
		}
		r.Event = e
		entries = append(entries, r)
	}
	if err = rows.Err(); err != nil {
		return nil, err
	}
	return entries, nil
}
