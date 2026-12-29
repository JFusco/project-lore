package journal

import (
	"context"
	"database/sql"
	"encoding/json"
)

type SeedHistory struct {
	Batches []SeedBatch `json:"batches"`
	Records []Imported  `json:"records"`
}

// Read only a current enrollment. Imported rows never participate in
// Recent, recovery, checks, recall, handoffs or review decisions.
func (c Checkout) SeedHistory(ctx context.Context) (SeedHistory, error) {
	out := SeedHistory{Batches: []SeedBatch{}, Records: []Imported{}}
	err := c.access(ctx, func(tx *sql.Tx) error {
		if c.generation == 0 || !c.options.Capture {
			return nil
		}
		rows, err := tx.QueryContext(ctx, "SELECT summary FROM seed_jobs WHERE checkout=? AND generation=? ORDER BY created DESC,id DESC", c.checkout, c.generation)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			var raw []byte
			if err := rows.Scan(&raw); err != nil {
				return err
			}
			var b SeedBatch
			if err := json.Unmarshal(raw, &b); err != nil {
				return err
			}
			if b.Content && !c.options.Conversations {
				return ErrDenied
			}
			out.Batches = append(out.Batches, b)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		return c.seedRecords(ctx, tx, &out)
	})
	if err != nil {
		return SeedHistory{}, err
	}
	return out, nil
}

func (c Checkout) seedRecords(ctx context.Context, tx *sql.Tx, out *SeedHistory) error {
	// Callback positions count observed starts. They cannot establish a
	// native turn number. The dispatch still identifies the live session.
	rows, err := tx.QueryContext(ctx, `SELECT r.id,r.batch,r.identity,r.body,coalesce(a.session,0),
 coalesce(a.disputed,0) OR coalesce(x.disputed,0) OR EXISTS(
   SELECT 1 FROM observations o WHERE o.session=x.session AND o.conflict=1
   AND json_extract(CAST(o.body AS TEXT),'$.kind')='turn.started'
   AND json_extract(CAST(o.body AS TEXT),'$.turn')=x.turn),
 x.request,x.reply,json_extract(CAST(j.summary AS TEXT),'$.revision')
 FROM seed_records r JOIN seed_jobs j ON j.id=r.batch
 LEFT JOIN attempts a ON a.dispatch=r.dispatch
 LEFT JOIN exchanges x ON x.id=(
 SELECT min(e.id) FROM exchanges e WHERE e.session=a.session AND e.turn=r.position
 HAVING count(*)=1)
 AND (j.source IN ('review-plan','review-implementation')
   OR NOT EXISTS(SELECT 1 FROM callback_positions p WHERE p.session=a.session))
 WHERE j.checkout=? AND j.generation=? ORDER BY j.created DESC,r.rowid`, c.checkout, c.generation)
	if err != nil {
		return err
	}
	defer rows.Close()
	var order []string
	groups := make(map[string][]Imported)
	for rows.Next() {
		var id, batch, live int64
		var identity, batchRevision string
		var raw, request, reply []byte
		var liveDisputed bool
		if err := rows.Scan(&id, &batch, &identity, &raw, &live, &liveDisputed, &request, &reply, &batchRevision); err != nil {
			return err
		}
		var item Imported
		if err := json.Unmarshal(raw, &item); err != nil {
			return err
		}
		item.ID, item.Batch, item.Live = id, batch, live
		if item.Revision == "" {
			item.Revision = batchRevision
		}
		item.Disputed = liveDisputed || differentLiveMessage(item.Request, request) || differentLiveMessage(item.Reply, reply)
		if _, ok := groups[identity]; !ok {
			order = append(order, identity)
		}
		groups[identity] = append(groups[identity], item)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	for _, key := range order {
		out.Records = append(out.Records, groupCopies(groups[key]))
	}
	return nil
}

// Count the exchange once. Keep every independently owned version available
// for inspection without splicing a prompt and reply from different batches.
// Rebuild the projection after removal so no derived copy can outlive its source.
func groupCopies(items []Imported) Imported {
	best := 0
	disputed := false
	for i, item := range items {
		if displayRank(item) > displayRank(items[best]) {
			best = i
		}
		disputed = disputed || item.Disputed
		for _, other := range items[:i] {
			disputed = disputed || item.Revision != other.Revision ||
				differentMessage(item.Request, other.Request) || differentMessage(item.Reply, other.Reply)
		}
	}
	for i := range items {
		items[i].Disputed = disputed
	}
	items[0], items[best] = items[best], items[0]
	main := items[0]
	main.Copies = items[1:]
	return main
}

func displayRank(item Imported) int {
	// Prefer a complete display side to a partial excerpt. An explicit
	// redaction or a missing receipt carries more information than no consent.
	score := 0
	for _, m := range []Message{item.Request, item.Reply} {
		switch {
		case m.State == "withheld":
		case m.Value == nil:
			score++
		case m.Kind == "partial" || m.State == "truncated":
			score += 2
		default:
			score += 4
		}
	}
	return score
}

func differentLiveMessage(imported Message, data []byte) bool {
	if len(data) == 0 {
		return false
	}
	var live Message
	return json.Unmarshal(data, &live) != nil || differentMessage(imported, live)
}

func differentMessage(a, b Message) bool {
	if a.Model != b.Model && a.Model != "" && a.Model != "unknown" && b.Model != "" && b.Model != "unknown" {
		return true
	}
	// Withheld text and partial excerpts do not establish a disagreement.
	return a.Value != nil && b.Value != nil && a.Kind != "partial" && b.Kind != "partial" &&
		(a.Kind != b.Kind || a.Value.Text != b.Value.Text)
}
