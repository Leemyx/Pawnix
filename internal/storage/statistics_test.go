package storage

import (
	"path/filepath"
	"testing"
)

func TestStatisticsFilterPerspectiveAndReviewReplacement(t *testing.T) {
	ctx := t.Context()
	db, err := Open(ctx, filepath.Join(t.TempDir(), "stats.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	white := sampleGame()
	white.White, white.Black, white.Result, white.PlayedOn, white.TimeClass = "Learner", "Other", "1-0", "2026.11.20", "rapid"
	white.PGN = "[WhiteElo \"1220\"]\n[BlackElo \"1100\"]\n" + white.PGN
	black := white
	black.White, black.Black, black.Result, black.PlayedOn = "Other", "LEARNER", "1-0", "2026.10.12"
	ambiguous := white
	ambiguous.Black = "learner"
	unfinished := white
	unfinished.Result = "*"
	for _, game := range []GameInput{ambiguous, unfinished} {
		if _, err := db.SaveGames(ctx, []GameInput{game}); err != nil {
			t.Fatal(err)
		}
	}
	first, err := db.SaveGames(ctx, []GameInput{white})
	if err != nil {
		t.Fatal(err)
	}
	second, err := db.SaveGames(ctx, []GameInput{black})
	if err != nil {
		t.Fatal(err)
	}
	w := []ReviewMetrics{{Side: "w", Phase: "opening", Moves: 4, Scored: 2, Quality: 180},
		{Side: "b", Phase: "opening", Moves: 100, Scored: 100, Quality: 100}}
	if err := db.SaveReviewMetrics(ctx, first.FirstID, w); err != nil {
		t.Fatal(err)
	}
	b := []ReviewMetrics{{Side: "b", Phase: "endgame", Moves: 10, Blunders: 2, Scored: 8, Quality: 480}}
	if err := db.SaveReviewMetrics(ctx, second.FirstID, b); err != nil {
		t.Fatal(err)
	}
	w[0].Quality = 160
	if err := db.SaveReviewMetrics(ctx, first.FirstID, w); err != nil {
		t.Fatal(err)
	}
	bad := []ReviewMetrics{{Side: "b", Phase: "opening", Moves: 1, Blunders: 2}}
	if err := db.SaveReviewMetrics(ctx, second.FirstID, bad); err == nil {
		t.Fatal("invalid replacement was accepted")
	}
	found, err := db.PlayerStatistics(ctx, StatisticsFilter{Player: "learner"})
	if err != nil {
		t.Fatal(err)
	}
	if len(found.Sides) != 2 || found.Sides[0].Wins != 1 || found.Sides[1].Losses != 1 ||
		found.Overall.Games != 2 || found.Overall.Moves != 14 || found.Overall.Blunders != 2 || found.Overall.Scored != 10 ||
		found.Overall.Precision == nil || *found.Overall.Precision != 64 || len(found.Phases) != 2 ||
		len(found.Ratings) != 2 || found.Ratings[0].Elo != 1100 || found.Ratings[1].Elo != 1220 {
		t.Fatalf("report = %+v", found)
	}
	filtered, err := db.PlayerStatistics(ctx, StatisticsFilter{Player: "Learner", Side: "w", Since: "2026-11-01", TimeClass: "rapid"})
	if err != nil || len(filtered.Sides) != 1 || filtered.Overall.Precision == nil || *filtered.Overall.Precision != 80 || len(filtered.Ratings) != 1 {
		t.Fatalf("filtered report = %+v, error = %v", filtered, err)
	}
	empty, err := db.PlayerStatistics(ctx, StatisticsFilter{Player: "Missing"})
	if err != nil || len(empty.Sides) != 0 || empty.Overall.Precision != nil || empty.Overall.Games != 0 {
		t.Fatalf("empty report = %+v, error = %v", empty, err)
	}
	counts, err := db.GameCounts(ctx)
	if err != nil || counts.Completed != 3 || counts.Reviewed != 2 {
		t.Fatalf("library totals = %+v, error = %v", counts, err)
	}
	pending := white
	pending.PlayedOn, pending.TimeClass = "2026.10.01", "blitz"
	started, err := db.SaveGames(ctx, []GameInput{pending})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.SaveReviewCheckpoint(ctx, started.FirstID, "first settings", 0, "saved"); err != nil {
		t.Fatal(err)
	}
	if err := db.SaveReviewCheckpoint(ctx, started.FirstID, "other settings", 0, "saved"); err != nil {
		t.Fatal(err)
	}
	pending.PlayedOn = "2026.10.05"
	if _, err := db.SaveGames(ctx, []GameInput{pending}); err != nil {
		t.Fatal(err)
	}
	coverage, err := db.PlayerStatistics(ctx, StatisticsFilter{Player: "learner", Side: "w", TimeClass: "blitz"})
	if err != nil || len(coverage.Sides) != 1 || coverage.Sides[0].Wins != 2 || coverage.Overall.Games != 0 ||
		coverage.Coverage != (ReviewCoverage{InProgress: 1, NextGameID: started.FirstID}) {
		t.Fatalf("blitz coverage = %+v, error = %v", coverage, err)
	}
	coverage, err = db.PlayerStatistics(ctx, StatisticsFilter{Player: "learner", Since: "2026-11-01"})
	if err != nil || coverage.Coverage != (ReviewCoverage{}) {
		t.Fatalf("date-filtered coverage = %+v, error = %v", coverage, err)
	}
}
