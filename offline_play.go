package main

import (
	"errors"
	"time"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

// OfflineMove is used only by the local opponent and its training hints.
func (app *App) OfflineMove(id, fen string, level int) (string, error) {
	if level < 1 || level > 5 {
		return "", errors.New("select a difficulty from 1 to 5")
	}
	setup, err := chess.FEN(fen)
	if err != nil {
		return "", err
	}
	pos := chess.NewGame(setup).Position()
	legal := make(map[string]bool)
	for move := range pos.ValidMovesIter {
		legal[chess.UCINotation{}.Encode(pos, &move)] = true
	}
	if len(legal) == 0 {
		return "", errors.New("the position has no legal moves")
	}
	ctx, done, err := app.startStudyTask(id, 15*time.Second, true)
	if err != nil {
		return "", err
	}
	defer done()
	depths := [...]int{6, 8, 10, 13, 18}
	times := [...]int{300, 450, 650, 900, 1500}
	lines := 1
	if level <= 3 {
		lines = min(4, len(legal))
	}
	result, err := app.engine.Analyze(ctx, engine.Search{FEN: fen, LegalMoves: len(legal),
		Depth: depths[level-1], TimeMS: times[level-1], Lines: lines})
	if err != nil {
		return "", err
	}
	move := opponentChoice(result.Lines, pos.Turn() == chess.Black, level)
	if !legal[move] {
		return "", errors.New("Stockfish did not provide a legal move")
	}
	return move, nil
}

func opponentChoice(lines []engine.Line, black bool, level int) string {
	if len(lines) == 0 || len(lines[0].Moves) == 0 {
		return ""
	}
	best := lines[0]
	selected := best.Moves[0]
	if level > 3 || best.Score.Kind != "cp" {
		return selected
	}
	budget := [...]int{140, 85, 35}
	sign := 1
	if black {
		sign = -1
	}
	for _, line := range lines[1:] {
		if line.Depth != best.Depth || line.Score.Kind != "cp" || len(line.Moves) == 0 {
			continue
		}
		loss := (best.Score.Value - line.Score.Value) * sign
		if loss >= 0 && loss <= budget[level-1] {
			selected = line.Moves[0]
		}
	}
	return selected
}
