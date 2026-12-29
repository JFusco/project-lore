package journal

import (
	"context"
	"database/sql"
	"strconv"
	"time"
)

// The SQLite busy handler can outlive a Go context. For a short deadline,
// own the connection until commit or rollback and bound each lock wait.
// The registry's ordinary writer policy must survive this operation.
func (r *Registry) begin(ctx context.Context) (*sql.Tx, func(), error) {
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) >= 5*time.Second {
		tx, err := r.j.db.BeginTx(ctx, nil)
		return tx, func() {}, err
	}
	conn, err := r.j.db.Conn(ctx)
	if err != nil {
		return nil, nil, err
	}
	var prior int
	if err = conn.QueryRowContext(ctx, "PRAGMA busy_timeout").Scan(&prior); err != nil {
		conn.Close()
		return nil, nil, err
	}
	release := func() {
		defer conn.Close()
		// This pragma is connection local. Restore even if the request expired.
		if _, e := conn.ExecContext(context.Background(), "PRAGMA busy_timeout="+strconv.Itoa(prior)); e != nil {
			// Never reuse a registry connection with an unknown attachment or policy.
			r.j.db.Close()
		}
	}
	// Leave time for SQLite to return and for transaction cleanup.
	wait := min(int64(prior), max(0, (time.Until(deadline)-10*time.Millisecond).Milliseconds()))
	if _, err = conn.ExecContext(ctx, "PRAGMA busy_timeout="+strconv.FormatInt(wait, 10)); err != nil {
		release()
		return nil, nil, err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		release()
		return nil, nil, err
	}
	// BEGIN IMMEDIATE has the writer lock. A reader can still block
	// COMMIT, which the driver runs without the request context.
	if _, err = tx.ExecContext(ctx, "PRAGMA busy_timeout=0"); err != nil {
		tx.Rollback()
		release()
		return nil, nil, err
	}
	return tx, release, nil
}
