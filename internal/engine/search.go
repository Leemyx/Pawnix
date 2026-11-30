package engine

import (
	"context"
	"errors"
	"slices"
	"strings"
)

// Analyzer is the local search contract used by recommendation and verification code.
type Analyzer interface {
	Analyze(context.Context, Search) (Analysis, error)
}

type Search struct {
	FEN        string
	LegalMoves int
	// RootMoves restricts the search to legal UCI moves from FEN.
	RootMoves []string
	// Zero uses the current engine settings.
	Depth  int
	TimeMS int
	Lines  int
}

func (s Search) roots() (string, error) {
	if len(s.RootMoves) > min(s.LegalMoves, 16) {
		return "", errors.New("too many root moves for this search")
	}
	roots := slices.Clone(s.RootMoves)
	slices.Sort(roots)
	for i, move := range roots {
		if !uciMove.MatchString(move) || (i > 0 && roots[i-1] == move) {
			return "", errors.New("root moves must be unique UCI moves")
		}
	}
	return strings.Join(roots, " "), nil
}
