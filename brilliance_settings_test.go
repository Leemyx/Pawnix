package main

import (
	"path/filepath"
	"testing"

	"chessnexus/internal/storage"
)

func TestBrillianceSettingsPersistAndRejectUnsupportedValues(t *testing.T) {
	ctx := t.Context()
	dbPath := filepath.Join(t.TempDir(), "settings.db")
	store, err := storage.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	app := App{ctx: ctx, store: store}
	if defaults, err := app.BrilliancePreferences(); err != nil || defaults != defaultBrillianceSettings() {
		t.Fatalf("defaults: %+v %v", defaults, err)
	}
	selected := BrillianceSettings{InvestmentCP: 250, NearBestCP: 25, Rating: 2000, Experience: 2}
	if err := app.SaveBrilliancePreferences(selected); err != nil {
		t.Fatal(err)
	}
	bad := selected
	bad.NearBestCP = 1000
	if err := app.SaveBrilliancePreferences(bad); err == nil {
		t.Fatal("out-of-range loss accepted")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	app.store, err = storage.Open(ctx, dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer app.store.Close()
	if got, err := app.BrilliancePreferences(); err != nil || got != selected {
		t.Fatalf("restored: %+v %v", got, err)
	}
}
