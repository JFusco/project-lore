package journal

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

func TestRegistryRecoveryLock(t *testing.T) {
	location := dir(t)
	must(t, registry(t, location).Close())
	holder, err := sql.Open("sqlite", filepath.Join(location, "recovery.sqlite")+"?_txlock=exclusive")
	must(t, err)
	defer holder.Close()
	lock, err := holder.Begin()
	must(t, err)
	defer lock.Rollback()
	released := make(chan error, 1)
	time.AfterFunc(200*time.Millisecond, func() { released <- lock.Rollback() })
	ctx, cancel := context.WithTimeout(t.Context(), 1800*time.Millisecond)
	defer cancel()
	r, err := OpenRegistry(ctx, location)
	must(t, <-released)
	must(t, err)
	defer r.Close()
	var n int
	must(t, r.j.db.QueryRow("SELECT count(*) FROM recovery.snapshot").Scan(&n))
}

// A reader on either file must be resolved before mutation. Cancellation
// during the wait cannot leave a delayed write behind after release.
func TestRegistryReaderWait(t *testing.T) {
	for _, name := range []string{"cancel", "release", "rollback"} {
		t.Run(name, func(t *testing.T) {
			location := dir(t)
			r, other := registry(t, location), registry(t, location)
			for _, db := range []string{"main", "recovery"} {
				_, err := r.j.db.Exec("CREATE TABLE " + db + ".marks(id INTEGER PRIMARY KEY)")
				must(t, err)
			}
			reader, err := other.j.db.BeginTx(t.Context(), &sql.TxOptions{ReadOnly: true})
			must(t, err)
			defer reader.Rollback()
			var n int
			must(t, reader.QueryRow("SELECT count(*) FROM recovery.marks").Scan(&n))

			ctx, cancel := context.WithTimeout(t.Context(), 1800*time.Millisecond)
			defer cancel()
			released := make(chan error, 1)
			time.AfterFunc(100*time.Millisecond, func() {
				if name == "cancel" {
					cancel()
					time.Sleep(150 * time.Millisecond)
				}
				released <- reader.Rollback()
			})
			stop := errors.New("abandon write")
			calls := 0
			err = r.update(ctx, func(tx *sql.Tx) error {
				calls++
				if _, err := tx.ExecContext(ctx, "INSERT INTO main.marks VALUES(1); INSERT INTO recovery.marks VALUES(1)"); err != nil {
					return err
				}
				if name == "rollback" {
					return stop
				}
				return nil
			})
			must(t, <-released)
			want, runs := 0, 1
			switch name {
			case "cancel":
				runs = 0
				if !errors.Is(err, context.Canceled) {
					t.Errorf("expected cancellation, got %v", err)
				}
			case "rollback":
				if !errors.Is(err, stop) {
					t.Errorf("lost rollback cause: %v", err)
				}
			case "release":
				want = 1
				must(t, err)
			}
			if calls != runs {
				t.Errorf("ran mutation %d times, want %d", calls, runs)
			}
			must(t, r.j.db.QueryRow("PRAGMA busy_timeout").Scan(&n))
			if n != 5000 {
				t.Fatal("changed ordinary writer policy", n)
			}
			must(t, r.Close())
			must(t, other.Close())
			reopened := registry(t, location)
			for _, db := range []string{"main", "recovery"} {
				must(t, reopened.j.db.QueryRow("SELECT count(*) FROM "+db+".marks").Scan(&n))
				if n != want {
					t.Errorf("%s has %d rows, want %d", db, n, want)
				}
			}
		})
	}
}

func TestRegistryOpenCanceled(t *testing.T) {
	location := dir(t)
	holder := registry(t, location)
	writer, err := holder.j.db.Begin()
	must(t, err)
	defer writer.Rollback()
	ctx, cancel := context.WithTimeout(t.Context(), 1800*time.Millisecond)
	defer cancel()
	start := time.Now()
	timer := time.AfterFunc(100*time.Millisecond, cancel)
	defer timer.Stop()
	r, err := OpenRegistry(ctx, location)
	if err == nil {
		r.Close()
		t.Fatal("opened with a held writer")
	}
	if elapsed := time.Since(start); !errors.Is(err, context.Canceled) || elapsed > time.Second {
		t.Fatalf("did not stop waiting on cancellation: %s, %v", elapsed, err)
	}
}

func TestRegistryInterruptedInsert(t *testing.T) {
	t.Run("transaction", func(t *testing.T) { testRegistryInterruptedInsert(t, true) })
	t.Run("statement", func(t *testing.T) { testRegistryInterruptedInsert(t, false) })
}

func testRegistryInterruptedInsert(t *testing.T, cancelTransaction bool) {
	r := registry(t, dir(t))
	_, err := r.j.db.Exec("CREATE TABLE marks(id INTEGER)")
	must(t, err)
	ctx, cancel := context.WithTimeout(t.Context(), 1800*time.Millisecond)
	defer cancel()
	statementCtx, interrupt := ctx, cancel
	if !cancelTransaction {
		// Exercise synchronous cleanup while the transaction context is still live.
		statementCtx, interrupt = context.WithCancel(ctx)
		defer interrupt()
	}
	conn, err := r.j.db.Conn(t.Context())
	must(t, err)
	interrupted := false
	must(t, conn.Raw(func(raw any) error {
		hooks := raw.(registryConn).sqliteConn.(sqlite.HookRegisterer)
		// Cancel from inside the INSERT so the driver interrupts a running statement.
		hooks.RegisterPreUpdateHook(func(row sqlite.SQLitePreUpdateData) {
			if row.TableName == "marks" {
				hooks.RegisterPreUpdateHook(nil)
				interrupted = true
				interrupt()
			}
		})
		return nil
	}))
	must(t, conn.Close())
	err = r.update(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(statementCtx, `WITH RECURSIVE seq(n) AS (
			VALUES(1) UNION ALL SELECT n+1 FROM seq WHERE n<10000000
		) INSERT INTO marks SELECT n FROM seq`)
		return err
	})
	if !interrupted || !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation during INSERT, got %v", err)
	}
	var n int
	must(t, r.j.db.QueryRow("PRAGMA busy_timeout").Scan(&n))
	if n != 5000 {
		t.Fatalf("busy_timeout = %d, want 5000", n)
	}
	must(t, r.j.db.QueryRow("SELECT count(*) FROM recovery.snapshot").Scan(&n))
	must(t, r.j.db.QueryRow("SELECT count(*) FROM marks").Scan(&n))
	if n != 0 {
		t.Fatalf("interrupted INSERT stored %d rows", n)
	}
	nextCtx, finish := context.WithTimeout(t.Context(), 1800*time.Millisecond)
	defer finish()
	must(t, r.update(nextCtx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(nextCtx, "INSERT INTO marks VALUES(1)")
		return err
	}))
	must(t, r.j.db.QueryRow("SELECT count(*) FROM marks").Scan(&n))
	if n != 1 {
		t.Fatalf("later update stored %d rows, want 1", n)
	}
}

func TestRegistryCanceledBeforeCommit(t *testing.T) {
	location := dir(t)
	r, other := registry(t, location), registry(t, location)
	_, err := r.j.db.Exec(`CREATE TABLE main.marks(id INTEGER);
	CREATE TABLE recovery.marks(id INTEGER)`)
	must(t, err)
	const count = `SELECT (SELECT count(*) FROM main.marks) +
		(SELECT count(*) FROM recovery.marks)`
	ctx, cancel := context.WithTimeout(t.Context(), 1800*time.Millisecond)
	defer cancel()
	var n int
	err = r.update(ctx, func(tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO main.marks VALUES(1); INSERT INTO recovery.marks VALUES(1)")
		must(t, err)
		cancel()
		// This read can succeed only after rollback releases the exclusive locks.
		must(t, other.j.db.QueryRow(count).Scan(&n))
		if n != 0 {
			t.Fatalf("canceled transaction exposed %d markers", n)
		}
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected cancellation at commit, got %v", err)
	}
	must(t, r.Close())
	must(t, other.Close())
	reopened := registry(t, location)
	must(t, reopened.j.db.QueryRow(count).Scan(&n))
	if n != 0 {
		t.Fatalf("canceled transaction stored %d markers", n)
	}
}

// Force a non-lock error at COMMIT after the timed write has begun.
// A new reader must not slip in. The failed transaction must release
// both the lock and the connection without publishing the row.
func TestRegistryFailedCommit(t *testing.T) {
	location := dir(t)
	r, other := registry(t, location), registry(t, location)
	_, err := r.j.db.Exec(`PRAGMA foreign_keys=ON;
	CREATE TABLE parents(id INTEGER PRIMARY KEY);
	CREATE TABLE children(id INTEGER REFERENCES parents(id) DEFERRABLE INITIALLY DEFERRED)`)
	must(t, err)
	_, err = other.j.db.Exec("PRAGMA busy_timeout=0")
	must(t, err)
	var n, calls int
	read := func() error {
		return other.j.db.QueryRow("SELECT count(*) FROM children").Scan(&n)
	}
	must(t, read())
	ctx, cancel := context.WithTimeout(t.Context(), 1800*time.Millisecond)
	defer cancel()
	err = r.update(ctx, func(tx *sql.Tx) error {
		calls++
		if _, err := tx.ExecContext(ctx, "INSERT INTO children VALUES(1)"); err != nil {
			return err
		}
		var busy *sqlite.Error
		if err := read(); !errors.As(err, &busy) || busy.Code() != sqlite3.SQLITE_BUSY {
			t.Errorf("late reader was not excluded: %v", err)
		}
		return nil
	})
	var constraint *sqlite.Error
	if calls != 1 || !errors.As(err, &constraint) || constraint.Code() != sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY {
		t.Fatalf("commit error after %d mutations: %v", calls, err)
	}
	must(t, read())
	if n != 0 {
		t.Fatal("failed commit published a row")
	}
	// An ordinary update still allows readers during the mutation.
	must(t, r.update(t.Context(), func(tx *sql.Tx) error {
		if _, err := tx.Exec("INSERT INTO parents VALUES(1)"); err != nil {
			return err
		}
		return read()
	}))
}
