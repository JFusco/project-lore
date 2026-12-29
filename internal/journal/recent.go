package journal

import (
	"context"
	"database/sql"

	"github.com/JFusco/project-lore/internal/content"
	"github.com/JFusco/project-lore/internal/event"
)

type History struct {
	Repair     *RepairDetail
	Attempt    *Attempt
	Links      []CheckLink
	Source     event.Source
	ID         int64
	ReceivedMS int64
	Entries    []event.Entry
	Values     map[int64]content.Value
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
		rows, err := tx.QueryContext(ctx, `WITH eligible AS (
              SELECT id,client,source,version,created,
                COALESCE((SELECT received_ms FROM observations WHERE session=sessions.id ORDER BY seq DESC LIMIT 1),created) AS observed_ms,
                (SELECT received_ms FROM exchange_activity WHERE session=sessions.id) AS exchange_ms
              FROM sessions
              WHERE checkout=? AND ((revision=? AND ((client=? AND source=? AND version=?) OR (client=? AND source=? AND version=?)
                OR (source='probe' AND client='codex-desktop' AND version=1)
                OR (source='live' AND version=1 AND client IN ('codex-cli','claude-code','codex-desktop')))
              AND COALESCE((SELECT generation FROM session_grants WHERE session=sessions.id),0)=?)
                OR (? AND source='repair' AND version=1 AND EXISTS(SELECT 1 FROM cases x JOIN repair_checks r ON r.evidence=x.id WHERE x.session=sessions.id)))
              AND id NOT IN (SELECT id FROM forgotten)
            )
            SELECT id,client,source,version,max(observed_ms,coalesce(exchange_ms,observed_ms)) AS received_ms
            FROM eligible ORDER BY received_ms DESC,created DESC,id DESC LIMIT ?`,
			c.checkout, c.identity.Revision[:], codex.Client, codex.Transport, codex.Version, claude.Client, claude.Transport, claude.Version, c.generation, c.generation != 0 && c.options.Capture, maxSessions+1)
		if err != nil {
			return err
		}
		defer rows.Close()
		type recentSession struct {
			Session
			receivedMS int64
		}
		var sessions []recentSession
		for rows.Next() {
			s := recentSession{Session: Session{parent: c}}
			if err := rows.Scan(&s.id, &s.source.Client, &s.source.Transport, &s.source.Version, &s.receivedMS); err != nil {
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

			if s.source.Transport == "repair" {
				detail, err := s.repairDetail(ctx, tx)
				if err != nil {
					return err
				}
				result = append(result, History{Repair: detail, Source: s.source, ID: s.id, ReceivedMS: s.receivedMS})
				continue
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
			a, err := s.attempt(ctx, tx, entries)
			if err != nil {
				return err
			}
			result = append(result, History{Attempt: a, Links: links, Source: s.source, ID: s.id, ReceivedMS: s.receivedMS, Entries: entries, Values: values})
			total += len(entries)
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return nil, false, err
	}
	return result, more, nil
}

// The existing activity index covers newly retained evidence outside
// the event cursor. Neither replays nor polling should refresh this time.
func (s Session) markActivity(ctx context.Context, tx *sql.Tx) error {
	_, err := tx.ExecContext(ctx, `INSERT INTO exchange_activity(session,received_ms) VALUES(?,?)
			ON CONFLICT(session) DO UPDATE SET received_ms=max(exchange_activity.received_ms,excluded.received_ms)`, s.id, s.parent.registry.now().UnixMilli())
	return err
}
