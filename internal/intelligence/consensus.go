package intelligence

import (
	"context"
	"errors"
	"slices"

	"chessnexus/internal/engine"
	"github.com/corentings/chess/v2"
)

const (
	StylePositional Style = "Positional"
	StyleTactical   Style = "Tactical"
	StyleBrilliant  Style = "Brilliant"
	StyleHumanLike  Style = "Human-like"
	StyleEndgame    Style = "Endgame"
	StyleCustom     Style = "Custom"
)

type StyleWeights struct {
	Aggression int `json:"aggression"`
	Defense    int `json:"defense"`
	Tactical   int `json:"tactical"`
	Positional int `json:"positional"`
	Sacrifice  int `json:"sacrifice"`
	KingSafety int `json:"kingSafety"`
	Initiative int `json:"initiative"`
	Human      int `json:"human"`
	Objective  int `json:"objective"`
}

type StyleProfile struct {
	Name         string       `json:"name"`
	Style        Style        `json:"style"`
	LossBudgetCP int          `json:"lossBudgetCP"`
	Weights      StyleWeights `json:"weights"`
}

func (p StyleProfile) Validate() error {
	switch p.Style {
	case StyleBest, StyleAggressive, StyleHyperAggressive, StyleDefensive, StylePositional, StyleTactical, StyleBrilliant, StyleHumanLike, StyleEndgame, StyleCustom:
	default:
		return errors.New("unknown recommendation style")
	}
	if p.LossBudgetCP < 0 || p.LossBudgetCP > 150 {
		return errors.New("loss budget must be between 0 and 150 centipawns")
	}
	if p.Style != StyleCustom {
		return nil
	}
	total := 0
	for _, w := range p.weights() {
		if w < 0 || w > 100 {
			return errors.New("style weights must be between 0 and 100")
		}
		total += w
	}
	if total == 0 {
		return errors.New("provide at least one positive style weight")
	}
	return nil
}

func (p StyleProfile) weights() []int {
	w := p.Weights
	return []int{w.Aggression, w.Defense, w.Tactical, w.Positional, w.Sacrifice, w.KingSafety, w.Initiative, w.Human, w.Objective}
}

type Source struct {
	Name     string
	Analyzer engine.Analyzer
}

type StyleScores struct {
	Aggression int `json:"aggression"`
	Defense    int `json:"defense"`
	Tactical   int `json:"tactical"`
	Positional int `json:"positional"`
	Brilliance int `json:"brilliance"`
	Human      int `json:"human"`
	Endgame    int `json:"endgame"`
	KingSafety int `json:"kingSafety"`
	Initiative int `json:"initiative"`
	Objective  int `json:"objective"`
}

type VerifiedMove struct {
	UCI           string         `json:"uci"`
	SAN           string         `json:"san"`
	Score         engine.Score   `json:"score"`
	LossCP        *int           `json:"lossCP"`
	Depth         int            `json:"depth"`
	PV            []string       `json:"pv"`
	Moves         []string       `json:"moves"`
	Sources       []string       `json:"sources"`
	CoachingFacts []CoachingFact `json:"-"`
	Evidence      []string       `json:"evidence"`
	Scores        StyleScores    `json:"scores"`
	RankScore     int            `json:"rankScore"`
	Verified      bool           `json:"verified"`
	Confidence    string         `json:"confidence"`
}

type Comparison struct {
	Best        *VerifiedMove  `json:"best"`
	Moves       []VerifiedMove `json:"moves"`
	Sources     []string       `json:"sources"`
	Unavailable []string       `json:"unavailable"`
}

// Compare runs source engines in sequence. Their raw scores are never used
// to evaluate quality. Stockfish evaluates every shortlisted root together.
func (d *Detector) Compare(ctx context.Context, fen string, profile StyleProfile, sources []Source) (Comparison, error) {
	if err := profile.Validate(); err != nil {
		return Comparison{}, err
	}
	setup, err := chess.FEN(fen)
	if err != nil {
		return Comparison{}, err
	}
	pos := chess.NewGame(setup).Position()
	legal := len(pos.ValidMovesUnsafe())
	if legal == 0 {
		return Comparison{}, nil
	}
	baseline, err := d.search(ctx, pos, nil, 3, false)
	if err != nil {
		return Comparison{}, err
	}
	origin := map[string][]string{}
	for _, move := range baseline {
		origin[move.UCI] = []string{"Stockfish"}
	}
	result := Comparison{Sources: []string{"Stockfish"}}
	// Place the source most relevant to the requested style first. One leading
	// root from each engine gets a slot before filling remaining slots.
	preferred := map[Style]string{StyleAggressive: "Patricia", StyleHyperAggressive: "Patricia", StylePositional: "Lc0", StyleHumanLike: "Maia"}[profile.Style]
	ordered := slices.Clone(sources)
	slices.SortStableFunc(ordered, func(a, b Source) int {
		if a.Name == b.Name {
			return 0
		}
		if a.Name == preferred {
			return -1
		}
		if b.Name == preferred {
			return 1
		}
		return 0
	})
	var groups [][]string
	for _, source := range ordered {
		if source.Analyzer == nil || source.Name == "" || slices.Contains(result.Sources, source.Name) {
			continue
		}
		proposed, err := source.Analyzer.Analyze(ctx, engine.Search{FEN: pos.String(), LegalMoves: legal, Lines: min(2, legal), Depth: d.options.ProbeDepth, TimeMS: d.options.ProbeMS})
		if ctx.Err() != nil {
			return Comparison{}, ctx.Err()
		}
		if err != nil {
			result.Unavailable = append(result.Unavailable, source.Name)
			continue
		}
		var moves []string
		for _, line := range proposed.Lines {
			if len(line.Moves) == 0 {
				continue
			}
			move := line.Moves[0]
			if _, ok := legalMove(pos, move); !ok || slices.Contains(moves, move) {
				continue
			}
			moves = append(moves, move)
			origin[move] = append(origin[move], source.Name)
		}
		if len(moves) == 0 {
			result.Unavailable = append(result.Unavailable, source.Name)
			continue
		}
		result.Sources = append(result.Sources, source.Name)
		groups = append(groups, moves)
	}
	roots := []string{baseline[0].UCI}
	add := func(move string) {
		if len(roots) < 5 && !slices.Contains(roots, move) {
			roots = append(roots, move)
		}
	}
	for _, group := range groups {
		add(group[0])
	}
	for _, move := range baseline[1:] {
		add(move.UCI)
	}
	for _, group := range groups {
		for _, move := range group[1:] {
			add(move)
		}
	}
	// Add forcing legal moves when the engines left space in the shortlist.
	if profile.Style == StyleTactical || profile.Style == StyleBrilliant {
		for move := range pos.ValidMovesIter {
			if move.HasTag(chess.Check) || move.HasTag(chess.Capture) || move.Promo() != chess.NoPieceType {
				add(uci.Encode(pos, &move))
			}
		}
	}
	candidates, err := d.search(ctx, pos, roots, len(roots), true)
	if err != nil {
		return Comparison{}, err
	}
	if materiallyWorse(pos.Turn(), candidates[0], baseline[0], profile.LossBudgetCP+1) {
		candidates = baseline
	}
	best := candidates[0]
	for i, move := range candidates {
		if ctx.Err() != nil {
			return Comparison{}, ctx.Err()
		}
		if i > 0 && !allowedStyleMove(pos.Turn(), move, best, profile.LossBudgetCP) {
			continue
		}
		if (profile.Style == StyleBrilliant || profile.Style == StyleCustom) && i < 2 && len(candidates) > 1 &&
			move.Depth >= d.options.VerifyDepth-2 && d.competitive(pos.Turn(), candidates, &move) {
			if err := d.verifySacrifice(ctx, pos, &move); err != nil {
				return Comparison{}, err
			}
		}
		item := d.describeVerified(pos, move, best, origin[move.UCI], profile)
		if i == 0 {
			result.Best = &item
		}
		if profile.Style != StyleBrilliant || move.Verification != nil {
			result.Moves = append(result.Moves, item)
		}
	}
	if profile.Style != StyleBest {
		slices.SortStableFunc(result.Moves, func(a, b VerifiedMove) int { return b.RankScore - a.RankScore })
	}
	return result, nil
}

func recommendationScore(profile StyleProfile, s StyleScores, e StyleEvidence) int {
	switch profile.Style {
	case StyleAggressive:
		return s.Aggression
	case StyleHyperAggressive:
		return styleScore(StyleHyperAggressive, e)
	case StyleDefensive:
		return s.Defense
	case StyleTactical:
		return s.Tactical
	case StylePositional:
		return s.Positional
	case StyleBrilliant:
		return s.Brilliance
	case StyleHumanLike:
		return s.Human
	case StyleEndgame:
		return s.Endgame
	case StyleCustom:
		values := []int{s.Aggression, s.Defense, s.Tactical, s.Positional, s.Brilliance, s.KingSafety, s.Initiative, s.Human, s.Objective}
		sum, total := 0, 0
		for i, w := range profile.weights() {
			sum += values[i] * w
			total += w
		}
		return sum / total
	default:
		return s.Objective
	}
}
