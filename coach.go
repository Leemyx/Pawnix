package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"chessnexus/internal/coach"
	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
)

const coachSetting = "lm-studio-coach"

type verifiedReview struct {
	fen, played string
	review      intelligence.Review
}

func (app *App) CoachConfig() (coach.Config, error) {
	defaults := coach.Config{Endpoint: coach.DefaultEndpoint, Level: "Beginner", Context: "Full", Length: "Detailed", UseProfile: true}
	if app.storageErr != nil {
		return defaults, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	value, err := app.store.Setting(ctx, coachSetting)
	if err != nil || value == "" {
		return defaults, err
	}
	err = json.Unmarshal([]byte(value), &defaults)
	return defaults, err
}

func (app *App) SaveCoachConfig(config coach.Config) (coach.Config, error) {
	config, err := coach.Validate(config)
	if err != nil {
		return coach.Config{}, err
	}
	return config, app.saveEngineSetting(coachSetting, config)
}

func (app *App) CoachModels(config coach.Config) ([]string, error) {
	ctx, cancel := context.WithTimeout(app.ctx, 5*time.Second)
	defer cancel()
	return coach.Models(ctx, config)
}

func (app *App) ExplainVerifiedMove(id, fen, uci, focus string) (coach.Explanation, error) {
	return app.explainVerifiedMove(id, fen, uci, focus, true)
}

func (app *App) ExplainVerifiedMoveOffline(id, fen, uci, focus string) (coach.Explanation, error) {
	return app.explainVerifiedMove(id, fen, uci, focus, false)
}

func (app *App) explainVerifiedMove(id, fen, uci, focus string, allowModel bool) (coach.Explanation, error) {
	app.verifyMu.Lock()
	saved := app.lastCompare
	app.verifyMu.Unlock()
	if saved == nil || saved.fen != fen {
		return coach.Explanation{}, errors.New("a completed Stockfish comparison is required")
	}
	index := slices.IndexFunc(saved.moves, func(move intelligence.VerifiedMove) bool { return move.UCI == uci })
	if index < 0 || !saved.moves[index].Verified || len(saved.moves[index].PV) == 0 {
		return coach.Explanation{}, errors.New("a completed Stockfish comparison is required")
	}
	move := saved.moves[index]
	input := coach.Context{FEN: fen, Style: saved.style, Focus: focus}
	for _, alternative := range saved.moves {
		if alternative.Verified {
			input.LegalMoves = append(input.LegalMoves, alternative.UCI)
		}
	}
	objective := []string{scoreFact(move.SAN, move.Depth, move.Score)}
	if move.LossCP != nil {
		objective = append(objective, fmt.Sprintf("Evaluation loss against the best verified root: %d centipawns.", *move.LossCP))
	}
	switch saved.style {
	case "Aggressive", "Hyper Aggressive":
		objective = append(objective, fmt.Sprintf("Heuristic Aggression Score: %d/100.", move.Scores.Aggression))
	case "Defensive":
		objective = append(objective, fmt.Sprintf("Heuristic Defense Score: %d/100.", move.Scores.Defense))
	case "Positional":
		objective = append(objective, fmt.Sprintf("Heuristic Positional Score: %d/100.", move.Scores.Positional))
	}
	line := "Verified continuation: " + strings.Join(move.PV, " ")
	evidence := slices.Clone(move.CoachingFacts)
	if focus == "Plan" {
		evidence = append(intelligence.PlanCoachingFacts(fen, move.UCI), evidence...)
	}
	input.Facts = focusedFacts(focus, objective, line, move.PV, evidence)
	return app.explainCoach(id, input, allowModel, move.UCI, move.PV)
}

func (app *App) ExplainReviewedMove(id, fen, played, focus string) (coach.Explanation, error) {
	return app.explainReviewedMove(id, fen, played, focus, true)
}

func (app *App) ExplainReviewedMoveOffline(id, fen, played, focus string) (coach.Explanation, error) {
	return app.explainReviewedMove(id, fen, played, focus, false)
}

func (app *App) explainReviewedMove(id, fen, played, focus string, allowModel bool) (coach.Explanation, error) {
	app.verifyMu.Lock()
	saved := app.lastReview
	app.verifyMu.Unlock()
	if saved == nil || saved.fen != fen || saved.played != played || saved.review.Played == nil || saved.review.Best == nil {
		return coach.Explanation{}, errors.New("a completed Stockfish move review is required")
	}
	review := saved.review
	actual, best := review.Played, review.Best
	input := coach.Context{FEN: fen, Style: "Played move review", Focus: focus, Played: actual.SAN, LegalMoves: []string{actual.UCI}}
	objective := []string{fmt.Sprintf("%s was classified %s.", actual.SAN, review.Class), scoreFact(actual.SAN, actual.Depth, actual.Score)}
	if actual.UCI != best.UCI {
		input.LegalMoves = append(input.LegalMoves, best.UCI)
		objective = append(objective, scoreFact(best.SAN, best.Depth, best.Score))
	}
	if review.LossCP != nil {
		objective = append(objective, fmt.Sprintf("The played move lost %d centipawns against the best verified root.", *review.LossCP))
	}
	if chance := review.WinChance; chance != nil {
		objective = append(objective, fmt.Sprintf("The played move lost %.1f percentage points on the centipawn-based Win%% scale.", chance.Loss*100))
	}
	if points := review.ExpectedPoints; points != nil {
		model := "Stockfish self-play estimates"
		if points.Approximate {
			model = "the approximate centipawn conversion"
		}
		objective = append(objective, fmt.Sprintf("Expected points were %.3f for the best move and %.3f for the played move, a loss of %.3f, using %s.", points.Best, points.Played, points.Loss, model))
	}
	evidence := review.PlayedCoachingFacts(fen)
	if focus == "Plan" {
		plans := intelligence.PlanCoachingFacts(fen, best.UCI)
		for i := range plans {
			plans[i].Text = best.SAN + ": " + plans[i].Text
		}
		evidence = append(plans, evidence...)
	}
	if actual.UCI != best.UCI {
		evidence = append(evidence, intelligence.CoachingFact{Kind: intelligence.EvidencePlan, Text: "Best verified continuation: " + strings.Join(best.Variation, " ")})
	}
	if review.DefensiveResource {
		evidence = append(evidence, intelligence.CoachingFact{Kind: intelligence.EvidenceContext, Text: "Stockfish found an exceptional defensive resource."})
	}
	exceptional := review.Exceptional
	if actual.Verification != nil {
		exceptional = actual
	}
	if exceptional != nil && exceptional.Verification != nil {
		sacrifice := exceptional.Verification
		evidence = append(evidence, intelligence.CoachingFact{Kind: intelligence.EvidenceSacrifice, Text: fmt.Sprintf("Verified sacrifice: %s, with acceptance %s and %s.", exceptional.SAN, sacrifice.Acceptance.SAN, sacrifice.Compensation)})
	}
	input.Facts = focusedFacts(focus, objective, "Played continuation: "+strings.Join(actual.Variation, " "), actual.Variation, evidence)
	if lesson := review.MateLesson(); lesson != "" {
		input.Facts = append([]string{lesson}, input.Facts...)
	}
	return app.explainCoach(id, input, allowModel, actual.UCI, actual.Variation)
}

func scoreFact(san string, depth int, score engine.Score) string {
	if score.Kind == "mate" {
		return fmt.Sprintf("Stockfish evaluated %s at depth %d. White-perspective mate score: %+d.", san, depth, score.Value)
	}
	return fmt.Sprintf("Stockfish evaluated %s at depth %d. White-perspective score: %+.2f pawns.", san, depth, float64(score.Value)/100)
}

func focusedFacts(focus string, objective []string, line string, pv []string, evidence []intelligence.CoachingFact) []string {
	facts := make([]string, 0, len(objective)+len(evidence)+3)
	switch focus {
	case "Threats":
		for _, item := range evidence {
			if item.Kind == intelligence.EvidenceThreat {
				facts = append(facts, item.Text)
			}
		}
		if len(facts) == 0 {
			facts = append(facts, "The verified continuation is the available evidence for threats.")
		}
	case "Reply":
		if len(pv) > 1 {
			facts = append(facts, "Stockfish's reply in this line: "+pv[1]+".")
		} else {
			facts = append(facts, "The supplied continuation has no recorded reply.")
		}
	case "Plan":
		for _, item := range evidence {
			if item.Kind == intelligence.EvidencePlan {
				facts = append(facts, item.Text)
			}
		}
		if len(facts) == 0 {
			facts = append(facts, "The verified continuation is the available evidence for a plan.")
		}
	case "Sacrifice":
		for _, item := range evidence {
			if item.Kind == intelligence.EvidenceSacrifice {
				facts = append(facts, item.Text)
			}
		}
		if len(facts) == 0 {
			facts = append(facts, "This analysis found no verified sacrifice for this explanation.")
		}
	}
	if len(facts) > 0 {
		facts = append(facts, line)
	}
	facts = append(facts, objective...)
	if !slices.Contains(facts, line) {
		facts = append(facts, line)
	}
	for _, item := range evidence {
		if !slices.Contains(facts, item.Text) {
			facts = append(facts, item.Text)
		}
	}
	return facts
}

func (app *App) explainCoach(id string, input coach.Context, allowModel bool, played string, variation []string) (coach.Explanation, error) {
	switch input.Focus {
	case "Strength", "Threats", "Reply", "Plan", "Sacrifice", "Practicality":
	default:
		return coach.Explanation{}, errors.New("select a supported coaching question")
	}
	ctx, done, err := app.beginStudyTask(id)
	if err != nil {
		return coach.Explanation{}, err
	}
	defer done()
	config, err := app.CoachConfig()
	if err != nil {
		config = coach.Config{}
	}
	if !allowModel {
		config.Model = ""
	}
	if config.UseProfile {
		if saved, err := app.loadPlayerProfile(ctx); err == nil && saved != nil {
			for _, item := range saved.Profile.Weaknesses {
				if item.Priority > 0 {
					input.Priorities = append(input.Priorities, item.Label)
					if item.Priority == 1 && input.Focus == "Practicality" {
						input.Facts = append([]string{"From your player profile: " + item.Practice}, input.Facts...)
					}
				}
			}
		}
	}
	note := ""
	if config.Model != "" {
		for _, manager := range []*engine.Manager{app.lc0, app.maia} {
			if manager != nil && manager.ReleaseGPU(ctx) != nil {
				config.Model = ""
				note = "GPU resources could not be released. Showing verified evidence."
				break
			}
		}
	}
	result := coach.Explain(ctx, config, input)
	if (config.Level == "Beginner" || config.Level == "") && result.Mode == "Verified evidence" {
		if cue := intelligence.BeginnerCue(input.FEN, played, variation); cue != "" {
			limit := 4
			if config.Length == "Brief" {
				limit = 2
			}
			// Preserve the answer to the selected question first.
			result.Facts = slices.Insert(result.Facts, min(1, len(result.Facts)), cue)
			result.Facts = result.Facts[:min(limit, len(result.Facts))]
		}
	}
	if !allowModel {
		result.Mode = "Offline Coach"
	} else if config.Model == "" && note == "" {
		note = "Choose an LM Studio model in AI Coach settings to use Advanced AI Coach."
	}
	if note != "" {
		result.Note = note
	}
	return result, ctx.Err()
}
