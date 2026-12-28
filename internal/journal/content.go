package journal

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/JFusco/project-lore/internal/content"
)

// Display text has no replay authority. Insert only alongside a fresh receipt.
// Older content is neither restored from backups nor replaced by a replay.
func (s Session) storeValue(ctx context.Context, tx *sql.Tx, seq int64, v content.Value) error {
	if v == (content.Value{}) {
		return nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO display_values(session,seq,body)
 SELECT ?,?,? WHERE COALESCE((SELECT SUM(length(body)) FROM display_values WHERE session=?),0)+? <= 65536`, s.id, seq, b, s.id, len(b))
	return err
}

// Only called within the checkout-authorized Recent transaction.
func (s Session) values(ctx context.Context, tx *sql.Tx) (map[int64]content.Value, error) {
	rows, err := tx.QueryContext(ctx, `SELECT v.seq,v.body FROM display_values v
 JOIN observations o ON o.session=v.session AND o.seq=v.seq
 WHERE v.session=? AND o.conflict=0`, s.id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[int64]content.Value)
	for rows.Next() {
		var seq int64
		var b []byte
		var v content.Value
		if err := rows.Scan(&seq, &b); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(b, &v); err != nil {
			return nil, err
		}
		out[seq] = v
	}
	return out, rows.Err()
}
