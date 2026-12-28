package journal

import (
	"context"
	"database/sql"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
)

type History struct {
	Links   []CheckLink
	Source  event.Source
	ID      int64
	Entries []event.Entry
	Values  map[int64]content.Value
}

// Recent returns a bounded window of whole sessions. The checkout, grant,
// producer and deletion ledger are checked in the same transaction as the
// observations. Never truncate an individual trace to fit a page.
func (c Checkout) Recent(ctx context.Context) ([]History, bool, error) {
	codex, claude := event.CodexCLI(), event.ClaudeCode()
	const maxSessions = 25
	const maxEntries = 16384
	var result []History
	var more bool
	err := c.access(ctx, func(tx *sql.Tx) error {
		rows, err := tx.QueryContext(ctx, `SELECT id,client,source,version FROM sessions
            WHERE checkout=? AND revision=? AND ((client=? AND source=? AND version=?) OR (client=? AND source=? AND version=?))
            AND id NOT IN (SELECT id FROM forgotten)
            AND COALESCE((SELECT generation FROM session_grants WHERE session=sessions.id),0)=?
            ORDER BY (SELECT received_ms FROM observations WHERE session=sessions.id ORDER BY seq DESC LIMIT 1) DESC,created DESC,id DESC
            LIMIT ?`, c.checkout, c.identity.Revision[:], codex.Client, codex.Transport, codex.Version, claude.Client, claude.Transport, claude.Version, c.generation, maxSessions+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		var sessions []Session
		for rows.Next() {
			s := Session{parent: c}
			if err := rows.Scan(&s.id, &s.source.Client, &s.source.Transport, &s.source.Version); err != nil {
				return err
			}
			sessions = append(sessions, s)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		total := 0
		for _, s := range sessions {
			if len(result) == maxSessions {
				more = true
				break
			}

			if err := s.checkObservationSize(ctx, tx); err != nil {
				return err
			}
			entries, err := readEntries(ctx, tx, s.scope())
			if err != nil {
				return err
			}
			if total+len(entries) > maxEntries && len(result) > 0 {
				more = true
				break
			}
			values, err := s.values(ctx, tx)
			if err != nil {
				return err
			}
			links, err := s.checkLinks(ctx, tx)
			if err != nil {
				return err
			}
			result = append(result, History{Links: links, Source: s.source, ID: s.id, Entries: entries, Values: values})
			total += len(entries)
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return nil, false, err
	}
	return result, more, nil
}
