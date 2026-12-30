package journal

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"strconv"
	"time"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const ordinaryWait = 5 * time.Second

func shortWait(ctx context.Context) bool {
	d, ok := ctx.Deadline()
	return ok && time.Until(d) < ordinaryWait
}

// SQLite's built-in busy timeout counts sleep intervals. Under load the
// process may resume much later. Check elapsed time before every attempt,
// reserving time for rollback and restoring the connection policy.
func waitForLock(ctx context.Context, limit time.Duration, attempt func() error) error {
	if !shortWait(ctx) {
		return attempt()
	}
	deadline, _ := ctx.Deadline()
	// A final scheduling delay can also hit a busy probe or rollback.
	// Keep a quarter of the remaining window for that tail, at least
	// 25 ms for short waits and at most 450 ms of the callback budget.
	reserve := min(450*time.Millisecond, max(25*time.Millisecond, time.Until(deadline)/4))
	stop := deadline.Add(-reserve)
	if cap := time.Now().Add(limit); cap.Before(stop) {
		stop = cap
	}
	var last error
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		if last != nil && !time.Now().Before(stop) {
			return last
		}
		if !time.Now().Before(deadline) {
			return context.DeadlineExceeded
		}
		last = attempt()
		var busy *sqlite.Error
		if !errors.As(last, &busy) || busy.Code() != sqlite3.SQLITE_BUSY {
			return last
		}
		left := time.Until(stop)
		if left <= 0 {
			return last
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(min(10*time.Millisecond, left)):
		}
	}
}

// A lock limit is present only while the owning connection has disabled
// SQLite's busy sleeps. It applies to lock acquisition, never the work.
type lockLimit struct{}

type registryConnector struct{ driver.Connector }

// Forward the pinned driver's context, validation and session contracts.
type sqliteConn interface {
	driver.Conn
	driver.ConnBeginTx
	driver.ConnPrepareContext
	driver.ExecerContext
	driver.QueryerContext
	driver.Pinger
	driver.SessionResetter
	driver.Validator
}

type registryConn struct{ sqliteConn }

func (c registryConnector) Connect(ctx context.Context) (driver.Conn, error) {
	var conn driver.Conn
	err := waitForLock(ctx, ordinaryWait, func() (err error) {
		conn, err = c.Connector.Connect(ctx)
		return err
	})
	if err != nil {
		return nil, err
	}
	raw, ok := conn.(sqliteConn)
	if !ok {
		conn.Close()
		return nil, ErrPrivate
	}
	return registryConn{raw}, nil
}

func (c registryConn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	limit, bounded := ctx.Value(lockLimit{}).(time.Duration)
	if !bounded || opts.ReadOnly {
		return c.sqliteConn.BeginTx(ctx, opts)
	}
	// In rollback-journal mode BEGIN IMMEDIATE can still be blocked by a
	// reader at COMMIT. Acquire the final lock on both files up front. A
	// timeout then leaves no modified pages to roll back under contention.
	err := waitForLock(ctx, limit, func() error {
		_, err := c.ExecContext(context.Background(), "BEGIN EXCLUSIVE", nil)
		return err
	})
	if err != nil {
		return nil, err
	}
	return &registryTx{c, ctx}, nil
}

type registryTx struct {
	conn registryConn
	ctx  context.Context
}

// database/sql owns this transaction's lifetime. Use the original request
// for the last deadline check. Never interrupt or retry the actual commit.
func (tx *registryTx) Commit() error {
	err := tx.ctx.Err()
	if deadline, ok := tx.ctx.Deadline(); err == nil && ok && !time.Now().Before(deadline) {
		err = context.DeadlineExceeded
	}
	if err == nil {
		_, err = tx.conn.ExecContext(context.Background(), "COMMIT", nil)
	}
	if err != nil {
		return errors.Join(err, tx.Rollback())
	}
	return nil
}

func (tx *registryTx) Rollback() error {
	ctx := context.Background()
	if _, err := tx.conn.ExecContext(ctx, "ROLLBACK", nil); err != nil {
		// SQLite may have already rolled back an interrupted write. A deferred
		// BEGIN needs no file locks and succeeds only after the transaction ends.
		if _, probeErr := tx.conn.ExecContext(ctx, "BEGIN; ROLLBACK", nil); probeErr == nil {
			return nil
		}
		// Never return a connection in an unknown transaction to the pool.
		return errors.Join(err, driver.ErrBadConn)
	}
	return nil
}

type registryWrite struct {
	tx      *sql.Tx
	release func()
	bounded bool
}

func (r *Registry) begin(ctx context.Context) (registryWrite, error) {
	if !shortWait(ctx) {
		tx, err := r.j.db.BeginTx(ctx, nil)
		return registryWrite{tx: tx, release: func() {}}, err
	}
	conn, err := r.j.db.Conn(ctx)
	if err != nil {
		return registryWrite{}, err
	}
	var prior int
	if err = conn.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&prior); err != nil {
		conn.Close()
		return registryWrite{}, err
	}
	release := func() {
		defer conn.Close()
		if _, e := conn.ExecContext(context.Background(), "PRAGMA busy_timeout="+strconv.Itoa(prior)); e != nil {
			// Never reuse a registry connection with an unknown attachment or policy.
			r.j.db.Close()
		}
	}
	if _, err = conn.ExecContext(ctx, "PRAGMA busy_timeout=0"); err != nil {
		release()
		return registryWrite{}, err
	}
	tx, err := conn.BeginTx(context.WithValue(ctx, lockLimit{}, time.Duration(prior)*time.Millisecond), nil)
	if err != nil {
		release()
		return registryWrite{}, err
	}
	return registryWrite{tx: tx, release: release, bounded: true}, nil
}
