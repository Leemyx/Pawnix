package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"chessnexus/internal/engine"
	"chessnexus/internal/storage"
)

func TestWritePGNReplacesFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "example.pgn")
	if err := os.WriteFile(path, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	const pgn = "1. e4 e5 *"
	if err := writePGN(path, pgn); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != pgn {
		t.Fatalf("export = %q, error = %v", data, err)
	}
	files, err := os.ReadDir(dir)
	if err != nil || len(files) != 1 {
		t.Fatalf("temporary file was retained: %v, %v", files, err)
	}
}

func TestEngineSettingsPersistAcrossRestarts(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "settings.db")
	store, err := storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if config := loadEngineConfig(store); config != engine.DefaultConfig() {
		t.Fatalf("default config = %+v", config)
	}
	preset := engine.Profiles()[2]
	preset.Path = filepath.Join(t.TempDir(), "stockfish.exe")
	manager := engine.New(preset)
	defer manager.Close()
	app := App{ctx: ctx, store: store, engine: manager}
	if _, err := app.SaveEngineConfig(preset); err != nil {
		t.Fatal(err)
	}
	invalid := preset
	invalid.MultiPV = 0
	if _, err := app.SaveEngineConfig(invalid); err == nil {
		t.Fatal("invalid configuration was saved")
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if config := loadEngineConfig(reopened); config != preset {
		t.Fatalf("persisted config = %+v, want %+v", config, preset)
	}
}

func TestPatriciaSettingsAreOptionalAndPersisted(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "settings.db")
	store, err := storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defaults := loadPatriciaSettings(store)
	if defaults.Enabled || defaults.Config != engine.DefaultPatriciaConfig() {
		t.Fatalf("default Patricia settings = %+v", defaults)
	}
	manager := engine.NewPatricia(defaults.Config, false)
	defer manager.Close()
	app := App{ctx: ctx, store: store, patricia: manager}
	config := defaults.Config
	config.Path = filepath.Join(t.TempDir(), "patricia.exe")
	config.Depth++
	if _, err := app.SavePatriciaConfig(config, true); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	if got := loadPatriciaSettings(reopened); got != (optionalEngineSettings{Config: config, Enabled: true}) {
		t.Fatalf("saved Patricia config = %+v", got)
	}
	app.store = reopened
	if status, err := app.SavePatriciaConfig(config, false); err != nil || status.Kind != "disabled" {
		t.Fatalf("disable Patricia = %+v, %v", status, err)
	}
	if got := loadPatriciaSettings(reopened); got != (optionalEngineSettings{Config: config}) {
		t.Fatalf("disabled Patricia config = %+v", got)
	}
	if loadEngineConfig(reopened) != engine.DefaultConfig() {
		t.Fatal("saving Patricia changed the Stockfish settings")
	}
}

func TestLc0SettingsPersistIndependently(t *testing.T) {
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "settings.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	config := engine.DefaultLc0Config()
	manager := engine.NewLc0(config, false)
	defer manager.Close()
	app := App{ctx: t.Context(), store: store, lc0: manager}
	config.Backend = "onnx-dml"
	config.Weights = filepath.Join(t.TempDir(), "model.pb.gz")
	if _, err := app.SaveLc0Config(config, false); err != nil {
		t.Fatal(err)
	}
	got := loadOptionalEngine(store, lc0Setting, engine.DefaultLc0Config(), engine.ValidateLc0Config)
	if got != (optionalEngineSettings{Config: config}) || loadPatriciaSettings(store).Config != engine.DefaultPatriciaConfig() {
		t.Fatalf("unexpected optional engine settings: %+v", got)
	}
}

func TestStorageStatusReportsInitializationError(t *testing.T) {
	want := errors.New("database directory is unavailable")
	app := App{storageErr: want}
	if _, err := app.StorageStatus(); !errors.Is(err, want) {
		t.Fatalf("StorageStatus error = %v, want %v", err, want)
	}
}
