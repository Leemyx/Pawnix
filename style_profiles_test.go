package main

import (
	"path/filepath"
	"testing"

	"chessnexus/internal/intelligence"
	"chessnexus/internal/storage"
)

func TestStyleProfilesPersistWithReplacement(t *testing.T) {
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	app := App{store: store, ctx: t.Context()}
	p := intelligence.StyleProfile{Name: "Solid", Style: intelligence.StyleCustom, LossBudgetCP: 15, Weights: intelligence.StyleWeights{Defense: 80}}
	if _, err := app.SaveStyleProfile(p); err != nil {
		t.Fatal(err)
	}
	p.Name, p.LossBudgetCP = "solid", 20
	if _, err := app.SaveStyleProfile(p); err != nil {
		t.Fatal(err)
	}
	got, err := app.StyleProfiles()
	if err != nil || len(got) != 1 || got[0] != p {
		t.Fatalf("stored %+v: %v", got, err)
	}
}
