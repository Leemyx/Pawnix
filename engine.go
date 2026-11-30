package main

import (
	"context"
	"encoding/json"
	"log"
	"time"

	"chessnexus/internal/engine"
	"chessnexus/internal/storage"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const engineSetting = "stockfish"

func loadEngineConfig(store *storage.Store) engine.Config {
	defaults := engine.DefaultConfig()
	if store == nil {
		return defaults
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	data, err := store.Setting(ctx, engineSetting)
	if err == nil && data == "" {
		return defaults
	}
	var config engine.Config
	if err == nil {
		err = json.Unmarshal([]byte(data), &config)
	}
	if err == nil {
		config, err = engine.ValidateConfig(config)
	}
	if err != nil {
		log.Printf("Read Stockfish settings: %v", err)
		return defaults
	}
	return config
}

func (app *App) EngineStatus() engine.Status { return app.engine.Status() }

func (app *App) PickStockfish() (string, error) {
	filters := []runtime.FileFilter{
		{DisplayName: "Windows executables", Pattern: "*.exe"},
		{DisplayName: "All files", Pattern: "*"},
	}
	return runtime.OpenFileDialog(app.ctx, runtime.OpenDialogOptions{Title: "Select Stockfish executable", Filters: filters})
}

func (app *App) SaveEngineConfig(config engine.Config) (engine.Status, error) {
	config, err := engine.ValidateConfig(config)
	if err != nil {
		return engine.Status{}, err
	}
	if app.storageErr != nil {
		return engine.Status{}, app.storageErr
	}
	app.engineSave.Lock()
	defer app.engineSave.Unlock()

	data, err := json.Marshal(config)
	if err != nil {
		return engine.Status{}, err
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	if err := app.store.SaveSetting(ctx, engineSetting, string(data)); err != nil {
		return engine.Status{}, err
	}
	return app.engine.Configure(config), nil
}

func (app *App) StartPositionAnalysis(fen string, legalMoves, revision int) (int, error) {
	return app.engine.Start(fen, legalMoves, revision)
}

func (app *App) PositionAnalysis(id int) engine.Analysis {
	return app.engine.Result(id)
}

func (app *App) StopPositionAnalysis(id int, discard bool) {
	app.engine.Stop(id, discard)
}
