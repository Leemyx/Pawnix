CREATE TABLE move_classification_cache (
    cache_key TEXT PRIMARY KEY,
    evidence TEXT NOT NULL,
    stored_at INTEGER NOT NULL DEFAULT (unixepoch())
);
CREATE INDEX move_classification_cache_age ON move_classification_cache(stored_at);
