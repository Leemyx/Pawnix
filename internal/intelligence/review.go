package intelligence

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"chessnexus/internal/engine"
	"chessnexus/internal/gamepgn"
	"github.com/corentings/chess/v2"
)

type Class string

const (
	Forced            Class = "Forced"
	Book              Class = "Book"
	Unclassified      Class = "Unclassified"
	Brilliant         Class = "Brilliant"
	Great             Class = "Great"
	Best              Class = "Best"
	Excellent         Class = "Excellent"
	Good              Class = "Good"
	Inaccuracy        Class = "Inaccuracy"
	Mistake           Class = "Mistake"
	Blunder           Class = "Blunder"
	MissedBrilliance  Class = "Missed Brilliance"
	MissedOpportunity Class = "Missed Opportunity"
)

type Options struct {
	GradingModel             string
	CandidateLines           int
	Thresholds               ExpectedPointThresholds
	ProbeDepth, ProbeMS      int
	VerifyDepth, VerifyMS    int
	InvestmentCP, NearBestCP int
	MinSoundCP, WinningCP    int
	Rating, Experience       int
}

func DefaultOptions() Options {
	return Options{CandidateLines: 3, ProbeDepth: 14, ProbeMS: 1500, VerifyDepth: 20, VerifyMS: 5000,
		InvestmentCP: 150, NearBestCP: 35, MinSoundCP: -40, WinningCP: 250, Rating: 1400}
}

type Candidate struct {
	UCI, SAN     string
	Score        engine.Score
	Depth        int
	Variation    []string
	Brilliance   int
	Verification *Sacrifice
	LineMoves    []string `json:"lineMoves,omitempty"`
	priorScore   *engine.Score
}

type Review struct {
	Analysis          *GameReviewSource `json:"Analysis,omitempty"`
	Confidence        string            `json:"Confidence,omitempty"`
	Evidence          []string          `json:"Evidence,omitempty"`
	MissedSacrifice   bool              `json:"MissedSacrifice,omitempty"`
	MissedMate        int               `json:"MissedMate,omitempty"`
	ExpectedPoints    *ExpectedPoints   `json:"ExpectedPoints,omitempty"`
	WinChance         *ExpectedPoints   `json:"WinChance,omitempty"`
	Accuracy          *float64          `json:"Accuracy,omitempty"`
	GradingModel      string            `json:"GradingModel,omitempty"`
	ObjectiveClass    Class             `json:"ObjectiveClass,omitempty"`
	AlgorithmVersion  string            `json:"AlgorithmVersion,omitempty"`
	Opening           *Opening          `json:"opening,omitempty"`
	Classification    string            `json:"classification"`
	Class             Class
	Played, Best      *Candidate
	Exceptional       *Candidate
	LossCP            *int
	DefensiveResource bool
	Exercise          *Exercise
}

type Exercise struct {
	FEN, Played, Solution string
	Continuation          []string
}

// Stable reports whether a completed grade can inform later decisions.
func (r Review) Stable() bool {
	return r.Class != Unclassified && r.Confidence != "provisional" && r.Confidence != "insufficient"
}

func (r Review) PriorChance() *ExpectedPoints {
	if !r.Stable() {
		return nil
	}
	return r.WinChance
}

func (r Review) MateLesson() string {
	if r.MissedMate <= 0 || r.Best == nil {
		return ""
	}
	return fmt.Sprintf("You kept a winning position. %s would have forced checkmate in %d. The grade uses Stockfish expected points because the win was preserved.", r.Best.SAN, r.MissedMate)
}

// PlayedEvidence describes geometry and the legal reply of an engine-reviewed move.
func (r Review) PlayedEvidence(fen string) []string {
	return evidenceText(r.PlayedCoachingFacts(fen))
}

func (r Review) PlayedCoachingFacts(fen string) []CoachingFact {
	if r.Played == nil || len(r.Played.LineMoves) == 0 {
		return nil
	}
	setup, err := chess.FEN(fen)
	if err != nil {
		return nil
	}
	pos := chess.NewGame(setup).Position()
	move, ok := legalMove(pos, r.Played.UCI)
	if !ok {
		return nil
	}
	after := pos.Update(&move)
	features := (&Detector{options: DefaultOptions()}).styleEvidence(pos, *r.Played)
	_, notes := tacticalFacts(pos, move, after, features)
	if features.KingZoneAttacks > 0 {
		notes = append(notes, CoachingFact{EvidenceThreat, fmt.Sprintf("%d attacked squares near the opposing king", features.KingZoneAttacks)})
	}
	if len(r.Played.LineMoves) > 1 {
		reply, ok := legalMove(after, r.Played.LineMoves[1])
		if ok && reply.HasTag(chess.Capture) && !reply.HasTag(chess.EnPassant) &&
			!geometricallyDefended(after, reply.S2(), pos.Turn()) {
			notes = append(notes, CoachingFact{EvidenceThreat, fmt.Sprintf("The verified reply %s captures a piece on %s with no geometric defender.", features.ReplySAN, reply.S2())})
		}
	}
	return notes
}

// PlanEvidence describes observable changes made by a legal candidate.
func PlanEvidence(fen, name string) []string {
	return evidenceText(PlanCoachingFacts(fen, name))
}

func PlanCoachingFacts(fen, name string) []CoachingFact {
	setup, err := chess.FEN(fen)
	if err != nil {
		return nil
	}
	pos := chess.NewGame(setup).Position()
	move, ok := legalMove(pos, name)
	if !ok {
		return nil
	}
	after, color := pos.Update(&move), pos.Turn()
	var notes []CoachingFact
	if developsMinor(pos, move) {
		notes = append(notes, CoachingFact{EvidencePlan, "Develops a minor piece from a starting square."})
	}
	if count := centerControl(after, color) - centerControl(pos, color); count > 0 {
		notes = append(notes, CoachingFact{EvidencePlan, fmt.Sprintf("Adds control of %d central squares (d4, e4, d5, e5).", count)})
	}
	if count := kingPressure(pos, color.Other()) - kingPressure(after, color.Other()); count > 0 {
		notes = append(notes, CoachingFact{EvidencePlan, fmt.Sprintf("Reduces ongoing attacks on squares near your king by %d.", count)})
	}
	return notes
}

type Detector struct {
	stockfish engine.Analyzer
	options   Options
}

func NewDetector(stockfish engine.Analyzer, o Options) (*Detector, error) {
	if stockfish == nil || o.CandidateLines < 0 || o.CandidateLines == 1 || o.CandidateLines > 3 || o.ProbeDepth < 1 || o.VerifyDepth <= o.ProbeDepth || o.VerifyDepth > 40 ||
		o.ProbeMS < 250 || o.ProbeMS > 120000 || o.VerifyMS < o.ProbeMS || o.VerifyMS > 120000 ||
		o.InvestmentCP < 100 || o.InvestmentCP > 900 || o.NearBestCP < 0 || o.NearBestCP > 150 ||
		o.MinSoundCP < -200 || o.MinSoundCP > 100 || o.WinningCP < 150 || o.WinningCP > 1000 ||
		o.Rating < 0 || o.Rating > 3500 || o.Experience < 0 || o.Experience > 2 {
		return nil, errors.New("invalid move detection configuration")
	}
	if !o.pointThresholds().Valid() {
		return nil, errors.New("invalid expected points thresholds")
	}
	if o.GradingModel != "" && o.GradingModel != WinPercentModel && o.GradingModel != StockfishWDLModel {
		return nil, errors.New("invalid move grading model")
	}
	return &Detector{stockfish: stockfish, options: o}, nil
}

// ReviewPosition supports independent offline study. An empty played move looks
// for exceptional recommendations without grading any move.
func (d *Detector) ReviewPosition(ctx context.Context, fen, played string) (Review, error) {
	start, err := chess.FEN(fen)
	if err != nil {
		return Review{}, err
	}
	return d.review(ctx, chess.NewGame(start).Position(), played)
}

// ReviewCompletedGameMove reviews the indexed half-move (zero based) in a
// completed local PGN. The caller supplies positions from its offline library.
func (d *Detector) ReviewCompletedGameMove(ctx context.Context, pgn string, ply int) (Review, error) {
	if len(pgn) > 4*1024*1024 {
		return Review{}, errors.New("PGN is too large")
	}
	load, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return Review{}, err
	}
	game := chess.NewGame(load)
	moves := game.Moves()
	if gamepgn.Outcome(game, pgn) == chess.NoOutcome || ply < 0 || ply >= len(moves) {
		return Review{}, errors.New("select a move from a completed game")
	}
	position := game.Positions()[ply]
	played := uci.Encode(position, moves[ply])
	ctx = context.WithValue(ctx, bookEligibilityKey{}, bookPrefix(game.Positions(), moves[:ply]))
	review, err := d.review(withGameHistory(ctx, game.Positions(), moves, ply), position, played)
	if err == nil && review.MissedSacrifice && review.Exceptional != nil {
		solution := review.Exceptional
		review.Exercise = &Exercise{FEN: position.String(), Played: played,
			Solution: solution.UCI, Continuation: append([]string(nil), solution.Variation...)}
	}
	return review, err
}

var uci = chess.UCINotation{}
var san = chess.AlgebraicNotation{}

func legalMove(pos *chess.Position, name string) (chess.Move, bool) {
	for move := range pos.ValidMovesIter {
		if uci.Encode(pos, &move) == name {
			return move, true
		}
	}
	return chess.Move{}, false
}

func replay(pos *chess.Position, moves []string) ([]string, *chess.Position, error) {
	var notation []string
	for _, name := range moves {
		move, ok := legalMove(pos, name)
		if !ok {
			return nil, nil, fmt.Errorf("Stockfish returned illegal move %s", name)
		}
		notation = append(notation, san.Encode(pos, &move))
		pos = pos.Update(&move)
	}
	return notation, pos, nil
}

func (d *Detector) search(ctx context.Context, pos *chess.Position, roots []string, lines int, deep bool) ([]Candidate, error) {
	count := min(lines, len(pos.ValidMovesUnsafe()))
	if len(roots) > 0 {
		count = min(count, len(roots))
	}
	depth, timeMS := d.options.ProbeDepth, d.options.ProbeMS
	if deep {
		depth, timeMS = d.options.VerifyDepth, d.options.VerifyMS
	}
	request := engine.Search{FEN: pos.String(), LegalMoves: len(pos.ValidMovesUnsafe()),
		RootMoves: roots, Depth: depth, TimeMS: timeMS, Lines: count}
	if history, ok := ctx.Value(reviewHistoryKey{}).(reviewHistory); ok && history.root == request.FEN {
		request.StartFEN, request.History = history.start, history.moves
	}
	result, err := d.stockfish.Analyze(ctx, request)
	if err != nil {
		return nil, fmt.Errorf("analyze %d candidates at depth %d (roots %v): %w", count, depth, roots, err)
	}
	if count == 0 || len(result.Lines) != count {
		return nil, engine.ErrIncompleteSearch
	}
	candidates := make([]Candidate, 0, count)
	for _, line := range result.Lines {
		variation, _, err := replay(pos, line.Moves)
		if err != nil {
			return nil, err
		}
		if len(variation) == 0 || line.Depth != result.Lines[0].Depth {
			return nil, engine.ErrIncompleteSearch
		}
		score := line.Score
		if strings.HasSuffix(variation[0], "#") {
			score = engine.Score{Kind: "mate", Value: relative(pos.Turn(), engine.Score{Value: 1})}
			line.PriorScore = nil // Legal mate supersedes the engine's earlier estimate.
		} else {
			move, _ := legalMove(pos, line.Moves[0])
			child := pos.Update(&move)
			if len(child.ValidMovesUnsafe()) == 0 {
				score = engine.Score{Kind: "draw"}
				line.PriorScore = nil
			} else if score.Kind == "cp" && score.Value == 0 {
				setup, err := chess.FEN(child.String())
				if err == nil && chess.NewGame(setup).Outcome() == chess.Draw {
					score = engine.Score{Kind: "draw"}
					line.PriorScore = nil
				}
			}
		}
		candidates = append(candidates, Candidate{UCI: line.Moves[0], SAN: variation[0], Score: score,
			Depth: line.Depth, Variation: variation, LineMoves: line.Moves, priorScore: line.PriorScore})
	}
	return candidates, nil
}

func find(candidates []Candidate, name string) *Candidate {
	for i := range candidates {
		if candidates[i].UCI == name {
			return &candidates[i]
		}
	}
	return nil
}

func (d *Detector) review(ctx context.Context, pos *chess.Position, played string) (result Review, err error) {
	defer func() {
		if ctx.Err() != nil {
			result, err = Review{}, ctx.Err()
		} else if played != "" && errors.Is(err, engine.ErrIncompleteSearch) {
			move, _ := legalMove(pos, played)
			result, err = Review{Class: Unclassified, Played: &Candidate{UCI: played, SAN: san.Encode(pos, &move)}, AlgorithmVersion: ClassificationVersion}, nil
		}
		if err == nil && result.Played != nil {
			switch {
			case result.Class == Forced:
				result.Confidence = "legal"
			case result.Class == Unclassified:
				result.Confidence = "insufficient"
			case result.Confidence == "provisional":
			case result.Played.Depth < d.options.ProbeDepth:
				result.Confidence = "provisional"
			case result.Played.Depth >= max(d.options.ProbeDepth+1, d.options.VerifyDepth-2):
				result.Confidence = "verified"
			default:
				result.Confidence = "standard"
			}
			d.applyOpening(ctx, pos, &result)
			result.Classification = strings.ToLower(string(result.Class))
			result.Evidence = append(result.Evidence, result.PlayedEvidence(pos.String())...)
			if proof := result.Played.Verification; proof != nil {
				result.Evidence = append(result.Evidence,
					fmt.Sprintf("After %s, the verified line invests %.2f pawns of material. The compensation is %s.", proof.Acceptance.SAN, float64(proof.MaterialCommittedCP)/100, proof.Compensation))
				result.Evidence = append(result.Evidence, proof.Motifs...)
			}
		}
	}()
	if len(pos.ValidMovesUnsafe()) == 0 {
		return Review{}, errors.New("move review requires a legal move")
	}
	if _, ok := legalMove(pos, played); played != "" && !ok {
		return Review{}, errors.New("the played move is illegal in this position")
	}
	if err := ctx.Err(); err != nil {
		return Review{}, err
	}
	if played != "" && len(pos.ValidMovesUnsafe()) == 1 {
		move, _ := legalMove(pos, played)
		return Review{Class: Forced, Played: &Candidate{UCI: played, SAN: san.Encode(pos, &move)}, AlgorithmVersion: ClassificationVersion}, nil
	}
	lines := d.options.CandidateLines
	if lines == 0 {
		lines = 3
	}
	candidates, err := d.search(ctx, pos, nil, lines, false)
	if lines == 3 && len(pos.ValidMovesUnsafe()) >= 3 && errors.Is(err, engine.ErrIncompleteSearch) {
		candidates, err = d.search(ctx, pos, nil, 2, false)
	}
	if err != nil {
		return Review{}, err
	}
	roots := make([]string, 0, 4)
	for _, candidate := range candidates {
		roots = append(roots, candidate.UCI)
	}
	if played != "" && find(candidates, played) == nil {
		roots = append(roots, played)
		candidates, err = d.search(ctx, pos, roots, len(roots), false)
		if err != nil {
			return Review{}, err
		}
	}
	verificationPending := len(candidates) > 1 && d.shouldVerify(pos, candidates, played)
	probe := candidates
	if verificationPending {
		deeper, err := d.search(ctx, pos, nil, lines, true)
		if err == nil && played != "" && find(deeper, played) == nil {
			deepRoots := make([]string, 0, len(deeper)+1)
			for _, candidate := range deeper {
				deepRoots = append(deepRoots, candidate.UCI)
			}
			deepRoots = append(deepRoots, played)
			deeper, err = d.search(ctx, pos, deepRoots, len(deepRoots), true)
		}
		if err != nil && !errors.Is(err, engine.ErrIncompleteSearch) {
			return Review{}, err
		}
		if len(deeper) > 0 && deeper[0].Depth > candidates[0].Depth {
			candidates = deeper
			verificationPending = false
		}
	}
	previous, _ := ctx.Value(priorMovePointsKey{}).(*ExpectedPoints)
	review := gradeWithPrior(pos.Turn(), candidates, played, d.options, previous)
	if review.Class == Mistake || review.Class == Blunder {
		verified := candidates[0].Depth > probe[0].Depth &&
			candidates[0].Depth >= max(d.options.ProbeDepth+1, d.options.VerifyDepth-2) &&
			!d.options.unstableScore(pos.Turn(), *review.Best) &&
			!d.options.unstableScore(pos.Turn(), *review.Played)
		if verified {
			probeGrade := gradeWithPrior(pos.Turn(), probe, played, d.options, previous)
			verified = probeGrade.Class == Blunder ||
				(review.Class == Mistake && (probeGrade.Class == Mistake || probeGrade.Class == MissedOpportunity))
		}
		verificationPending = verificationPending || !verified
	}
	if verificationPending {
		review.Confidence = "provisional"
		review.Evidence = append(review.Evidence, "The available search iterations did not confirm a stable grade.")
	}
	if review.Class == MissedOpportunity {
		if previous, _ := ctx.Value(priorMovePointsKey{}).(*ExpectedPoints); previous != nil && openedWinningOpportunity(*previous) {
			review.Evidence = append(review.Evidence, "The opponent's preceding move opened a winning chance that this move gave up.")
		} else {
			review.Evidence = append(review.Evidence, "The deeper search confirmed a winning alternative that this move gave up.")
		}
	}
	if verificationPending || len(candidates) < 2 || candidates[0].Depth < max(d.options.ProbeDepth+1, d.options.VerifyDepth-2) {
		return review, nil
	}
	if review.MissedMate > 0 {
		return review, nil
	}
	if err := d.verifyGreatFlip(ctx, pos, probe[0], &review); err != nil {
		return Review{}, err
	}
	for i := range candidates[:min(2, len(candidates))] {
		move := &candidates[i]
		if !d.competitive(pos.Turn(), candidates, move) {
			if i == 0 && move.UCI == played {
				if alt := d.decisiveAlternative(pos.Turn(), candidates, move); alt != nil {
					if legal, ok := legalMove(pos, played); ok && len(d.offers(pos, legal)) > 0 {
						review.Evidence = append(review.Evidence, fmt.Sprintf("Stockfish also found a winning alternative at depth %d (%s). This rules out Brilliant.", alt.Depth, strings.Join(alt.Variation, " ")))
					}
				}
			}
			continue
		}
		if err := d.verifySacrifice(ctx, pos, move); err != nil {
			if errors.Is(err, engine.ErrIncompleteSearch) {
				if move.UCI == played {
					review.Evidence = append(review.Evidence, "The sacrifice check did not finish. The grade reflects the root analysis only.")
				}
				continue
			}
			return Review{}, err
		}
		if move.Verification != nil && (review.Exceptional == nil || move.Brilliance > review.Exceptional.Brilliance) {
			review.Exceptional = move
		}
	}
	if review.Played != nil && review.Played.Verification != nil && review.WinChance != nil &&
		review.WinChance.Loss <= .02 && review.WinChance.Played >= .45 &&
		(review.WinChance.Best < .90 || review.Best.Score.Kind == "mate" || d.options.GradingModel == StockfishWDLModel) {
		review.Class = Brilliant
	} else if review.Played != nil && review.Exceptional != nil && materiallyWorse(pos.Turn(), *review.Played, *review.Exceptional, 100) {
		review.MissedSacrifice = true
		if d.options.GradingModel == StockfishWDLModel && review.Class != Blunder {
			review.Class = MissedOpportunity
		}
	}
	return review, nil
}

func (d *Detector) shouldVerify(pos *chess.Position, candidates []Candidate, played string) bool {
	for i := range candidates[:min(2, len(candidates))] {
		candidate := &candidates[i]
		move, _ := legalMove(pos, candidate.UCI)
		if d.competitive(pos.Turn(), candidates, candidate) && len(d.offers(pos, move)) > 0 {
			return true
		}
	}
	return needsGradeVerification(pos.Turn(), candidates, played, d.options)
}

func greatFlip(before, after float64) bool {
	return (before < .40 && after >= .50) || (before < .55 && after >= .70)
}

// An independent search of the child corroborates a promising evaluation
// change. Ordinary loss and accuracy still use comparable root scores.
func (d *Detector) verifyGreatFlip(ctx context.Context, pos *chess.Position, probe Candidate, review *Review) error {
	if review.GradingModel != WinPercentModel || review.WinChance == nil || review.WinChance.Loss > .015 ||
		(review.Class != Best && review.Class != Excellent) || review.Played.Depth <= probe.Depth {
		return nil
	}
	mover := pos.Turn()
	before := winFraction(mover, probe.Score)
	if !greatFlip(before, review.WinChance.Played) {
		return nil
	}
	move, _ := legalMove(pos, review.Played.UCI)
	child := pos.Update(&move)
	if len(child.ValidMovesUnsafe()) == 0 {
		return nil
	}
	lines, err := d.search(withHistoryContinuation(ctx, pos, move, child), child, nil, 1, true)
	if errors.Is(err, engine.ErrIncompleteSearch) {
		return nil
	}
	if err != nil {
		return err
	}
	after := winFraction(mover, lines[0].Score)
	if lines[0].Depth >= max(d.options.ProbeDepth+1, d.options.VerifyDepth-2) && greatFlip(before, after) {
		review.Class = Great
		review.Evidence = append(review.Evidence, fmt.Sprintf("The initial root estimate was %.1f%%. The independent continuation confirmed %.1f%% at depth %d.", 100*before, 100*after, lines[0].Depth))
	}
	return nil
}
