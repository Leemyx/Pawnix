package storage

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestTrainingPersistsAttempts(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "library.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	game, err := db.SaveGames(ctx, []GameInput{sampleGame()})
	if err != nil {
		t.Fatal(err)
	}
	id, err := db.SaveExercise(ctx, game.FirstID, 0, "Tactical", "w", "e2e4", "evidence")
	if err != nil {
		t.Fatal(err)
	}
	if correct, err := db.RecordTrainingAttempt(ctx, id, "d2d4"); err != nil || correct {
		t.Fatalf("wrong attempt %t %v", correct, err)
	}
	if correct, err := db.RecordTrainingAttempt(ctx, id, "e2e4"); err != nil || !correct {
		t.Fatalf("correct attempt %t %v", correct, err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	got, err := db.TrainingStats(ctx)
	if err != nil || got.Attempts != 2 || got.Correct != 1 {
		t.Fatalf("training stats %+v %v", got, err)
	}
	plies, err := db.TrainingPlies(ctx, game.FirstID, "w", "Tactical")
	if err != nil || !plies[0] {
		t.Fatalf("saved plies %v %v", plies, err)
	}
}

func TestTrainingHistoryUsesLocalDaysAndRecordedAssistance(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "history.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	game, err := db.SaveGames(ctx, []GameInput{sampleGame()})
	if err != nil {
		t.Fatal(err)
	}
	id, err := db.SaveExercise(ctx, game.FirstID, 0, "Best", "w", "e2e4", "evidence")
	if err != nil {
		t.Fatal(err)
	}
	const insert = `INSERT INTO training_attempts(exercise_id,move,correct,assisted,attempted_at) VALUES (?, 'e2e4', ?, ?, ?)`
	for _, attempt := range []struct {
		at       string
		correct  int
		assisted any
	}{
		{"2026-11-05 21:59:59", 1, 0},
		{"2026-11-05 22:00:00", 1, 0},
		{"2026-11-19 22:00:00", 1, 0},
		{"2026-11-19 22:00:01", 1, 1},
		{"2026-11-19 22:00:02", 0, 0},
		{"2026-11-19 22:00:03", 1, nil},
		{"2026-12-03 22:00:00", 1, 0},
	} {
		if _, err := db.db.ExecContext(ctx, insert, id, attempt.correct, attempt.assisted, attempt.at); err != nil {
			t.Fatal(err)
		}
	}
	location := time.FixedZone("UTC+2", 2*60*60)
	boundary := time.Date(2026, time.November, 20, 0, 0, 0, 0, location)
	if err := db.SaveTrainingResult(ctx, id, "", false, false, boundary); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, time.December, 3, 12, 0, 0, 0, location)
	want := TrainingHistory{Previous: TrainingPeriod{Attempts: 1, Independent: 1},
		Recent: TrainingPeriod{Attempts: 3, Independent: 1, Assisted: 1, Revealed: 1}}
	if got, err := db.TrainingHistory(ctx, now); err != nil || got != want {
		t.Fatalf("history = %+v, %v; want %+v", got, err, want)
	}
}

func TestTrainingOutcomesUpgradePreservesUnknownHistory(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "legacy-training.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Close()
	for _, migration := range migrations[:6] {
		if _, err := raw.ExecContext(ctx, migration); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := raw.ExecContext(ctx, "PRAGMA user_version = 6"); err != nil {
		t.Fatal(err)
	}
	legacy := &Store{db: raw, path: path}
	game, err := legacy.SaveGames(ctx, []GameInput{sampleGame()})
	if err != nil {
		t.Fatal(err)
	}
	id, err := legacy.SaveExercise(ctx, game.FirstID, 0, "Best", "w", "e2e4", "evidence")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = legacy.RecordTrainingAttempt(ctx, id, "e2e4"); err != nil {
		t.Fatal(err)
	}
	if _, err = raw.ExecContext(ctx, "INSERT INTO training_reviews(exercise_id,level,completed,reviewed_at,due_at) VALUES (?,0,1,1,2)", id); err != nil {
		t.Fatal(err)
	}
	if err = raw.Close(); err != nil {
		t.Fatal(err)
	}

	upgraded, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer upgraded.Close()
	now := time.Now()
	for _, result := range []struct {
		move              string
		correct, assisted bool
	}{
		{"e2e4", true, false},
		{"e2e4", true, true},
		{"d2d4", false, true},
		{"", false, true},
	} {
		if err := upgraded.SaveTrainingResult(ctx, id, result.move, result.correct, result.assisted, now); err != nil {
			t.Fatal(err)
		}
	}
	want := TrainingStats{Attempts: 4, Correct: 3, Independent: 1, Assisted: 1, Revealed: 1, Unclassified: 1}
	if got, err := upgraded.TrainingStats(ctx); err != nil || got != want {
		t.Fatalf("training outcomes = %+v, %v; want %+v", got, err, want)
	}
}

func TestTrainingScheduleMasteryAndReset(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "schedule.db")
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	game, err := db.SaveGames(ctx, []GameInput{sampleGame()})
	if err != nil {
		t.Fatal(err)
	}
	id, err := db.SaveExercise(ctx, game.FirstID, 0, "Tactical", "w", "e2e4", "evidence")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 11, 30, 12, 0, 0, 0, time.Local)
	assertDue := func(at time.Time, want bool) {
		t.Helper()
		got, _, err := db.DueTrainingExercise(ctx, "Tactical", at)
		if (want && (err != nil || got != id)) || (!want && !errors.Is(err, sql.ErrNoRows)) {
			t.Fatalf("due = %v, id = %d, err = %v at %s", want, got, err, at)
		}
	}
	record := func(move string, correct, assisted bool) {
		t.Helper()
		if err := db.SaveTrainingResult(ctx, id, move, correct, assisted, now); err != nil {
			t.Fatal(err)
		}
	}
	assertDue(now, true)
	for _, interval := range []time.Duration{24 * time.Hour, 72 * time.Hour, 7 * 24 * time.Hour, 14 * 24 * time.Hour} {
		record("d2d4", true, false)
		record("d2d4", true, false) // early retries cannot advance mastery
		assertDue(now.Add(interval-time.Second), false)
		now = now.Add(interval)
		assertDue(now, true)
	}
	plan, err := db.GetTrainingPlan(ctx, now)
	if err != nil || len(plan.Skills) != 1 || plan.Skills[0].Mastered != 1 {
		t.Fatalf("plan: %+v, %v", plan, err)
	}
	record("d2d4", false, false)
	plan, err = db.GetTrainingPlan(ctx, now)
	if err != nil || plan.Today != 0 || plan.Skills[0].Mastered != 0 {
		t.Fatalf("plan after error: %+v, %v", plan, err)
	}
	assertDue(now, false)
	now = now.Add(10 * time.Minute)
	assertDue(now, true)
	record("", false, true)
	record("e2e4", true, true)
	plan, err = db.GetTrainingPlan(ctx, now)
	if err != nil || plan.Today != 1 || plan.Week != 1 || plan.Skills[0].Mastered != 0 {
		t.Fatalf("plan after assisted review: %+v, %v", plan, err)
	}
}

func TestTrainingDifficultyUsesPracticeAndMastery(t *testing.T) {
	for _, test := range []struct {
		skill TrainingSkill
		want  int
	}{
		{TrainingSkill{Practiced: 2}, 100},
		{TrainingSkill{Practiced: 4, Mastered: 1}, 150},
		{TrainingSkill{Practiced: 4, Mastered: 2}, 75},
	} {
		if got := test.skill.ExerciseLossThreshold(); got != test.want {
			t.Errorf("threshold for %+v = %d, want %d", test.skill, got, test.want)
		}
	}
}
