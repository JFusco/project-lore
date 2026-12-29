package journal

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"unicode/utf8"

	"github.com/JFusco/project-lore/internal/evidence"
	"github.com/JFusco/project-lore/internal/project"
)

// PromptRule is supplied by an operator's checkout-local policy. Never
// extract a path, expected value, condition or lesson ID from user input.
type PromptRule struct {
	Check     string
	Condition Condition
}

// Share the exact rule encoding with repair verification. For layout the
// target is checked independently but only the prerequisite joins the group.
func (c Checkout) supervisedRule(q Condition, key []byte, layout bool) []byte {
	if layout {
		return c.rule("repair-layout-v1", q.Prerequisite, hex.EncodeToString(key[sha256.Size:]))
	}
	return c.rule("repair-exact-v1", hex.EncodeToString(key))
}

// Search by the indexed rule directly. The prompt never becomes SQL, a
// persisted term or an FTS query. An ambiguous match supplies no advice.
func (c Checkout) applicable(ctx context.Context, tx *sql.Tx, rules []PromptRule) ([]Lesson, error) {
	if len(rules) == 0 || !c.options.Injection {
		return nil, nil
	}
	if len(rules) > 8 {
		return nil, ErrDenied
	}
	head, err := project.Head(ctx, c.root, c.identity)
	if err != nil {
		return nil, err
	}
	var found []Lesson
	seen := map[int64]bool{}
	targets := map[string]bool{}
	for _, r := range rules {
		q := r.Condition
		layout := r.Check == JSONLayout
		if !q.Valid() || !utf8.ValidString(q.Expected) || targets[q.Path] || !layout && r.Check != ExactFile || layout && q.Expected != "" {
			return nil, ErrCheck
		}
		targets[q.Path] = true
		key, err := q.keyWith(ctx, c, head.CurrentFile)
		if err != nil {
			return nil, err
		}
		raw, err := head.CurrentFile(ctx, q.Path)
		if err != nil {
			return nil, err
		}
		if layout {
			if _, failed := evidence.FailedLayout(raw); !failed {
				continue
			}
		} else if bytes.Equal(raw, []byte(q.Expected)) {
			continue
		}
		var legacy []byte
		if !layout {
			legacy = key
		}
		var id int64
		var count int
		err = tx.QueryRowContext(ctx, `SELECT count(*),coalesce(min(l.id),0) FROM lessons l JOIN proposals p ON l.proposal=p.id
 WHERE p.checkout=? AND p.kind='recovery' AND p.version=1 AND p.objection='' AND l.state='approved'
 AND ((p.client='supervised' AND p.rule=?) OR (p.client='claude-code' AND p.rule=?))`, c.checkout, c.supervisedRule(q, key, layout), legacy).Scan(&count, &id)
		if err != nil {
			return nil, err
		}
		if count != 1 || seen[id] {
			continue
		}
		lesson, err := c.active(ctx, tx, id)
		if errors.Is(err, ErrDenied) {
			continue
		}
		if err != nil {
			return nil, err
		}
		// Include conflicts observed after the reviewed snapshot as well.
		var conflict bool
		err = tx.QueryRowContext(ctx, `SELECT EXISTS(
 SELECT 1 FROM cases WHERE proposal=? AND (
  outcome='disputed' OR (outcome='failure_persisted' AND NOT EXISTS(
   SELECT 1 FROM repair_checks WHERE evidence=cases.id AND origin='exposed' AND kind=?
  ))
 )
)`, lesson.Group, JSONLayout).Scan(&conflict)
		if err != nil {
			return nil, err
		}
		if conflict {
			continue
		}
		seen[id] = true
		if len(found) < 3 {
			found = append(found, lesson)
		}
	}
	return found, nil
}
