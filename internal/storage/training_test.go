package storage

import (
	"path/filepath"
	"testing"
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
