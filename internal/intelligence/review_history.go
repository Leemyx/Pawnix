package intelligence

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/corentings/chess/v2"
)

type reviewHistoryKey struct{}

func WithPriorChance(ctx context.Context, previous *ExpectedPoints) context.Context {
	return context.WithValue(ctx, priorMovePointsKey{}, previous)
}

type reviewHistory struct {
	start, root string
	moves       []string
}

func withGameHistory(ctx context.Context, positions []*chess.Position, moves []*chess.Move, ply int) context.Context {
	history := reviewHistory{start: positions[0].String(), root: positions[ply].String(), moves: make([]string, ply)}
	for i, move := range moves[:ply] {
		history.moves[i] = uci.Encode(positions[i], move)
	}
	return context.WithValue(ctx, reviewHistoryKey{}, history)
}

// ReviewPositionWithHistory reconstructs the position before the played move.
func (d *Detector) ReviewPositionWithHistory(ctx context.Context, fen, played, initial string, history []string) (Review, error) {
	if len(history) > 2048 {
		return Review{}, errors.New("position history is too long")
	}
	setup, err := chess.FEN(initial)
	if err != nil {
		return Review{}, err
	}
	expected, err := chess.FEN(fen)
	if err != nil {
		return Review{}, err
	}
	game := chess.NewGame(setup)
	for _, name := range history {
		if err := ctx.Err(); err != nil {
			return Review{}, err
		}
		if err := game.PushNotationMove(name, uci, nil); err != nil {
			return Review{}, err
		}
	}
	root := game.Position()
	supplied := chess.NewGame(expected).Position()
	if openingPosition(root) != openingPosition(supplied) ||
		strings.Fields(root.String())[4] != strings.Fields(supplied.String())[4] {
		return Review{}, errors.New("position history does not reach the supplied position")
	}
	positions, moves := game.Positions(), game.Moves()
	ctx = context.WithValue(ctx, bookEligibilityKey{}, bookPrefix(positions, moves))
	return d.review(withGameHistory(ctx, positions, moves, len(history)), root, played)
}

func withHistoryContinuation(ctx context.Context, pos *chess.Position, move chess.Move, child *chess.Position) context.Context {
	history, ok := ctx.Value(reviewHistoryKey{}).(reviewHistory)
	if !ok || history.root != pos.String() {
		return ctx
	}
	history.root = child.String()
	history.moves = append(slices.Clone(history.moves), uci.Encode(pos, &move))
	return context.WithValue(ctx, reviewHistoryKey{}, history)
}
