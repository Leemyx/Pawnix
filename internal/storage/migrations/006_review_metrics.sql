CREATE TABLE review_metrics (
    game_id INTEGER NOT NULL REFERENCES games(id),
    side TEXT NOT NULL CHECK (side IN ('w', 'b')),
    phase TEXT NOT NULL CHECK (phase IN ('opening', 'middlegame', 'endgame')),
    moves INTEGER NOT NULL CHECK (moves > 0),
    blunders INTEGER NOT NULL CHECK (blunders BETWEEN 0 AND moves),
    scored INTEGER NOT NULL CHECK (scored BETWEEN 0 AND moves),
    quality REAL NOT NULL CHECK (quality >= 0),
    PRIMARY KEY (game_id, side, phase)
) STRICT;
