package journal

import (
	"context"
	"database/sql"
)

// ReviewDetail separates retained evidence for the last decision from
// cases that have arrived since. Only the current draft can be acted on.
type ReviewDetail struct {
	Draft
	Reviewed []int64 `json:"reviewed"`
}

func (c Checkout) ReviewDetail(ctx context.Context, id int64) (ReviewDetail, error) {
	var result ReviewDetail
	err := c.access(ctx, func(tx *sql.Tx) error {
		d, err := c.draft(ctx, tx, id)
		if err != nil {
			return err
		}
		result = ReviewDetail{Draft: d, Reviewed: []int64{}}
		if d.Latest != nil {
			rows, err := tx.QueryContext(ctx, `SELECT x.id FROM cases x JOIN lesson_sources src ON src.evidence=x.id
      WHERE src.lesson=? AND x.proposal=? ORDER BY x.ordinal`, d.Latest.ID, d.ID)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var source int64
				if err := rows.Scan(&source); err != nil {
					return err
				}
				result.Reviewed = append(result.Reviewed, source)
			}
			if err := rows.Err(); err != nil {
				return err
			}
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return ReviewDetail{}, err
	}
	return result, nil
}

// A case belongs to a single write in a specific imported session. Do
// not attach session-level corrections or decisions to arbitrary calls.
type CheckLink struct {
	Call  int64 `json:"call"`
	Group int64 `json:"group"`
	Case  int64 `json:"case"`
}

func (s Session) checkLinks(ctx context.Context, tx *sql.Tx) ([]CheckLink, error) {
	rows, err := tx.QueryContext(ctx, `SELECT x.call,p.id,x.id FROM cases x JOIN proposals p ON p.id=x.proposal
 WHERE x.session=? AND x.call>0 AND p.checkout=? AND p.client=? AND p.kind='recovery' ORDER BY x.ordinal`, s.id, s.parent.checkout, s.source.Client)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var links []CheckLink
	for rows.Next() {
		var item CheckLink
		if err := rows.Scan(&item.Call, &item.Group, &item.Case); err != nil {
			return nil, err
		}
		links = append(links, item)
	}
	return links, rows.Err()
}
