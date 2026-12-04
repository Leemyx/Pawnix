package storage

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRestoreReplacesLibraryAndRetainsSafetyCopy(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	live, err := Open(ctx, filepath.Join(dir, "live.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { live.Close() }()
	game, err := live.SaveGames(ctx, []GameInput{sampleGame()})
	if err != nil {
		t.Fatal(err)
	}
	if err := live.SaveReviewCheckpoint(ctx, game.FirstID, "depth", 0, "old checkpoint"); err != nil {
		t.Fatal(err)
	}
	for _, query := range []string{
		"INSERT INTO game_reviews VALUES (?, '{}')",
		"INSERT INTO review_metrics VALUES (?, 'w', 'opening', 1, 0, 1, 1)",
		"INSERT INTO training_exercises (id,game_id,ply,style,side,solution,evidence) VALUES (?1,?1,0,'Best','w','e2e4','{}')",
		"INSERT INTO training_attempts (exercise_id,move,correct,assisted) VALUES (?,'e2e4',1,0)",
		"INSERT INTO training_reviews (exercise_id,level,completed,reviewed_at,due_at,revealed) VALUES (?,1,1,0,1,0)",
	} {
		if _, err := live.db.ExecContext(ctx, query, game.FirstID); err != nil {
			t.Fatal(err)
		}
	}
	if err := live.SaveSetting(ctx, "example", "from backup"); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(dir, "source ' copy.db")
	if err := live.ExportBackup(ctx, source); err != nil {
		t.Fatal(err)
	}
	newGame := sampleGame()
	newGame.Event = "Added after backup"
	added, err := live.SaveGames(ctx, []GameInput{newGame})
	if err != nil {
		t.Fatal(err)
	}
	if err := live.SaveSetting(ctx, "example", "current"); err != nil {
		t.Fatal(err)
	}
	for _, table := range []string{"training_attempts", "training_reviews", "training_exercises", "review_metrics", "game_reviews", "review_checkpoints"} {
		if _, err := live.db.ExecContext(ctx, "DELETE FROM "+table); err != nil {
			t.Fatal(err)
		}
	}
	if err := live.StageRestore(ctx, live.path); err == nil {
		t.Fatal("staged the open library")
	}
	if err := live.StageRestore(ctx, source); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(source); err != nil {
		t.Fatal(err)
	}
	if _, err := live.GamePGN(ctx, added.FirstID); err != nil {
		t.Fatalf("staging modified live library: %v", err)
	}
	path := live.path
	if err := live.Close(); err != nil {
		t.Fatal(err)
	}
	live, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	safety, err := live.ApplyPendingRestore(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := live.Setting(ctx, "example"); err != nil || got != "from backup" {
		t.Fatalf("restored setting = %q, %v", got, err)
	}
	if count, err := live.ReviewCheckpointCount(ctx, game.FirstID, "depth"); err != nil || count != 1 {
		t.Fatalf("restored checkpoints = %d, %v", count, err)
	}
	for _, table := range []string{"training_attempts", "training_reviews", "training_exercises", "review_metrics", "game_reviews"} {
		var count int
		if err := live.db.QueryRowContext(ctx, "SELECT count(*) FROM "+table).Scan(&count); err != nil || count != 1 {
			t.Fatalf("restored %s = %d, %v", table, count, err)
		}
	}
	if page, err := live.ListGames(ctx, "", "", 0); err != nil || len(page.Games) != 1 || page.Games[0].ID != game.FirstID {
		t.Fatalf("restored games = %+v, %v", page, err)
	}
	if got, err := InspectBackup(ctx, safety); err != nil || got.Games != 2 {
		t.Fatalf("safety backup = %+v, %v", got, err)
	}
	if next, err := live.SaveGames(ctx, []GameInput{newGame}); err != nil || next.FirstID <= added.FirstID {
		t.Fatalf("discarded ID was reused: %+v, %v", next, err)
	}
	if second, err := live.ApplyPendingRestore(ctx); second != "" || err != nil {
		t.Fatalf("restore replayed: %q, %v", second, err)
	}
}

func TestRestoreRollsBackOnIncompatibleBackupRecord(t *testing.T) {
	ctx := t.Context()
	dir := t.TempDir()
	live, err := Open(ctx, filepath.Join(dir, "live.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer live.Close()
	if _, err := live.SaveGames(ctx, []GameInput{sampleGame()}); err != nil {
		t.Fatal(err)
	}
	if err := live.SaveSetting(ctx, "example", "keep"); err != nil {
		t.Fatal(err)
	}
	// This file passes a SQLite integrity check but its relaxed table permits
	// a row that violates the actual application's result constraint.
	source, err := Open(ctx, filepath.Join(dir, "incompatible.db"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := source.db.ExecContext(ctx, `DROP TABLE games;
		CREATE TABLE games (id INTEGER PRIMARY KEY,fingerprint,pgn,white,black,event,played_on,search_text,result,plies,time_class);
		INSERT INTO games VALUES (1,'fingerprint','pgn','w','b','event','date','','invalid',1,'');`); err != nil {
		source.Close()
		t.Fatal(err)
	}
	if err := source.Close(); err != nil {
		t.Fatal(err)
	}
	if err := live.StageRestore(ctx, source.path); err != nil {
		t.Fatal(err)
	}
	safety, err := live.ApplyPendingRestore(ctx)
	if err == nil || !strings.Contains(err.Error(), "restore games") || safety == "" {
		t.Fatalf("expected rollback with safety copy: %q, %v", safety, err)
	}
	if got, err := live.Setting(ctx, "example"); err != nil || got != "keep" {
		t.Fatalf("setting changed: %q, %v", got, err)
	}
	if page, err := live.ListGames(ctx, "", "", 0); err != nil || len(page.Games) != 1 || page.Games[0].White != sampleGame().White {
		t.Fatalf("live games changed: %+v, %v", page, err)
	}
	if _, err := os.Stat(live.path + pendingRestoreSuffix); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("failed restore would retry on next launch: %v", err)
	}
}
