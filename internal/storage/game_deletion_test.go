package storage

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestDeleteGamesPreservesUnselectedRecordsAndDoesNotReuseIDs(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "games.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	var ids []int64
	for i := range 3 {
		game := sampleGame()
		game.Event = fmt.Sprintf("Game %d", i+1)
		result, err := store.SaveGames(ctx, []GameInput{game})
		if err != nil {
			t.Fatal(err)
		}
		id := result.FirstID
		ids = append(ids, id)
		for _, query := range []string{
			"INSERT INTO training_exercises (id, game_id, ply, style, side, solution, evidence) VALUES (?1, ?1, 0, 'Tactical', 'w', 'e2e4', '{}')",
			"INSERT INTO training_attempts (exercise_id, move, correct) VALUES (?, 'e2e4', 1)",
			"INSERT INTO training_reviews (exercise_id, level, completed, reviewed_at, due_at) VALUES (?, 1, 1, 0, 0)",
			"INSERT INTO review_metrics VALUES (?, 'w', 'opening', 1, 0, 1, 1)",
			"INSERT INTO game_reviews VALUES (?, '{}')",
			"INSERT INTO review_checkpoints VALUES (?, 'signature', 0, '{}')",
		} {
			if _, err := store.db.ExecContext(ctx, query, id); err != nil {
				t.Fatal(err)
			}
		}
	}

	countRows := func(want int) {
		t.Helper()
		for _, table := range []string{"games", "training_exercises", "training_attempts", "training_reviews", "review_metrics", "game_reviews", "review_checkpoints"} {
			var got int
			if err := store.db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&got); err != nil || got != want {
				t.Fatalf("%s row count = %d, %v; want %d", table, got, err, want)
			}
		}
	}
	unrelatedProfile := fmt.Sprintf(`{"Games":[{"game":{"id":%d}}]}`, ids[0])
	if err := store.SavePlayerProfile(ctx, unrelatedProfile); err != nil {
		t.Fatal(err)
	}
	if _, err := store.DeleteGames(ctx, []int64{ids[1], ids[2] + 100}); err == nil {
		t.Fatal("stale selection should roll back")
	}
	countRows(3)

	if count, err := store.DeleteGames(ctx, ids[1:]); err != nil || count != 2 {
		t.Fatalf("deleted %d games: %v", count, err)
	}
	countRows(1)
	page, err := store.ListGames(ctx, "", "", 0)
	if err != nil || len(page.Games) != 1 || page.Games[0].ID != ids[0] {
		t.Fatalf("expected only the unselected game: %+v, %v", page, err)
	}
	if value, err := store.Setting(ctx, PlayerProfileSetting); err != nil || value != unrelatedProfile {
		t.Fatalf("unrelated profile was lost: %q, %v", value, err)
	}
	staleProfile := fmt.Sprintf(`{"Games":[{"game":{"id":%d}}]}`, ids[2])
	if err := store.SavePlayerProfile(ctx, staleProfile); err == nil {
		t.Fatal("profile referenced a deleted game")
	}

	if count, err := store.DeleteGames(ctx, ids[:1]); err != nil || count != 1 {
		t.Fatalf("deleted %d games: %v", count, err)
	}
	countRows(0)
	if value, err := store.Setting(ctx, PlayerProfileSetting); err != nil || value != "" {
		t.Fatalf("profile still references deleted game: %q, %v", value, err)
	}
	imported, err := store.SaveGames(ctx, []GameInput{sampleGame()})
	if err != nil || imported.FirstID <= ids[2] {
		t.Fatalf("import reused an old ID: %+v, %v", imported, err)
	}
}
