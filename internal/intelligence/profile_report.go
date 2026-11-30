package intelligence

import (
	"cmp"
	"slices"
)

const ProfileWindow = 20

type ProfileWindowStats struct {
	Games      int `json:"games"`
	Moves      int `json:"moves"`
	Decisions  int `json:"decisions"`
	Timed      int `json:"timed"`
	TimedGames int `json:"timedGames"`
}

type Weakness struct {
	Category     string           `json:"category"`
	Label        string           `json:"label"`
	Count        int              `json:"count"`
	Games        int              `json:"games"`
	Severity     float64          `json:"severity"`
	Rate         float64          `json:"rate"`
	PreviousRate *float64         `json:"previousRate"`
	Confidence   string           `json:"confidence"`
	Priority     int              `json:"priority"`
	Practice     string           `json:"practice"`
	Examples     []ProfileExample `json:"examples"`
}

type PlayerProfile struct {
	Player     string             `json:"player"`
	Recent     ProfileWindowStats `json:"recent"`
	Previous   ProfileWindowStats `json:"previous"`
	Weaknesses []Weakness         `json:"weaknesses"`
}

var weaknessDescriptions = map[string]struct{ label, practice string }{
	"hanging":        {"Undefended pieces", "Before committing to a move, identify your undefended minor pieces, rooks and queen. Replay the examples and compare with Stockfish's defensive move."},
	"material_loss":  {"Material losses", "Replay the example up to the last capture and count the material after each recapture before choosing your move."},
	"fork":           {"Missed forks", "List checks and attacks on valuable pieces. In each example, find a move that attacks two targets and calculate how it wins material."},
	"pin":            {"King pins", "Trace the bishop, rook and queen lines to both kings. Check whether the pinned piece can legally move before relying on it."},
	"double_attack":  {"Missed double attacks", "List the opponent's vulnerable pieces and test moves that threaten at least two targets in the same turn."},
	"missed_mate":    {"Missed forced mates", "Start with all legal checks. For each candidate, list every king escape, capture and block before extending the line."},
	"ignored_threat": {"Missed threats", "Before choosing a move, name the opponent's strongest capture or check. Replay the example and verify whether your move actually prevents it."},
	"development":    {"Development delays", "Revisit the opening examples and compare a developing knight or bishop move with the move you played."},
	"center":         {"Central control", "In each example, count your control of d4, e4, d5 and e5 before and after the stronger move."},
	"king_safety":    {"King safety", "Mark the squares around your king that the opponent controls and calculate their strongest check before opening more lines."},
	"opening":        {"Opening errors", "Replay the examples through move 12 and identify the first decision where the stronger continuation develops a piece or meets a concrete threat."},
	"middlegame":     {"Middlegame errors", "At each example, write down the opponent's threat and compare two candidate moves against their strongest reply."},
	"endgame":        {"Endgame errors", "Replay the example from both sides. Calculate king activity, pawn promotion races and exchanges before comparing with Stockfish."},
	"conversion":     {"Lost advantages", "Start from each advantageous example and practice keeping the advantage against Stockfish's strongest resistance."},
	"time_pressure":  {"Errors under time pressure", "Replay these positions without a timer first. Then practice the same decisions with a clock and reserve time for forcing replies."},
}

func BuildPlayerProfile(player string, games []ProfileGameResult) PlayerProfile {
	cut := min(ProfileWindow, len(games))
	recent := games[:cut]
	previous := games[cut:min(2*ProfileWindow, len(games))]
	currentStats, oldStats := profileStats(recent), profileStats(previous)
	profile := PlayerProfile{
		Player: player, Recent: currentStats, Previous: oldStats,
		Weaknesses: make([]Weakness, 0, len(weaknessDescriptions)),
	}
	for category, description := range weaknessDescriptions {
		count, severity, matchingGames, examples := profileCounts(recent, category)
		oldCount, _, _, _ := profileCounts(previous, category)
		if count == 0 && oldCount == 0 {
			continue
		}
		denominator, oldDenominator := currentStats.Decisions, oldStats.Decisions
		if category == "time_pressure" {
			if currentStats.Timed < 20 || currentStats.TimedGames < 2 {
				continue
			}
			denominator, oldDenominator = currentStats.Timed, oldStats.Timed
			if oldStats.Timed < 20 || oldStats.TimedGames < 2 {
				oldDenominator = 0
			}
		}
		item := Weakness{
			Category: category, Label: description.label, Count: count, Games: matchingGames,
			Confidence: "Limited sample", Practice: description.practice, Examples: examples,
		}
		if matchingGames >= 2 {
			item.Confidence = "Repeated evidence"
		}
		if matchingGames >= 5 && currentStats.Games >= 10 {
			item.Confidence = "Broader sample"
		}
		if count > 0 {
			item.Severity = float64(severity) / float64(count)
		}
		if denominator > 0 {
			item.Rate = float64(count) * 100 / float64(denominator)
		}
		if currentStats.Games == ProfileWindow && oldStats.Games == ProfileWindow && oldDenominator >= 20 && denominator >= 20 {
			rate := float64(oldCount) * 100 / float64(oldDenominator)
			item.PreviousRate = &rate
		}
		if item.Count > 0 || item.PreviousRate != nil {
			profile.Weaknesses = append(profile.Weaknesses, item)
		}
	}
	slices.SortFunc(profile.Weaknesses, func(a, b Weakness) int {
		if order := cmp.Compare(boolInt(b.Games >= 2 && !phaseCategory(b.Category)), boolInt(a.Games >= 2 && !phaseCategory(a.Category))); order != 0 {
			return order
		}
		if order := cmp.Compare(b.Rate*b.Severity, a.Rate*a.Severity); order != 0 {
			return order
		}
		return cmp.Compare(a.Category, b.Category)
	})
	priority := 0
	for i := range profile.Weaknesses {
		if profile.Weaknesses[i].Games >= 2 && priority < 3 {
			priority++
			profile.Weaknesses[i].Priority = priority
		}
	}
	return profile
}

func phaseCategory(category string) bool {
	return category == "opening" || category == "middlegame" || category == "endgame"
}

func profileStats(games []ProfileGameResult) ProfileWindowStats {
	stats := ProfileWindowStats{Games: len(games)}
	for _, result := range games {
		stats.Moves += result.Analyzed
		stats.Decisions += result.Decisions
		stats.Timed += result.Timed
		if result.Timed > 0 {
			stats.TimedGames++
		}
	}
	return stats
}

func profileCounts(games []ProfileGameResult, category string) (int, int, int, []ProfileExample) {
	count, severity, matching := 0, 0, 0
	examples := make([]ProfileExample, 0, 3)
	for _, result := range games {
		if finding, ok := result.Findings[category]; ok {
			count += finding.Count
			severity += finding.Severity
			matching++
			if len(examples) < 3 {
				examples = append(examples, finding.Example)
			}
		}
	}
	return count, severity, matching, examples
}
