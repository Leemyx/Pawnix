package storage

import (
	"context"
	"time"
)

type TrainingSkill struct {
	Style     string `json:"style"`
	Total     int    `json:"total"`
	Due       int    `json:"due"`
	Mastered  int    `json:"mastered"`
	Practiced int    `json:"practiced"`
}

// ExerciseLossThreshold uses larger, easier-to-spot errors while a skill is new.
func (s TrainingSkill) ExerciseLossThreshold() int {
	if s.Practiced < 3 {
		return 100
	}
	if s.Mastered*2 >= s.Practiced {
		return 75
	}
	return 150
}

type TrainingPlan struct {
	Today  int             `json:"today"`
	Week   int             `json:"week"`
	Skills []TrainingSkill `json:"skills"`
}

const latestReview = `
 LEFT JOIN training_reviews r ON r.id = (
	SELECT id FROM training_reviews WHERE exercise_id = e.id ORDER BY id DESC LIMIT 1
 )`

func (s *Store) DueTrainingExercise(ctx context.Context, style string, now time.Time) (int64, string, error) {
	var id int64
	var evidence string
	err := s.db.QueryRowContext(ctx, `
 SELECT e.id,e.evidence FROM training_exercises e`+latestReview+`
 WHERE (? = '' OR e.style = ?) AND (r.id IS NULL OR r.due_at <= ?)
 ORDER BY r.id IS NULL, r.due_at, e.id LIMIT 1`, style, style, now.Unix()).Scan(&id, &evidence)
	return id, evidence, err
}

// SaveTrainingResult records the move and review together. An empty move means reveal.
func (s *Store) SaveTrainingResult(ctx context.Context, id int64, move string, correct, assisted bool, now time.Time) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if move != "" {
		if _, err := tx.ExecContext(ctx, "INSERT INTO training_attempts(exercise_id,move,correct,assisted) VALUES (?,?,?,?)", id, move, correct, assisted); err != nil {
			return err
		}
	}
	var level int
	var due int64
	if err := tx.QueryRowContext(ctx, `
 SELECT coalesce(r.level,0), coalesce(r.due_at,0) FROM training_exercises e`+latestReview+` WHERE e.id = ?`, id).Scan(&level, &due); err != nil {
		return err
	}
	if correct && !assisted {
		if due > now.Unix() {
			return tx.Commit()
		}
		level = min(level+1, 4)
	} else {
		level = 0
	}
	intervals := [...]time.Duration{10 * time.Minute, 24 * time.Hour, 72 * time.Hour, 7 * 24 * time.Hour, 14 * 24 * time.Hour}
	if _, err := tx.ExecContext(ctx, `
 INSERT INTO training_reviews(exercise_id,level,completed,reviewed_at,due_at,revealed) VALUES (?,?,?,?,?,?)`,
		id, level, correct || move == "", now.Unix(), now.Add(intervals[level]).Unix(), move == ""); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Store) GetTrainingPlan(ctx context.Context, now time.Time) (TrainingPlan, error) {
	plan := TrainingPlan{Skills: []TrainingSkill{}}
	start := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	week := start.AddDate(0, 0, -(int(start.Weekday())+6)%7)
	if err := s.db.QueryRowContext(ctx, `
 SELECT count(DISTINCT CASE WHEN reviewed_at >= ? THEN exercise_id END),count(DISTINCT exercise_id)
 FROM training_reviews WHERE completed = 1 AND reviewed_at >= ? AND reviewed_at <= ?`, start.Unix(), week.Unix(), now.Unix()).
		Scan(&plan.Today, &plan.Week); err != nil {
		return plan, err
	}
	rows, err := s.db.QueryContext(ctx, `
 SELECT e.style,count(*),sum(r.id IS NULL OR r.due_at <= ?),sum(coalesce(r.level,0) = 4),count(r.id)
 FROM training_exercises e`+latestReview+`
 GROUP BY e.style ORDER BY sum(coalesce(r.level,0) = 0 AND (r.id IS NULL OR r.due_at <= ?)) DESC,
 3 DESC, sum(coalesce(r.level,0)) * 1.0 / count(*), e.style`, now.Unix(), now.Unix())
	if err != nil {
		return plan, err
	}
	defer rows.Close()
	for rows.Next() {
		var skill TrainingSkill
		if err := rows.Scan(&skill.Style, &skill.Total, &skill.Due, &skill.Mastered, &skill.Practiced); err != nil {
			return plan, err
		}
		plan.Skills = append(plan.Skills, skill)
	}
	return plan, rows.Err()
}
