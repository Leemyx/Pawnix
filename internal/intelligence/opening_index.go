package intelligence

import (
	"embed"
	"strings"
	"sync"

	"github.com/corentings/chess/v2"
)

//go:embed openingdata/*.tsv
var openingFiles embed.FS

type Opening struct {
	ECO, Name string
}

type openingKey struct {
	position, move string
}

var openings = sync.OnceValue(buildOpeningIndex)

func openingPosition(pos *chess.Position) string {
	fields := strings.Fields(pos.String())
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

func buildOpeningIndex() map[openingKey]Opening {
	index := make(map[openingKey]Opening)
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
			for ply, move := range moves {
				key := openingKey{openingPosition(positions[ply]), uci.Encode(positions[ply], move)}
				entry, exists := index[key]
				if ply == len(moves)-1 && entry.Name == "" {
					index[key] = Opening{fields[0], fields[1]}
				} else if !exists {
					index[key] = Opening{}
				}
			}
		}
	}
	return index
}

func lookupOpening(pos *chess.Position, move string) *Opening {
	if move == "" {
		return nil
	}
	entry, found := openings()[openingKey{openingPosition(pos), move}]
	if !found {
		return nil
	}
	return &entry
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
	return &Review{Class: class, Played: &Candidate{UCI: played, SAN: san.Encode(pos, &move)},
		Opening: entry, Confidence: "legal", AlgorithmVersion: ClassificationVersion}, nil
}
