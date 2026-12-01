package storage

import "context"

type TrainingStats struct {
	Attempts     int `json:"attempts"`
	Correct      int `json:"correct"`
	Independent  int `json:"independent"`
	Assisted     int `json:"assisted"`
	Revealed     int `json:"revealed"`
	Unclassified int `json:"unclassified"`
}

func (s *Store) TrainingPlies(ctx context.Context, gameID int64, side, style string) (map[int]bool, error) {
	rows, err := s.db.QueryContext(ctx, "SELECT ply FROM training_exercises WHERE game_id = ? AND side = ? AND style = ?", gameID, side, style)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make(map[int]bool)
	for rows.Next() {
		var ply int
		if err := rows.Scan(&ply); err != nil {
			return nil, err
		}
		result[ply] = true
	}
	return result, rows.Err()
}

func (s *Store) SaveExercise(ctx context.Context, gameID int64, ply int, style, side, solution, evidence string) (int64, error) {
	var id int64
	err := s.db.QueryRowContext(ctx, `
 INSERT INTO training_exercises(game_id,ply,style,side,solution,evidence)
 VALUES (?,?,?,?,?,?)
 ON CONFLICT(game_id,ply,style) DO UPDATE SET solution=training_exercises.solution
 RETURNING id`, gameID, ply, style, side, solution, evidence).Scan(&id)
	return id, err
}

func (s *Store) ExerciseEvidence(ctx context.Context, id int64) (string, error) {
	var evidence string
	err := s.db.QueryRowContext(ctx, "SELECT evidence FROM training_exercises WHERE id = ?", id).Scan(&evidence)
	return evidence, err
}

func (s *Store) RecordTrainingAttempt(ctx context.Context, id int64, move string) (bool, error) {
	var correct bool
	err := s.db.QueryRowContext(ctx, `
 INSERT INTO training_attempts(exercise_id,move,correct)
 SELECT id,?,solution = ? FROM training_exercises WHERE id = ?
 RETURNING correct`, move, move, id).Scan(&correct)
	return correct, err
}

func (s *Store) TrainingStats(ctx context.Context) (TrainingStats, error) {
	var result TrainingStats
	err := s.db.QueryRowContext(ctx, `
 SELECT count(*),coalesce(sum(correct),0),
  count(*) FILTER (WHERE correct = 1 AND assisted = 0),
  count(*) FILTER (WHERE correct = 1 AND assisted = 1),
  (SELECT count(*) FROM training_reviews WHERE revealed = 1),
  count(*) FILTER (WHERE correct = 1 AND assisted IS NULL)
 FROM training_attempts`).
		Scan(&result.Attempts, &result.Correct, &result.Independent, &result.Assisted, &result.Revealed, &result.Unclassified)
	return result, err
}
