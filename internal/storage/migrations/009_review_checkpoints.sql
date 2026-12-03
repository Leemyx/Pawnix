CREATE TABLE review_checkpoints (
    game_id INTEGER NOT NULL REFERENCES games(id),
    signature TEXT NOT NULL,
    ply INTEGER NOT NULL CHECK (ply BETWEEN 0 AND 2047),
    evidence TEXT NOT NULL,
    PRIMARY KEY (game_id, signature, ply)
) STRICT;
