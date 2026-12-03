package storage

import (
	"context"
	"time"
)

type TrainingPeriod struct {
	Attempts    int `json:"attempts"`
	Independent int `json:"independent"`
	Assisted    int `json:"assisted"`
	Revealed    int `json:"revealed"`
}

type TrainingHistory struct {
	Previous TrainingPeriod `json:"previous"`
	Recent   TrainingPeriod `json:"recent"`
}

func (s *Store) TrainingHistory(ctx context.Context, now time.Time) (TrainingHistory, error) {
	const timestamp = "2006-01-02 15:04:05"
	end := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	recent := end.AddDate(0, 0, -14)
	previous := recent.AddDate(0, 0, -14)
	rows, err := s.db.QueryContext(ctx, `
 WITH periods (id, start_text, end_text, start_unix, end_unix) AS (
   VALUES (0, ?1, ?2, ?4, ?5), (1, ?2, ?3, ?5, ?6)
 )
 SELECT p.id, count(a.id),
   count(*) FILTER (WHERE a.correct = 1 AND a.assisted = 0),
   count(*) FILTER (WHERE a.correct = 1 AND a.assisted = 1),
   (SELECT count(*) FROM training_reviews r
    WHERE r.revealed = 1 AND r.reviewed_at >= p.start_unix AND r.reviewed_at < p.end_unix)
 FROM periods p LEFT JOIN training_attempts a
   ON a.attempted_at >= p.start_text AND a.attempted_at < p.end_text AND a.assisted IS NOT NULL
 GROUP BY p.id`, previous.UTC().Format(timestamp), recent.UTC().Format(timestamp), end.UTC().Format(timestamp),
		previous.Unix(), recent.Unix(), end.Unix())
	if err != nil {
		return TrainingHistory{}, err
	}
	defer rows.Close()
	var result TrainingHistory
	for rows.Next() {
		var id int
		var period TrainingPeriod
		if err := rows.Scan(&id, &period.Attempts, &period.Independent, &period.Assisted, &period.Revealed); err != nil {
			return TrainingHistory{}, err
		}
		if id == 0 {
			result.Previous = period
		} else {
			result.Recent = period
		}
	}
	return result, rows.Err()
}
