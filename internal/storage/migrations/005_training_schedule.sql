CREATE TABLE training_reviews (
    id INTEGER PRIMARY KEY,
    exercise_id INTEGER NOT NULL REFERENCES training_exercises(id),
    level INTEGER NOT NULL CHECK (level BETWEEN 0 AND 4),
    completed INTEGER NOT NULL CHECK (completed IN (0, 1)),
    reviewed_at INTEGER NOT NULL,
    due_at INTEGER NOT NULL
) STRICT;

CREATE INDEX training_reviews_exercise ON training_reviews(exercise_id, id DESC);
CREATE INDEX training_reviews_date ON training_reviews(reviewed_at);
