package storage

import (
	"fmt"
	"path/filepath"
	"testing"
)

func TestProfileGamesUsesCompletedGamesPlayerSideAndChronology(t *testing.T) {
	store, err := Open(t.Context(), filepath.Join(t.TempDir(), "profile.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var games []GameInput
	for i := range 41 {
		game := sampleGame()
		game.White, game.Black = "Other", "Player"
		if i%2 == 0 {
			game.White, game.Black = game.Black, game.White
		}
		game.PlayedOn = fmt.Sprintf("2025.%02d.%02d", i/28+1, i%28+1)
		games = append(games, game)
	}
	unfinished, ambiguous := sampleGame(), sampleGame()
	unfinished.White, unfinished.Result = "Player", "*"
	ambiguous.White, ambiguous.Black = "Player", "Player"
	games = append(games, unfinished, ambiguous)
	if _, err := store.SaveGames(t.Context(), games); err != nil {
		t.Fatal(err)
	}
	result, err := store.ProfileGames(t.Context(), " player ")
	if err != nil || len(result) != 40 {
		t.Fatalf("games = %+v, %v", result, err)
	}
	if result[0].Date != "2025.02.13" || result[0].Side != "w" || result[1].Side != "b" ||
		result[len(result)-1].Date != "2025.01.02" {
		t.Fatalf("games = %+v", result)
	}
}
