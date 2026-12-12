package intelligence

import (
	"context"
	"embed"
	"errors"
	"strings"
	"sync"

	"github.com/corentings/chess/v2"
)

//go:embed openingdata/*.tsv
var openingFiles embed.FS

type Opening struct {
	ECO  string `json:"eco"`
	Name string `json:"name"`
}

type openingEntry struct {
	opening Opening
	plies   int
}

var openings = sync.OnceValue(buildOpeningIndex)

// ExtractEPD drops the halfmove clock and fullmove number.
func ExtractEPD(fen string) string {
	fields := strings.Fields(fen)
	if len(fields) < 4 {
		return ""
	}
	return strings.Join(fields[:4], " ")
}

func openingPosition(pos *chess.Position) string {
	fields := strings.Fields(ExtractEPD(pos.String()))
	if fields[3] != "-" {
		ep := "-"
		for move := range pos.ValidMovesIter {
			if move.HasTag(chess.EnPassant) {
				ep = fields[3]
				break
			}
		}
		fields[3] = ep
	}
	return strings.Join(fields[:4], " ")
}

func buildOpeningIndex() map[string]openingEntry {
	index := make(map[string]openingEntry)
	files, err := openingFiles.ReadDir("openingdata")
	if err != nil {
		panic(err)
	}
	for _, file := range files {
		data, err := openingFiles.ReadFile("openingdata/" + file.Name())
		if err != nil {
			panic(err)
		}
		for _, row := range strings.Split(string(data), "\n")[1:] {
			fields := strings.SplitN(strings.TrimSpace(row), "\t", 3)
			if len(fields) != 3 {
				continue
			}
			load, err := chess.PGN(strings.NewReader(fields[2] + " *"))
			if err != nil {
				continue
			}
			game := chess.NewGame(load)
			moves, positions := game.Moves(), game.Positions()
			if len(moves) == 0 {
				continue
			}
			for ply, pos := range positions[1:] {
				key := openingPosition(pos)
				entry, exists := index[key]
				if ply+1 == len(moves) && len(moves) >= entry.plies {
					index[key] = openingEntry{opening: Opening{ECO: fields[0], Name: fields[1]}, plies: len(moves)}
				} else if !exists {
					index[key] = openingEntry{}
				}
			}
		}
	}
	return index
}

func openingAt(pos *chess.Position) *Opening {
	entry, found := openings()[openingPosition(pos)]
	if !found {
		return nil
	}
	return &entry.opening
}

func lookupOpening(pos *chess.Position, name string) *Opening {
	move, ok := legalMove(pos, name)
	if !ok {
		return nil
	}
	return openingAt(pos.Update(&move))
}

// OpeningTimeline replays the legal history and returns the last named opening
// at each ply, including the initial position at index zero.
func OpeningTimeline(initial string, history []string) ([]*Opening, error) {
	if len(history) > 2048 {
		return nil, errors.New("position history is too long")
	}
	setup, err := chess.FEN(initial)
	if err != nil {
		return nil, err
	}
	game := chess.NewGame(setup)
	timeline := make([]*Opening, len(history)+1)
	inBook := true
	for i, name := range history {
		timeline[i+1] = timeline[i]
		if err := game.PushNotationMove(name, uci, nil); err != nil {
			return nil, err
		}
		if !inBook {
			continue
		}
		entry := openingAt(game.Position())
		if entry == nil {
			inBook = false
		} else if entry.Name != "" {
			timeline[i+1] = entry
		}
	}
	return timeline, nil
}

// OpeningMove reviews membership without launching Stockfish. Use this for
// moves already accepted by an opening exercise or shown in repertoire replay.
func OpeningMove(fen, played string) (*Review, error) {
	setup, err := chess.FEN(fen)
	if err != nil {
		return nil, err
	}
	pos := chess.NewGame(setup).Position()
	move, ok := legalMove(pos, played)
	if !ok {
		return nil, nil
	}
	entry := lookupOpening(pos, played)
	if entry == nil {
		return nil, nil
	}
	class := Book
	if len(pos.ValidMovesUnsafe()) == 1 {
		class = Forced
	}
	return &Review{Class: class, Classification: strings.ToLower(string(class)), Played: &Candidate{UCI: played, SAN: san.Encode(pos, &move)},
		Opening: entry, Confidence: "legal", AlgorithmVersion: ClassificationVersion}, nil
}

type bookEligibilityKey struct{}

func bookPrefix(positions []*chess.Position, moves []*chess.Move) bool {
	for _, pos := range positions[1 : len(moves)+1] {
		if openingAt(pos) == nil {
			return false
		}
	}
	return true
}

func (d *Detector) applyOpening(ctx context.Context, pos *chess.Position, review *Review) {
	review.ObjectiveClass = review.Class
	eligible, known := ctx.Value(bookEligibilityKey{}).(bool)
	if known && !eligible {
		return
	}
	review.Opening = lookupOpening(pos, review.Played.UCI)
	if review.Class == Forced || review.Class == Brilliant ||
		review.Class == Unclassified || tacticalGrade(pos.Turn(), review) {
		return
	}
	points := review.WinChance
	if d.options.GradingModel == StockfishWDLModel {
		points = review.ExpectedPoints
	}
	if points == nil {
		return
	}
	if review.Opening != nil && points.Loss <= .05 {
		review.Class = Book
		return
	}
	// The bundled index normally makes this fallback unreachable.
	if len(openings()) == 0 && points.Loss <= .03 && standardFirstMove(pos, review.Played.UCI) {
		review.Class = Best
	}
}

func tacticalGrade(color chess.Color, review *Review) bool {
	return review.MissedMate > 0 || review.Class == Blunder || review.Class == MissedOpportunity ||
		(review.Played.Score.Kind == "mate" && relative(color, review.Played.Score) > 0)
}

func standardFirstMove(pos *chess.Position, uci string) bool {
	if !strings.HasSuffix(pos.String(), " 1") {
		return false
	}
	switch uci {
	case "e2e4", "d2d4", "c2c4", "g1f3", "e7e5", "d7d5", "c7c5", "g8f6":
		return true
	default:
		return false
	}
}
