package storage

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"testing"
)

func sampleGame() GameInput {
	return GameInput{
		PGN:        "[White \"Ștefan_100%\"]\n[Black \"Ilya\"]\n[Result \"1-0\"]\n\n1. e4 e5 1-0",
		InitialFEN: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
		Moves:      []string{"e2e4", "e7e5"},
		White:      "Ștefan_100%",
		Black:      "Ilya",
		Event:      "Local test",
		Site:       "?",
		Round:      "1",
		PlayedOn:   "2026.11.29",
		Result:     "1-0",
	}
}

func TestUpgradeAndReopenGameLibrary(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "chess-nexus.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := old.ExecContext(ctx, settingsMigration+" INSERT INTO settings VALUES ('legacy', 'keep'); PRAGMA user_version = 1;"); err != nil {
		old.Close()
		t.Fatal(err)
	}
	if err := old.Close(); err != nil {
		t.Fatal(err)
	}

	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var oldValue string
	if err := store.db.QueryRowContext(ctx, "SELECT value FROM settings WHERE key = 'legacy'").Scan(&oldValue); err != nil || oldValue != "keep" {
		t.Fatalf("previous schema data was lost: %q, %v", oldValue, err)
	}

	game := sampleGame()
	duplicate := game
	duplicate.PGN = game.PGN + "\n{different annotations}"
	duplicate.White = "  ștefan_100% "
	result, err := store.SaveGames(ctx, []GameInput{game, duplicate})
	if err != nil || result.Added != 1 || result.Duplicates != 1 || result.FirstID == 0 {
		t.Fatalf("import = %+v, error = %v", result, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	saved, err := reopened.GamePGN(ctx, result.FirstID)
	if err != nil || saved != game.PGN {
		t.Fatalf("reopened PGN = %q, error = %v", saved, err)
	}
	page, err := reopened.ListGames(ctx, "ȘTEFAN_100%", "1-0", 0)
	if err != nil || len(page.Games) != 1 || page.Games[0].Plies != 2 {
		t.Fatalf("game search = %+v, error = %v", page, err)
	}
	checkState := func(want string) {
		t.Helper()
		page, err := reopened.ListGames(ctx, "", "completed", 0)
		if err != nil || len(page.Games) != 1 || page.Games[0].AnalysisState != want {
			t.Fatalf("analysis state should be %q: %+v, %v", want, page, err)
		}
		page, err = reopened.FilterGames(ctx, "ȘTEFAN_100%", "completed", 0, GameFilters{AnalysisState: want})
		if err != nil || len(page.Games) != 1 || page.Games[0].ID != result.FirstID {
			t.Fatalf("analysis filter %q: %+v, %v", want, page, err)
		}
	}
	checkState("pending")
	metrics := []ReviewMetrics{{Side: "w", Phase: "opening", Moves: 1}}
	if err := reopened.SaveReviewMetrics(ctx, result.FirstID, metrics); err != nil {
		t.Fatal(err)
	}
	checkState("metrics")
	if err := reopened.SaveReviewCheckpoint(ctx, result.FirstID, "test", 0, "evidence"); err != nil {
		t.Fatal(err)
	}
	checkState("started")
	if err := reopened.SaveCompletedGameReview(ctx, result.FirstID, metrics, "report"); err != nil {
		t.Fatal(err)
	}
	checkState("saved")
	page, err = reopened.FilterGames(ctx, "", "", 0, GameFilters{AnalysisState: "started"})
	if err != nil || len(page.Games) != 0 {
		t.Fatalf("completed review still matches started: %+v, %v", page, err)
	}
	for _, test := range []struct{ query, result string }{{"100_%", ""}, {"", "0-1"}, {"' OR 1=1 --", ""}} {
		page, err := reopened.ListGames(ctx, test.query, test.result, 0)
		if err != nil || len(page.Games) != 0 {
			t.Fatalf("unexpected match for %+v: %+v, %v", test, page, err)
		}
	}
}

func TestGameBatchValidationAndPagination(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "library.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	good, bad := sampleGame(), sampleGame()
	bad.Moves = []string{"invalid"}
	if _, err := store.SaveGames(ctx, []GameInput{good, bad}); err == nil {
		t.Fatal("accepted invalid batch")
	}
	page, err := store.ListGames(ctx, "", "", 0)
	if err != nil || len(page.Games) != 0 {
		t.Fatalf("partial import: %+v, %v", page, err)
	}
	games := make([]GameInput, gamePageSize+1)
	for i := range games {
		games[i] = good
		games[i].Round = fmt.Sprint(i + 1)
	}
	imported, err := store.SaveGames(ctx, games)
	if err != nil || imported.Added != len(games) {
		t.Fatalf("import = %+v, error = %v", imported, err)
	}
	page, err = store.ListGames(ctx, "", "", 0)
	if err != nil || !page.HasMore || len(page.Games) != gamePageSize {
		t.Fatalf("first page = %+v, error = %v", page, err)
	}
	next, err := store.ListGames(ctx, "", "", gamePageSize)
	if err != nil || next.HasMore || len(next.Games) != 1 || next.Games[0].ID != imported.FirstID {
		t.Fatalf("next page = %+v, error = %v", next, err)
	}
}

func TestImportFiltersPreserveDeduplication(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "filters.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	game := sampleGame()
	game.PGN = "[WhiteElo \"1800\"]\n[BlackElo \"1300\"]\n" + game.PGN
	original, err := store.SaveGames(ctx, []GameInput{game})
	if err != nil || original.Added != 1 {
		t.Fatalf("original = %+v, %v", original, err)
	}
	game.TimeClass = "rapid"
	repeat, err := store.SaveGames(ctx, []GameInput{game})
	if err != nil || repeat.Duplicates != 1 || repeat.FirstID != original.FirstID {
		t.Fatalf("duplicate = %+v, %v", repeat, err)
	}
	filters := GameFilters{Player: "ilya", Side: "black", DateFrom: "2026-11-28", DateTo: "2026-11-29", MinRating: 1200, MaxRating: 1400, TimeClass: "rapid"}
	page, err := store.FilterGames(ctx, "", "1-0", 0, filters)
	if err != nil || len(page.Games) != 1 || page.Games[0].ID != original.FirstID {
		t.Fatalf("filtered page = %+v, %v", page, err)
	}
	filters.MinRating, filters.MaxRating = 1700, 1900
	page, err = store.FilterGames(ctx, "", "1-0", 0, filters)
	if err != nil || len(page.Games) != 0 {
		t.Fatalf("wrong side rating = %+v, %v", page, err)
	}
}

func TestLibraryPlatformFilters(t *testing.T) {
	ctx := t.Context()
	store, err := Open(ctx, filepath.Join(t.TempDir(), "sources.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	game := sampleGame()
	for _, platform := range []string{"chesscom", "lichess"} {
		for _, id := range []string{"1", "2", "1"} {
			_, err := store.SaveExternalChessGame(ctx, platform, ExternalChessGame{GameInput: game, ID: id, URL: "https://example.test/" + platform + id})
			if err != nil {
				t.Fatal(err)
			}
		}
	}
	legacy := sampleGame()
	legacy.Site = "Chess.com"
	legacy.PGN = "[Site \"Chess.com\"]\n" + legacy.PGN
	local := sampleGame()
	local.Site = "Home"
	if _, err := store.SaveGames(ctx, []GameInput{legacy, local}); err != nil {
		t.Fatal(err)
	}
	for platform, n := range map[string]int{"": 6, "chesscom": 3, "lichess": 2, "local": 1} {
		page, err := store.FilterGames(ctx, "", "completed", 0, GameFilters{Platform: platform, AnalysisState: "pending"})
		if err != nil || len(page.Games) != n {
			t.Fatalf("%s: %d, %v", platform, len(page.Games), err)
		}
		for _, g := range page.Games {
			if platform != "" && g.Platform != platform {
				t.Fatalf("mixed platform %v", g)
			}
		}
	}
}
