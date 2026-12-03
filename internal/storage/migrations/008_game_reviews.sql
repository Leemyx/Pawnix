CREATE TABLE game_reviews (
    game_id INTEGER PRIMARY KEY REFERENCES games(id),
    report TEXT NOT NULL CHECK (length(report) > 0)
) STRICT;
