package journal

import (
	"context"
	"database/sql"
)

// Keep proposed text in the registry only. Older session deletion paths
// still run these triggers. An identical prefix replay changes no rows.
const evidenceDDL = `
CREATE TABLE IF NOT EXISTS stream_tasks(
 session INTEGER PRIMARY KEY, task BLOB NOT NULL
) STRICT;
CREATE TABLE IF NOT EXISTS write_targets(
 session INTEGER NOT NULL, call INTEGER NOT NULL, digest BLOB NOT NULL CHECK(length(digest)=32),
 folded BLOB CHECK(length(folded)=32),
 PRIMARY KEY(session,call)
) STRICT, WITHOUT ROWID;
CREATE TRIGGER IF NOT EXISTS retire_write_targets AFTER DELETE ON sessions BEGIN
 DELETE FROM write_targets WHERE session=OLD.id;
END;
CREATE TABLE IF NOT EXISTS proposals(
 id INTEGER PRIMARY KEY, checkout INTEGER NOT NULL, client TEXT NOT NULL,
 version INTEGER NOT NULL CHECK(version=1),
 kind TEXT NOT NULL CHECK(kind IN ('recovery','correction','decision')),
 rule BLOB NOT NULL, summary TEXT NOT NULL, reason TEXT NOT NULL,
 objection TEXT NOT NULL DEFAULT '',
 UNIQUE(checkout,client,rule)
) STRICT;
CREATE TABLE IF NOT EXISTS cases(
 ordinal INTEGER PRIMARY KEY, id INTEGER NOT NULL UNIQUE,
 proposal INTEGER NOT NULL, session INTEGER NOT NULL,
 call INTEGER NOT NULL, cursor INTEGER NOT NULL, destination BLOB,
 outcome TEXT NOT NULL CHECK(outcome IN ('baseline_failed','failure_persisted',
   'unchanged','verified_recovery','inconclusive','disputed','submitted')),
 UNIQUE(proposal,session,call)
) STRICT;
CREATE UNIQUE INDEX IF NOT EXISTS one_baseline ON cases(session,call) WHERE call>0;
CREATE INDEX IF NOT EXISTS session_cases ON cases(session);
CREATE TRIGGER IF NOT EXISTS retire_evidence AFTER DELETE ON sessions BEGIN
 DELETE FROM stream_tasks WHERE session=OLD.id;
 DELETE FROM proposals WHERE id IN (SELECT proposal FROM cases WHERE session=OLD.id)
   AND NOT EXISTS(SELECT 1 FROM cases WHERE proposal=proposals.id AND session<>OLD.id);
 DELETE FROM cases WHERE session=OLD.id;
END;
CREATE TRIGGER IF NOT EXISTS dispute_evidence AFTER UPDATE OF conflict ON observations
 WHEN NEW.conflict<>0 BEGIN
 UPDATE cases SET outcome='disputed' WHERE session=NEW.session AND call>0;
END;
CREATE TRIGGER IF NOT EXISTS extend_evidence AFTER INSERT ON observations BEGIN
 UPDATE cases SET outcome='disputed' WHERE session=NEW.session AND call>0 AND cursor<NEW.seq;
END;`

// Retained exact digests cannot establish case-folded identity.
func addFoldedWriteTargets(ctx context.Context, tx *sql.Tx) error {
	var present bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(
		SELECT 1 FROM pragma_table_info('write_targets') WHERE name='folded')`).Scan(&present); err != nil {
		return err
	}
	if present {
		return nil
	}
	_, err := tx.ExecContext(ctx, "ALTER TABLE write_targets ADD COLUMN folded BLOB CHECK(length(folded)=32)")
	return err
}
