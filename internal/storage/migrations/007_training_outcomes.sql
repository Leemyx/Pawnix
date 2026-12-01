ALTER TABLE training_attempts ADD COLUMN assisted INTEGER CHECK (assisted IN (0, 1));
ALTER TABLE training_reviews ADD COLUMN revealed INTEGER CHECK (revealed IN (0, 1));
