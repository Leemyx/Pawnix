package main

import (
	"testing"
	"time"

	"chessnexus/internal/engine"
)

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
