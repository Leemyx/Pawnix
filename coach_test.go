package main

import (
	"path/filepath"
	"strings"
	"testing"

	"chessnexus/internal/coach"
	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
	"chessnexus/internal/storage"
)

func TestCoachUsesStoredReviewAndOptionalProfileOffline(t *testing.T) {
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "coach.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	app := App{ctx: t.Context(), store: store}
	loss := 150
	actual := &intelligence.Candidate{UCI: "e2e4", SAN: "e4", Depth: 12, Score: engine.Score{Kind: "cp", Value: 0}, Variation: []string{"e4", "e5"}}
	best := &intelligence.Candidate{UCI: "d2d4", SAN: "d4", Depth: 12, Score: engine.Score{Kind: "cp", Value: 150}, Variation: []string{"d4", "d5"}}
	app.lastReview = &verifiedReview{fen: "position", played: "e2e4", review: intelligence.Review{Played: actual, Best: best, Class: intelligence.Mistake, LossCP: &loss}}
	if _, err := app.ExplainReviewedMove("bad", "wrong", "e2e4", "Reply"); err == nil {
		t.Fatal("coach accepted an unmatched review")
	}
	got, err := app.ExplainReviewedMove("reply", "position", "e2e4", "Reply")
	if err != nil || got.Mode != "Verified evidence" || len(got.Facts) == 0 || !strings.Contains(got.Facts[0], "e5") {
		t.Fatalf("offline reply = %+v, %v", got, err)
	}
	snapshot := savedPlayerProfile{Profile: intelligence.PlayerProfile{Player: "PrivatePlayer", Weaknesses: []intelligence.Weakness{
		{Label: "Missed threats", Priority: 1, Practice: "Check the strongest legal reply."},
	}}}
	if err := app.saveEngineSetting(playerProfileSetting, snapshot); err != nil {
		t.Fatal(err)
	}
	got, err = app.ExplainReviewedMove("practice", "position", "e2e4", "Practicality")
	if err != nil || !strings.Contains(got.Facts[0], "Check the strongest legal reply") || strings.Contains(strings.Join(got.Facts, " "), "PrivatePlayer") {
		t.Fatalf("profile practice = %+v, %v", got, err)
	}
	if _, err := app.SaveCoachConfig(coach.Config{UseProfile: false, Length: "Brief"}); err != nil {
		t.Fatal(err)
	}
	got, err = app.ExplainReviewedMove("disabled", "position", "e2e4", "Practicality")
	if err != nil || len(got.Facts) != 2 || strings.Contains(strings.Join(got.Facts, " "), "player profile") {
		t.Fatalf("disabled profile = %+v, %v", got, err)
	}
}

func TestCoachFocusUsesVerifiedPlanAndSacrifice(t *testing.T) {
	const fen = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	evidence := intelligence.PlanEvidence(fen, "g1f3")
	if len(evidence) == 0 || !strings.Contains(evidence[0], "minor piece") {
		t.Fatalf("missing development evidence: %v", evidence)
	}
	facts := focusedFacts("Sacrifice", nil, "Verified continuation: Nf3", []string{"Nf3"}, evidence)
	if !strings.Contains(facts[0], "no verified sacrifice") {
		t.Fatalf("unsupported sacrifice: %v", facts)
	}
}
