package engine

import (
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Score struct {
	Kind  string `json:"kind"`
	Value int    `json:"value"` // Positive favors White for both cp and mate.
}

type Line struct {
	Rank  int      `json:"rank"`
	Depth int      `json:"depth"`
	Score Score    `json:"score"`
	Moves []string `json:"moves"`
}

var uciMove = regexp.MustCompile(`^[a-h][1-8][a-h][1-8][qrbn]?$`)

func parseInfo(input string, black bool) (Line, bool) {
	if !strings.HasPrefix(input, "info depth ") {
		return Line{}, false
	}
	parts := strings.Fields(input)
	line := Line{Rank: 1}
	for i := 1; i < len(parts); i++ {
		switch parts[i] {
		case "depth", "multipv":
			if i+1 >= len(parts) {
				return Line{}, false
			}
			value, err := strconv.Atoi(parts[i+1])
			if err != nil || value < 1 {
				return Line{}, false
			}
			if parts[i] == "depth" {
				line.Depth = value
			} else {
				line.Rank = value
			}
			i++
		case "score":
			if i+2 >= len(parts) {
				return Line{}, false
			}
			kind := parts[i+1]
			value, err := strconv.ParseInt(parts[i+2], 10, 32)
			if err != nil || (kind != "cp" && (kind != "mate" || value == 0)) {
				return Line{}, false
			}
			if black {
				value = -value
			}
			line.Score = Score{Kind: kind, Value: int(value)}
			i += 2
		case "lowerbound", "upperbound", "string":
			return line, false
		case "pv":
			line.Moves = parts[i+1:]
			for _, move := range line.Moves {
				if !uciMove.MatchString(move) {
					return Line{}, false
				}
			}
			return line, line.Depth > 0 && line.Score.Kind != "" && len(line.Moves) > 0
		}
	}
	return Line{}, false
}

type variations struct {
	count    int
	black    bool
	allowed  []string
	pending  []Line
	complete []Line
	publish  func([]Line)
}

func (v *variations) add(input string) {
	line, ok := parseInfo(input, v.black)
	if line.Rank == 1 && line.Score.Kind != "" {
		v.pending = v.pending[:0]
	}
	if !ok || line.Rank > v.count || (len(v.complete) > 0 && line.Depth < v.complete[0].Depth) ||
		(len(v.allowed) > 0 && !slices.Contains(v.allowed, line.Moves[0])) {
		return
	}
	if line.Rank != len(v.pending)+1 || (line.Rank > 1 && line.Depth != v.pending[0].Depth) {
		return
	}
	for _, prior := range v.pending {
		if prior.Moves[0] == line.Moves[0] {
			return
		}
	}
	v.pending = append(v.pending, line)
	if len(v.pending) == v.count {
		v.complete = slices.Clone(v.pending)
		v.publish(v.complete)
	}
}
