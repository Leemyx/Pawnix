package main

import (
	"encoding/json"
	"testing"
	"time"

	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
)

func TestStudyCacheRejectsPartialOrStaleEvidence(t *testing.T) {
	r := intelligence.Review{Class: intelligence.Forced, Classification: "forced", Confidence: "legal",
		AlgorithmVersion: intelligence.ClassificationVersion, Played: &intelligence.Candidate{UCI: "e2e4"}}
	raw, _ := json.Marshal(r)
	if _, ok := decodeStudyReview(string(raw), "e2e4"); !ok {
		t.Fatal("lost forced move")
	}
	for _, bad := range []string{string(raw[:len(raw)-1]), "{}", "null"} {
		if _, ok := decodeStudyReview(bad, "e2e4"); ok {
			t.Fatal("accepted corrupt record")
		}
	}
	if _, ok := decodeStudyReview(string(raw), "e2e3"); ok {
		t.Fatal("accepted wrong played move")
	}
	r.AlgorithmVersion = "win-percent-v6"
	raw, _ = json.Marshal(r)
	if _, ok := decodeStudyReview(string(raw), "e2e4"); ok {
		t.Fatal("accepted outdated evidence")
	}
	a := studyPrefix("a", "fen", []string{"e2e4"})
	if a == studyPrefix("b", "fen", []string{"e2e4"}) || a == studyPrefix("a", "fen", []string{"e2e3"}) {
		t.Fatal("history or configuration collision")
	}
}

func TestStudyTaskCancellationAndReplacement(t *testing.T) {
	app := App{ctx: t.Context()}
	first, finishFirst, err := app.beginStudyTask("first")
	if err != nil {
		t.Fatal(err)
	}
	defer finishFirst()
	second, finishSecond, err := app.beginStudyTask("second")
	if err != nil {
		t.Fatal(err)
	}
	defer finishSecond()
	if first.Err() == nil || second.Err() != nil {
		t.Fatal("replacement did not cancel only the older request")
	}
	app.CancelStudyTask("first")
	if second.Err() != nil {
		t.Fatal("stale cancellation affected the current request")
	}
	app.CancelStudyTask("second")
	if second.Err() == nil {
		t.Fatal("current request survived cancellation")
	}
}

func TestRepeatedTaskIDDoesNotDetachReplacement(t *testing.T) {
	app := App{ctx: t.Context()}
	_, oldDone, _ := app.beginStudyTask("same")
	current, done, _ := app.beginStudyTask("same")
	defer done()
	oldDone()
	app.CancelStudyTask("same")
	if current.Err() == nil {
		t.Fatal("old task detached the replacement cancellation handle")
	}
}

func TestPositionSearchDoesNotCancelGameReview(t *testing.T) {
	app := App{ctx: t.Context()}
	ctx, done, err := app.startStudyTask("game", time.Minute, true)
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	if _, err := app.StartEngineAnalysis("Stockfish", "", 0, 0); err == nil || ctx.Err() != nil {
		t.Fatalf("position search interrupted review: %v / %v", err, ctx.Err())
	}
}

func TestMoveReviewRespectsBatterySaverBudget(t *testing.T) {
	app := App{ctx: t.Context()}
	config := engine.Profiles()[0]
	options := app.studyOptions(config)
	if config.Profile != "Battery Saver" || options.VerifyDepth > config.Depth || options.ProbeDepth > config.Depth || options.ProbeMS > config.TimeMS || options.VerifyMS > config.TimeMS {
		t.Fatalf("move review exceeded battery profile: %+v, %+v", config, options)
	}
}
