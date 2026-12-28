package journal

import (
	"bytes"
	"context"
	"database/sql"

	"github.com/JFusco/project-lore/internal/project"
)

// PromptLesson is a narrower read than operator search. The trusted receiver
// supplies the registered source condition and exact approved version. It
// must establish task applicability separately. This read proves no delivery.
func (c Checkout) PromptLesson(ctx context.Context, id int64, version int, source Condition) (Lesson, error) {
	if c.generation == 0 || !c.options.Injection || !source.Valid() {
		return Lesson{}, ErrDenied
	}
	var lesson Lesson
	err := c.access(ctx, func(tx *sql.Tx) error {
		var err error
		lesson, err = c.active(ctx, tx, id)
		if err != nil {
			return err
		}
		if lesson.Revision != version {
			return ErrDenied
		}
		var rule []byte
		if err = tx.QueryRowContext(ctx, "SELECT rule FROM proposals WHERE id=? AND checkout=? AND kind='recovery'", lesson.Group, c.checkout).Scan(&rule); err != nil {
			return available(err)
		}
		if !bytes.HasPrefix(rule, source.request(c)) {
			return ErrDenied
		}
		head, err := project.Head(ctx, c.root, c.identity)
		if err != nil {
			return err
		}
		key, err := source.key(ctx, c, head)
		if err != nil || !bytes.Equal(rule, key) {
			return ErrDenied
		}
		if err = c.checkGrant(ctx, tx); err != nil {
			return err
		}
		return c.revalidate(ctx)
	})
	if err != nil {
		return Lesson{}, err
	}
	return lesson, nil
}
