CREATE TABLE training_exercises (
    id INTEGER PRIMARY KEY,
    game_id INTEGER NOT NULL REFERENCES games(id),
    ply INTEGER NOT NULL,
    style TEXT NOT NULL,
    side TEXT NOT NULL CHECK (side IN ('w', 'b')),
    solution TEXT NOT NULL,
    evidence TEXT NOT NULL,
    UNIQUE (game_id, ply, style)
) STRICT;

CREATE TABLE training_attempts (
    id INTEGER PRIMARY KEY,
    exercise_id INTEGER NOT NULL REFERENCES training_exercises(id),
    move TEXT NOT NULL,
    correct INTEGER NOT NULL CHECK (correct IN (0, 1)),
    attempted_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
) STRICT;
