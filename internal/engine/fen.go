package engine

import (
	"errors"
	"regexp"
	"strings"
)

var fenFields = regexp.MustCompile(`^([prnbqkPRNBQK1-8/]+) ([wb]) (-|K?Q?k?q?) (-|[a-h][36]) ([0-9]{1,7}) ([0-9]{1,7})$`)

// The study validates chess legality. This check also guards the UCI command
// boundary and rejects malformed board encodings before they reach Stockfish.
func validateFEN(fen string) (bool, error) {
	invalid := errors.New("provide a valid six-field FEN")
	if len(fen) > 128 {
		return false, invalid
	}
	fields := fenFields.FindStringSubmatch(fen)
	if fields == nil || fields[3] == "" || strings.Trim(fields[6], "0") == "" {
		return false, invalid
	}
	ranks := strings.Split(fields[1], "/")
	if len(ranks) != 8 || strings.Count(fields[1], "K") != 1 || strings.Count(fields[1], "k") != 1 {
		return false, invalid
	}
	for index, rank := range ranks {
		width := 0
		digit := false
		for _, token := range rank {
			if token >= '1' && token <= '8' {
				if digit {
					return false, invalid
				}
				width += int(token - '0')
				digit = true
			} else {
				if (index == 0 || index == 7) && (token == 'p' || token == 'P') {
					return false, invalid
				}
				width++
				digit = false
			}
		}
		if width != 8 {
			return false, invalid
		}
	}
	return fields[2] == "b", nil
}
