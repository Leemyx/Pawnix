package main

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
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

func TestOfflineCoachMissedMate(t *testing.T) {
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "finish.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	app := App{ctx: t.Context(), store: store}
	if _, err := app.SaveCoachConfig(coach.Config{Length: "Brief"}); err != nil {
		t.Fatal(err)
	}
	const fen = "rnbqkbnr/pppp1ppp/8/4p3/6P1/5P2/PPPPP2P/RNBQKBNR b KQkq g3 0 2"
	app.lastReview = &verifiedReview{fen: fen, played: "b8c6", review: intelligence.Review{
		Played: &intelligence.Candidate{UCI: "b8c6", SAN: "Nc6", Variation: []string{"Nc6", "d3"}},
		Best:   &intelligence.Candidate{UCI: "d8h4", SAN: "Qh4#", Variation: []string{"Qh4#"}},
		Class:  intelligence.Excellent, MissedMate: 1,
	}}
	got, err := app.ExplainReviewedMoveOffline("finish", fen, "b8c6", "Plan")
	if err != nil || len(got.Facts) == 0 || !strings.Contains(got.Facts[0], "Qh4#") || !strings.Contains(got.Facts[0], "winning") {
		t.Fatalf("missed finish lesson: %+v, %v", got, err)
	}
}

func TestOfflineCoachLevelChangesInstruction(t *testing.T) {
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "level.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	app := App{ctx: t.Context(), store: store}
	const fen = "rnbqkbnr/pppp1ppp/8/4p3/8/5P2/PPPPP1PP/RNBQKBNR w KQkq e6 0 2"
	app.lastReview = &verifiedReview{fen: fen, played: "g2g4", review: intelligence.Review{
		Played: &intelligence.Candidate{UCI: "g2g4", SAN: "g4", Variation: []string{"g4", "Qh4#"}},
		Best:   &intelligence.Candidate{UCI: "b1c3", SAN: "Nc3"}, Class: intelligence.Blunder,
	}}
	for _, level := range []string{"Beginner", "Advanced"} {
		if _, err := app.SaveCoachConfig(coach.Config{Length: "Brief", Level: level}); err != nil {
			t.Fatal(err)
		}
		got, err := app.ExplainReviewedMoveOffline("level", fen, "g2g4", "Reply")
		if err != nil || strings.Contains(strings.Join(got.Facts, " "), "checkmate with the queen") != (level == "Beginner") {
			t.Fatalf("%s cue: %+v %v", level, got, err)
		}
	}
}

func TestExplicitOfflineCoachSkipsConfiguredModel(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		requests.Add(1)
		http.Error(w, "model unavailable", http.StatusServiceUnavailable)
	}))
	defer server.Close()
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "coach-mode.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	app := App{ctx: t.Context(), store: store}
	if _, err = app.SaveCoachConfig(coach.Config{Endpoint: server.URL + "/v1", Model: "local-model"}); err != nil {
		t.Fatal(err)
	}
	actual := &intelligence.Candidate{UCI: "e2e4", SAN: "e4", Depth: 12, Variation: []string{"e4", "e5"}}
	app.lastReview = &verifiedReview{fen: "position", played: actual.UCI,
		review: intelligence.Review{Played: actual, Best: actual, Class: intelligence.Best}}

	offline, err := app.ExplainReviewedMoveOffline("offline", "position", actual.UCI, "Reply")
	if err != nil || offline.Mode != "Offline Coach" || len(offline.Facts) == 0 || requests.Load() != 0 {
		t.Fatalf("offline explanation = %+v, %v, requests = %d", offline, err, requests.Load())
	}
	advanced, err := app.ExplainReviewedMove("advanced", "position", actual.UCI, "Reply")
	if err != nil || advanced.Mode != "Verified evidence" || len(advanced.Facts) == 0 || requests.Load() == 0 {
		t.Fatalf("advanced fallback = %+v, %v, requests = %d", advanced, err, requests.Load())
	}
}

func TestCoachFocusUsesVerifiedPlanAndSacrifice(t *testing.T) {
	const fen = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
	evidence := intelligence.PlanCoachingFacts(fen, "g1f3")
	if len(evidence) == 0 || evidence[0].Kind != intelligence.EvidencePlan {
		t.Fatalf("missing development evidence: %v", evidence)
	}
	facts := focusedFacts("Sacrifice", nil, "Verified continuation: Nf3", []string{"Nf3"}, evidence)
	if !strings.Contains(facts[0], "no verified sacrifice") {
		t.Fatalf("unsupported sacrifice: %v", facts)
	}
}

func TestCoachFocusUsesCategoryIndependentOfWording(t *testing.T) {
	evidence := []intelligence.CoachingFact{
		{Kind: intelligence.EvidenceContext, Text: "Stockfish reply: checkmate"},
		{Kind: intelligence.EvidenceThreat, Text: "Regele este în șah."},
		{Kind: intelligence.EvidenceSacrifice, Text: "Compensație verificată."},
	}
	for focus, want := range map[string]string{"Threats": evidence[1].Text, "Sacrifice": evidence[2].Text} {
		got := focusedFacts(focus, nil, "Verified continuation", nil, evidence)
		if got[0] != want {
			t.Errorf("%s: first fact = %q, want %q", focus, got[0], want)
		}
	}
}
