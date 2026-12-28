package journal

// All rows are private to the registry. Keep revocation with the source
// mutation, even if an earlier binary performs a replay or retires a session.
const lessonDDL = `
CREATE TABLE IF NOT EXISTS lessons(
 id INTEGER PRIMARY KEY, proposal INTEGER NOT NULL, revision INTEGER NOT NULL,
 review TEXT NOT NULL, decision TEXT NOT NULL, value TEXT NOT NULL, created INTEGER NOT NULL,
 state TEXT NOT NULL CHECK(state IN ('approved','rejected','suspended','contradicted','superseded','expired')),
 UNIQUE(proposal,revision), UNIQUE(proposal,review)
) STRICT;
CREATE UNIQUE INDEX IF NOT EXISTS current_advice ON lessons(proposal) WHERE state='approved';
CREATE TABLE IF NOT EXISTS lesson_sources(
 lesson INTEGER NOT NULL, evidence INTEGER NOT NULL,
 PRIMARY KEY(lesson,evidence)
) STRICT, WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS source_lessons ON lesson_sources(evidence);
CREATE TABLE IF NOT EXISTS lesson_receipts(
 lesson INTEGER NOT NULL, session INTEGER NOT NULL, exposure INTEGER,
 evidence INTEGER UNIQUE, PRIMARY KEY(lesson,session)
) STRICT, WITHOUT ROWID;
CREATE INDEX IF NOT EXISTS receipts_session ON lesson_receipts(session);
CREATE TABLE IF NOT EXISTS expired_lessons(
 id INTEGER PRIMARY KEY, checkout INTEGER NOT NULL, expired INTEGER NOT NULL
) STRICT;
CREATE TRIGGER IF NOT EXISTS remove_expiry AFTER DELETE ON grants BEGIN
 DELETE FROM expired_lessons WHERE checkout=OLD.checkout;
END;
CREATE TRIGGER IF NOT EXISTS remove_lesson_group AFTER DELETE ON proposals BEGIN
 DELETE FROM lessons WHERE proposal=OLD.id;
 DELETE FROM cases WHERE proposal=OLD.id;
END;
CREATE TRIGGER IF NOT EXISTS remove_lesson AFTER DELETE ON lessons BEGIN
 DELETE FROM lesson_sources WHERE lesson=OLD.id;
 DELETE FROM lesson_receipts WHERE lesson=OLD.id;
END;
CREATE TRIGGER IF NOT EXISTS forget_receipts AFTER DELETE ON sessions BEGIN
 DELETE FROM lesson_receipts WHERE session=OLD.id;
END;
CREATE TRIGGER IF NOT EXISTS expire_sources AFTER DELETE ON cases BEGIN
 UPDATE lessons SET state='expired',value='' WHERE state='approved'
   AND id IN (SELECT lesson FROM lesson_sources WHERE evidence=OLD.id);
 DELETE FROM lesson_sources WHERE evidence=OLD.id;
 DELETE FROM lesson_receipts WHERE evidence=OLD.id;
END;
CREATE TRIGGER IF NOT EXISTS dispute_lesson AFTER UPDATE OF objection ON proposals
 WHEN NEW.objection<>'' BEGIN
 UPDATE lessons SET state='contradicted',value='' WHERE proposal=NEW.id AND state='approved';
END;
CREATE TRIGGER IF NOT EXISTS contradict_lesson AFTER UPDATE OF outcome ON cases
 WHEN NEW.outcome='disputed' OR NEW.outcome='failure_persisted' BEGIN
 UPDATE lessons SET state='contradicted',value='' WHERE state='approved' AND proposal=NEW.proposal
   AND (NEW.outcome='disputed' OR id IN (SELECT lesson FROM lesson_receipts WHERE evidence=NEW.id));
END;`
