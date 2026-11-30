package main

import (
	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
)

type StyledAnalysis struct {
	Style string        `json:"style"`
	Lines []engine.Line `json:"lines"`
}

func (app *App) RankVerifiedAnalysis(fen, style string, lines []engine.Line) (StyledAnalysis, error) {
	chosen, ranked, err := intelligence.RankVerified(fen, style, lines)
	return StyledAnalysis{Style: chosen, Lines: ranked}, err
}
