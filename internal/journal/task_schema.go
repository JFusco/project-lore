package journal

// A task owns the original observation, independent of offers and producer
// sessions. Keep it until the last associated session is forgotten.
const taskDDL = `
CREATE TABLE IF NOT EXISTS conversation_grants(
 checkout INTEGER PRIMARY KEY, generation INTEGER NOT NULL
) STRICT;
CREATE TRIGGER IF NOT EXISTS retire_conversations AFTER DELETE ON grants BEGIN
 DELETE FROM conversation_grants WHERE checkout=OLD.checkout;
END;
CREATE TABLE IF NOT EXISTS tasks(
 id INTEGER PRIMARY KEY, checkout INTEGER NOT NULL, lineage BLOB UNIQUE NOT NULL,
 base BLOB NOT NULL, rule BLOB, before BLOB, transition BLOB
) STRICT;
CREATE TABLE IF NOT EXISTS attempts(
 session INTEGER PRIMARY KEY, task INTEGER NOT NULL, attempt INTEGER UNIQUE NOT NULL,
 parent INTEGER NOT NULL, dispatch BLOB UNIQUE NOT NULL, declined INTEGER NOT NULL DEFAULT 0,
 disputed INTEGER NOT NULL DEFAULT 0, high INTEGER NOT NULL DEFAULT 0, turn INTEGER NOT NULL DEFAULT 0
) STRICT;
CREATE INDEX IF NOT EXISTS by_task ON attempts(task);
CREATE TABLE IF NOT EXISTS exchanges(
 id INTEGER PRIMARY KEY, session INTEGER NOT NULL, turn INTEGER NOT NULL,
 identity BLOB NOT NULL, context BLOB NOT NULL, request BLOB, reply BLOB,
 disputed INTEGER NOT NULL DEFAULT 0, UNIQUE(session,identity)
) STRICT;
CREATE TABLE IF NOT EXISTS exchange_activity(
 session INTEGER PRIMARY KEY, received_ms INTEGER NOT NULL
) STRICT;
CREATE TRIGGER IF NOT EXISTS retire_exchange_activity AFTER DELETE ON sessions BEGIN
 DELETE FROM exchange_activity WHERE session=OLD.id;
END;
CREATE TRIGGER IF NOT EXISTS retire_attempt AFTER DELETE ON sessions BEGIN
 DELETE FROM exchanges WHERE session=OLD.id;
 DELETE FROM tasks WHERE id=(SELECT task FROM attempts WHERE session=OLD.id)
 AND NOT EXISTS (SELECT 1 FROM attempts WHERE task=tasks.id AND session<>OLD.id);
 DELETE FROM attempts WHERE session=OLD.id;
END;`

// Scoped to the live session. Only fingerprints and local ordinals survive.
const callbackDDL = `
CREATE TABLE IF NOT EXISTS callback_positions(
 session INTEGER NOT NULL, identifier BLOB NOT NULL, seq INTEGER NOT NULL, turn INTEGER NOT NULL,
 PRIMARY KEY(session, identifier)
) STRICT, WITHOUT ROWID;
CREATE TRIGGER IF NOT EXISTS retire_callbacks AFTER DELETE ON sessions BEGIN
 DELETE FROM callback_positions WHERE session=OLD.id;
END;`
