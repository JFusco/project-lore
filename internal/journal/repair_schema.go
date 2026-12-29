package journal

// Only retained cases own repair receipts. Session and proposal deletion
// already retire cases, including deletion done by older registry writers.
const repairDDL = `
CREATE TABLE IF NOT EXISTS repair_checks(
 evidence INTEGER PRIMARY KEY,
 kind TEXT NOT NULL CHECK(kind IN ('exact-v1','json-layout-v1')),
 task BLOB NOT NULL CHECK(length(task)=32),
 target BLOB NOT NULL CHECK(length(target)=32),
 initial BLOB NOT NULL CHECK(length(initial)=32),
 prior_recovery INTEGER NOT NULL CHECK(prior_recovery IN (0,1)),
 origin TEXT NOT NULL CHECK(origin IN ('independent','exposed','handoff','unknown'))
) STRICT;
CREATE TRIGGER IF NOT EXISTS retire_repair AFTER DELETE ON cases BEGIN
 DELETE FROM repair_checks WHERE evidence=OLD.id;
END;`
