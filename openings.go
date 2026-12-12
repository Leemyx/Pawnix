package main

import (
	"context"
	"strings"
	"time"

	"chessnexus/internal/gamepgn"
	"chessnexus/internal/intelligence"
	"github.com/corentings/chess/v2"
)

type OpeningGame struct {
	ID     int64    `json:"id"`
	Side   string   `json:"side"`
	Result string   `json:"result"`
	Moves  []string `json:"moves"`
}

// OpeningGames uses the same bounded set of completed games as the player profile.
func (app *App) OpeningGames(player string) ([]OpeningGame, error) {
	if app.storageErr != nil {
		return nil, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 15*time.Second)
	defer cancel()
	games, err := app.store.ProfileGames(ctx, player)
	if err != nil {
		return nil, err
	}
	results := make([]OpeningGame, 0, len(games))
	initial := chess.NewGame().Position().String()
	notation := chess.UCINotation{}
	for _, record := range games {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		pgn, err := app.store.GamePGN(ctx, record.ID)
		if err != nil {
			return nil, err
		}
		load, err := chess.PGN(strings.NewReader(pgn))
		if err != nil {
			continue
		}
		game := chess.NewGame(load)
		positions, moves := game.Positions(), game.Moves()
		outcome := gamepgn.Outcome(game, pgn)
		if len(moves) == 0 || positions[0].String() != initial || outcome == chess.NoOutcome {
			continue
		}
		prefix := make([]string, 0, min(24, len(moves)))
		for i, move := range moves[:min(24, len(moves))] {
			prefix = append(prefix, notation.Encode(positions[i], move))
		}
		results = append(results, OpeningGame{ID: record.ID, Side: record.Side, Result: string(outcome), Moves: prefix})
	}
	return results, ctx.Err()
}

func (app *App) OpeningMove(fen, played string) (*intelligence.Review, error) {
	return intelligence.OpeningMove(fen, played)
}

// StudyOpeningTimeline identifies the opening without scheduling engine work.
func (app *App) StudyOpeningTimeline(initial string, history []string) ([]*intelligence.Opening, error) {
	return intelligence.OpeningTimeline(initial, history)
}
