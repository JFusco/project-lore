package journal

import (
	"context"
	"database/sql"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// Keep the same words on both sides of MATCH. An accent can belong to
// a word even when it has no precomposed form. A mark alone is not a word.
func searchWords(text string) []string {
	words := strings.FieldsFunc(norm.NFC.String(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && !unicode.IsMark(r)
	})
	return slices.DeleteFunc(words, func(w string) bool {
		return strings.IndexFunc(w, func(r rune) bool { return unicode.IsLetter(r) || unicode.IsNumber(r) }) < 0
	})
}

// SearchTerms produces only quoted words. No caller FTS syntax is accepted.
func SearchTerms(query string) string {
	if !ValidProposalText(query) {
		return ""
	}
	words := searchWords(query)
	if len(words) == 0 || len(words) > 16 {
		return ""
	}
	for i, w := range words {
		words[i] = `"` + w + `"`
	}
	return strings.Join(words, " AND ")
}

// Index at most 256 approved versions. Normalize only the transient search
// text, so a direct read and a search return the exact same approved bytes.
func (c Checkout) indexLessons(ctx context.Context, tx *sql.Tx) error {
	if _, err := tx.ExecContext(ctx, `CREATE VIRTUAL TABLE temp.recall USING fts5(topic,advice,tokenize="unicode61 categories 'L* N* Co M*'")`); err != nil {
		return err
	}
	rows, err := tx.QueryContext(ctx, `SELECT l.id,l.proposal,p.summary,l.value
		FROM lessons l JOIN proposals p ON p.id=l.proposal
		WHERE p.checkout=? AND p.objection='' AND l.state='approved'`, c.checkout)
	if err != nil {
		return err
	}
	defer rows.Close()
	insert, err := tx.PrepareContext(ctx, "INSERT INTO temp.recall(rowid,topic,advice) VALUES(?,?,?)")
	if err != nil {
		return err
	}
	defer insert.Close()
	for rows.Next() {
		var id, group int64
		var topic, advice string
		if err := rows.Scan(&id, &group, &topic, &advice); err != nil {
			return err
		}
		eligible, err := c.reviewedEvidenceEligible(ctx, tx, group, id)
		if err != nil {
			return err
		}
		if !eligible || !visibleReview(topic, advice) {
			continue
		}
		if _, err := insert.ExecContext(ctx, id, strings.Join(searchWords(topic), " "), strings.Join(searchWords(advice), " ")); err != nil {
			return err
		}
	}
	return rows.Err()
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
		if err := c.indexLessons(ctx, tx); err != nil {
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
