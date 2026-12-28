package journal

import (
	"context"
	"database/sql"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// SearchTerms produces only quoted words. No caller FTS operators, column
// selectors, wildcards or giant expressions reach the parser.
func SearchTerms(query string) string {
	if !ValidProposalText(query) {
		return ""
	}
	words := strings.FieldsFunc(norm.NFC.String(query), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	if len(words) == 0 || len(words) > 16 {
		return ""
	}
	for i, w := range words {
		words[i] = `"` + w + `"`
	}
	return strings.Join(words, " AND ")
}

// Search is read-only. A caller must opt in to session-bound retrieval
// separately. Neither operation proves exposure or application.
func (c Checkout) Search(ctx context.Context, query string) ([]Lesson, error) {
	return c.recall(ctx, query, 0)
}

func (c Checkout) Retrieve(ctx context.Context, query string, session int64) ([]Lesson, error) {
	if session <= 0 {
		return nil, ErrDenied
	}
	return c.recall(ctx, query, session)
}

func (c Checkout) recall(ctx context.Context, query string, session int64) ([]Lesson, error) {
	terms := SearchTerms(query)
	if terms == "" {
		return nil, ErrProposal
	}
	results := []Lesson{}
	err := c.access(ctx, func(tx *sql.Tx) error {
		if session != 0 {
			if _, err := c.streamSession(ctx, tx, session); err != nil {
				return err
			}
		}
		// At most 256 proposals per checkout. Keep search text and ranking
		// isolated, including the FTS corpus statistics.
		if _, err := tx.ExecContext(ctx, `CREATE VIRTUAL TABLE temp.recall USING fts5(topic,advice)`); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `INSERT INTO temp.recall(rowid,topic,advice)
			SELECT l.id,p.summary,l.value FROM lessons l JOIN proposals p ON p.id=l.proposal
			WHERE p.checkout=? AND p.objection='' AND l.state='approved'`, c.checkout); err != nil {
			return err
		}
		rows, err := tx.QueryContext(ctx, `SELECT rowid FROM temp.recall WHERE recall MATCH ? ORDER BY rank,rowid LIMIT 3`, terms)
		if err != nil {
			return err
		}
		defer rows.Close()
		var ids []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		if err := rows.Err(); err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "DROP TABLE temp.recall"); err != nil {
			return err
		}
		for _, id := range ids {
			l, err := c.active(ctx, tx, id)
			if err != nil {
				return err
			}
			if session != 0 {
				if _, err := tx.ExecContext(ctx, `INSERT OR IGNORE INTO lesson_receipts(lesson,session) VALUES(?,?)`, id, session); err != nil {
					return err
				}
			}
			results = append(results, l)
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return nil, err
	}
	return results, nil
}
