package journal

// A dispatch belongs to one retained receiver, even while its callback
// binding is reserved for an explicit Continue. No envelope, intent,
// prompt, hook token or native identifier is stored here.
const deliveryDDL = `
CREATE TABLE IF NOT EXISTS first_requests(
 session INTEGER PRIMARY KEY, dispatch BLOB UNIQUE NOT NULL CHECK(length(dispatch)=32),
 state TEXT NOT NULL CHECK(state IN ('pending','empty','reference','context','offer','choose','recovery')),
 confirmed INTEGER NOT NULL DEFAULT 0 CHECK(confirmed IN (0,1))
) STRICT;
CREATE TABLE IF NOT EXISTS prompt_lessons(
 session INTEGER NOT NULL, lesson INTEGER NOT NULL, sent INTEGER NOT NULL CHECK(sent IN (0,1)),
 PRIMARY KEY(session,lesson)
) STRICT, WITHOUT ROWID;
CREATE TRIGGER IF NOT EXISTS retire_delivery AFTER DELETE ON sessions BEGIN
 DELETE FROM prompt_lessons WHERE session=OLD.id;
 DELETE FROM first_requests WHERE session=OLD.id;
END;
CREATE TRIGGER IF NOT EXISTS retire_selection AFTER DELETE ON lessons BEGIN
 DELETE FROM prompt_lessons WHERE lesson=OLD.id;
END;`
