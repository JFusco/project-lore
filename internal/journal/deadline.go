package journal

import (
	"context"
	"database/sql"
	"strconv"
	"time"
)

type registryWrite struct {
	tx       *sql.Tx
	release  func()
	deadline time.Time
	prior    int
}

func lockWait(deadline time.Time, prior int) string {
	wait := min(int64(prior), max(0, (time.Until(deadline)-10*time.Millisecond).Milliseconds()))
	return strconv.FormatInt(wait, 10)
}

// A reader can block the final exclusive lock even after BEGIN IMMEDIATE.
// Recalculate the remaining wait because the driver commits without ctx.
func (w registryWrite) commit(ctx context.Context) error {
	if !w.deadline.IsZero() {
		if _, err := w.tx.ExecContext(ctx, "PRAGMA busy_timeout="+lockWait(w.deadline, w.prior)); err != nil {
			return err
		}
	}
	return w.tx.Commit()
}

// The SQLite busy handler can outlive a Go context. For a short deadline,
// own the connection until commit or rollback and bound each lock wait.
// The registry's ordinary writer policy must survive this operation.
func (r *Registry) begin(ctx context.Context) (registryWrite, error) {
	deadline, ok := ctx.Deadline()
	if !ok || time.Until(deadline) >= 5*time.Second {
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
		// This pragma is connection local. Restore even if the request expired.
		if _, e := conn.ExecContext(context.Background(), "PRAGMA busy_timeout="+strconv.Itoa(prior)); e != nil {
			// Never reuse a registry connection with an unknown attachment or policy.
			r.j.db.Close()
		}
	}
	// Leave time for SQLite to return and for transaction cleanup.
	wait := lockWait(deadline, prior)
	if _, err = conn.ExecContext(ctx, "PRAGMA busy_timeout="+wait); err != nil {
		release()
		return registryWrite{}, err
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		release()
		return registryWrite{}, err
	}
	// Never reuse the initial budget inside a late statement.
	if _, err = tx.ExecContext(ctx, "PRAGMA busy_timeout=0"); err != nil {
		tx.Rollback()
		release()
		return registryWrite{}, err
	}
	return registryWrite{tx: tx, release: release, deadline: deadline, prior: prior}, nil
}
