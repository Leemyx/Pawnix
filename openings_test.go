package main

import (
	"path/filepath"
	"testing"

	"chessnexus/internal/storage"
	"github.com/corentings/chess/v2"
)

func TestOpeningGamesUseCompletedStandardGamesAndPlayerColor(t *testing.T) {
	ctx := t.Context()
	store, err := storage.Open(ctx, filepath.Join(t.TempDir(), "openings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	app := App{ctx: ctx, store: store}
	fen := chess.NewGame().Position().String()
	base := storage.GameInput{InitialFEN: fen, White: "Opponent", Black: "Learner", Result: "0-1",
		Moves: []string{"e2e4", "c7c5"}, PGN: "[Result \"0-1\"]\n\n1. e4 c5 0-1"}
	active := base
	active.Result, active.PGN = "*", "1. e4 c5 *"
	other := base
	other.Black = "Someone else"
	if _, err := store.SaveGames(ctx, []storage.GameInput{base, active, other}); err != nil {
		t.Fatal(err)
	}
	found, err := app.OpeningGames("learner")
	if err != nil || len(found) != 1 || found[0].Side != "b" || found[0].Result != "0-1" || found[0].Moves[1] != "c7c5" {
		t.Fatalf("opening games: %+v, %v", found, err)
	}
}
