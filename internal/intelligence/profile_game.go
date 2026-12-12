package intelligence

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"chessnexus/internal/gamepgn"
	"chessnexus/internal/storage"
	"github.com/corentings/chess/v2"
)

type ProfileExample struct {
	GameID    int64    `json:"gameId"`
	Ply       int      `json:"ply"`
	Played    string   `json:"played"`
	Best      string   `json:"best"`
	LossCP    *int     `json:"lossCp"`
	MateSwing bool     `json:"mateSwing"`
	Depth     int      `json:"depth"`
	Evidence  string   `json:"evidence"`
	Line      []string `json:"line"`
}

type ProfileFindings struct {
	Count    int            `json:"count"`
	Severity int            `json:"severity"`
	Example  ProfileExample `json:"example"`
}

type ProfileGameResult struct {
	Decisions int                        `json:"decisions"`
	Game      storage.ProfileGame        `json:"game"`
	Analyzed  int                        `json:"analyzed"`
	Timed     int                        `json:"timed"`
	Findings  map[string]ProfileFindings `json:"findings"`
}

func (d *Detector) ProfileGame(ctx context.Context, source storage.ProfileGame, pgn string, progress func(int, int)) (ProfileGameResult, error) {
	if len(pgn) > storage.MaxPGNBytes || (source.Side != "w" && source.Side != "b") {
		return ProfileGameResult{}, errors.New("invalid profile game")
	}
	load, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return ProfileGameResult{}, err
	}
	game := chess.NewGame(load)
	moves, positions := game.Moves(), game.Positions()
	switch gamepgn.Outcome(game, pgn) {
	case chess.WhiteWon, chess.BlackWon, chess.Draw:
	default:
		return ProfileGameResult{}, errors.New("the profile uses completed games")
	}
	if len(moves) == 0 || len(moves) > 2048 {
		return ProfileGameResult{}, errors.New("the profile supports 1 to 2048 half-moves per game")
	}
	result := ProfileGameResult{Game: source, Findings: make(map[string]ProfileFindings)}
	total := 0
	for i := range moves {
		if positions[i].Turn().String() == source.Side {
			total++
		}
	}
	timedGame := simpleClockGame(game.GetTagPair("TimeControl"))
	var priorClock *int
	for i, move := range moves {
		pos := positions[i]
		if pos.Turn().String() != source.Side {
			continue
		}
		if err := ctx.Err(); err != nil {
			return ProfileGameResult{}, err
		}
		clock := priorClock
		priorClock = nil
		if timedGame {
			priorClock = moveClock(move)
		}
		result.Analyzed++
		if len(pos.ValidMovesUnsafe()) > 1 {
			review, comparable, err := d.profileMove(ctx, pos, move)
			if err != nil {
				return ProfileGameResult{}, fmt.Errorf("half-move %d: %w", i+1, err)
			}
			if comparable {
				result.Decisions++
				if clock != nil {
					result.Timed++
				}
			}
			if review != nil {
				severity := 3
				if review.LossCP != nil {
					severity = min(3, max(1, *review.LossCP/100))
				}
				for category, evidence := range profileMotifs(pos, *move, *review, clock) {
					finding := result.Findings[category]
					if finding.Count == 0 || strongerProfileExample(*review, finding.Example) {
						finding.Example = ProfileExample{
							GameID: source.ID, Ply: i, Played: review.Played.SAN, Best: review.Best.SAN, LossCP: review.LossCP,
							MateSwing: review.LossCP == nil, Depth: review.Best.Depth, Evidence: evidence,
							Line: review.Best.Variation[:min(8, len(review.Best.Variation))],
						}
					}
					finding.Count++
					finding.Severity += severity
					result.Findings[category] = finding
				}
			}
		}
		if progress != nil {
			progress(result.Analyzed, total)
		}
	}
	return result, ctx.Err()
}

func (d *Detector) profileMove(ctx context.Context, pos *chess.Position, move *chess.Move) (*Review, bool, error) {
	played := uci.Encode(pos, move)
	candidates, err := d.search(ctx, pos, nil, 1, false)
	if err != nil {
		return nil, false, err
	}
	const minDepth = 8
	if candidates[0].UCI == played {
		return nil, candidates[0].Depth >= minDepth, nil
	}
	candidates, err = d.search(ctx, pos, []string{candidates[0].UCI, played}, 2, false)
	if err != nil {
		return nil, false, err
	}
	review := grade(pos.Turn(), candidates, played, d.options)
	if review.Played == nil || review.Best.Depth < minDepth {
		return nil, false, nil
	}
	if review.Best.UCI == played || review.MissedMate > 0 {
		return nil, true, nil
	}
	if review.LossCP != nil {
		if *review.LossCP >= 110 {
			return &review, true, nil
		}
		return nil, true, nil
	}
	bestMate := review.Best.Score.Kind == "mate" && relative(pos.Turn(), review.Best.Score) > 0
	playedMate := review.Played.Score.Kind == "mate"
	playedWins := playedMate && relative(pos.Turn(), review.Played.Score) > 0
	if (bestMate && !playedWins) || (review.Best.Score.Kind == "cp" && playedMate && !playedWins) {
		return &review, true, nil
	}
	return nil, true, nil
}

func strongerProfileExample(review Review, previous ProfileExample) bool {
	if review.LossCP == nil {
		return !previous.MateSwing || review.Best.Depth > previous.Depth
	}
	return previous.LossCP != nil && *review.LossCP > *previous.LossCP
}
