package journal

// A snapshot belongs to a retained source session. Never fall back to
// another generation, even if the newest session disappears.
// Expiry now prunes bindings in the retention sweep. Drop the old trigger
// on open so it cannot clear warning bindings during that sweep.
const handoffDDL = `
CREATE TABLE IF NOT EXISTS checkpoints(
 task INTEGER NOT NULL, generation INTEGER NOT NULL, session INTEGER NOT NULL,
 grant_id INTEGER NOT NULL, created INTEGER NOT NULL, expires INTEGER NOT NULL,
 goal TEXT NOT NULL, focus TEXT NOT NULL, failures INTEGER NOT NULL,
 turns INTEGER NOT NULL, calls INTEGER NOT NULL, state TEXT NOT NULL, workspace BLOB,
 PRIMARY KEY(task,generation)
) STRICT, WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS checkpoint_sources ON checkpoints(session);
CREATE INDEX IF NOT EXISTS checkpoint_expiry ON checkpoints(expires);
CREATE TABLE IF NOT EXISTS handoff_heads(
 task INTEGER PRIMARY KEY, generation INTEGER NOT NULL, dirty INTEGER NOT NULL DEFAULT 0,
 consumed INTEGER NOT NULL DEFAULT 0
) STRICT;
CREATE TABLE IF NOT EXISTS handoff_launches(
 task INTEGER NOT NULL,generation INTEGER NOT NULL,client TEXT NOT NULL,
 session INTEGER NOT NULL UNIQUE, decided INTEGER NOT NULL DEFAULT 0,
 binding BLOB UNIQUE,receiver BLOB UNIQUE,delivered TEXT NOT NULL DEFAULT '',
 PRIMARY KEY(task,generation)
) STRICT, WITHOUT ROWID;
CREATE TRIGGER IF NOT EXISTS retire_handoff_source BEFORE DELETE ON sessions BEGIN
 UPDATE handoff_launches SET binding=NULL,receiver=NULL,delivered=''
 WHERE session IN (SELECT child.session FROM attempts parent JOIN attempts child
 ON child.task=parent.task AND child.parent=parent.attempt WHERE parent.session=OLD.id);
END;
DROP TRIGGER IF EXISTS retire_handoff_launch;
CREATE TRIGGER IF NOT EXISTS invalidate_handoff_event AFTER INSERT ON observations BEGIN
 UPDATE handoff_heads SET dirty=1 WHERE task=(SELECT task FROM attempts WHERE session=NEW.session);
END;
CREATE TRIGGER IF NOT EXISTS invalidate_handoff_dispute AFTER UPDATE OF conflict ON observations BEGIN
 UPDATE handoff_heads SET dirty=1 WHERE task=(SELECT task FROM attempts WHERE session=NEW.session);
END;
CREATE TRIGGER IF NOT EXISTS invalidate_handoff_attempt AFTER INSERT ON attempts
 WHEN NOT EXISTS (SELECT 1 FROM handoff_launches WHERE session=NEW.session) BEGIN
 UPDATE handoff_heads SET dirty=1 WHERE task=NEW.task;
END;
CREATE TRIGGER IF NOT EXISTS invalidate_handoff_gap AFTER UPDATE OF high,declined,disputed ON attempts BEGIN
 UPDATE handoff_heads SET dirty=1 WHERE task=NEW.task;
END;
CREATE TRIGGER IF NOT EXISTS retire_handoff BEFORE DELETE ON sessions BEGIN
 UPDATE handoff_heads SET dirty=1 WHERE task=(SELECT task FROM attempts WHERE session=OLD.id);
 DELETE FROM handoff_launches WHERE session=OLD.id;
 DELETE FROM checkpoints WHERE session=OLD.id;
END;
CREATE TRIGGER IF NOT EXISTS retire_handoff_task AFTER DELETE ON tasks BEGIN
 DELETE FROM handoff_heads WHERE task=OLD.id;
 DELETE FROM checkpoints WHERE task=OLD.id;
END;`
