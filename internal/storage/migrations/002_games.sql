CREATE TABLE games (
    id INTEGER PRIMARY KEY,
    fingerprint TEXT NOT NULL UNIQUE,
    pgn TEXT NOT NULL,
    white TEXT NOT NULL,
    black TEXT NOT NULL,
    event TEXT NOT NULL,
    played_on TEXT NOT NULL,
    search_text TEXT NOT NULL,
    result TEXT NOT NULL CHECK (result IN ('*', '1-0', '0-1', '1/2-1/2')),
    plies INTEGER NOT NULL CHECK (plies >= 0)
) STRICT;

CREATE INDEX games_result_id ON games (result, id DESC);
