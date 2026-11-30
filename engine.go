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
const patriciaSetting = "patricia"
const lc0Setting = "lc0"
const maiaSetting = "maia"

type optionalEngineSettings struct {
	Enabled bool          `json:"enabled"`
	Config  engine.Config `json:"config"`
}

func loadPatriciaSettings(store *storage.Store) optionalEngineSettings {
	return loadOptionalEngine(store, patriciaSetting, engine.DefaultPatriciaConfig(), engine.ValidatePatriciaConfig)
}

func loadOptionalEngine(store *storage.Store, key string, config engine.Config, validate func(engine.Config) (engine.Config, error)) optionalEngineSettings {
	defaults := optionalEngineSettings{Config: config}
	if store == nil {
		return defaults
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	data, err := store.Setting(ctx, key)
	if err == nil && data == "" {
		return defaults
	}
	var settings optionalEngineSettings
	if err == nil {
		err = json.Unmarshal([]byte(data), &settings)
	}
	if err == nil {
		settings.Config, err = validate(settings.Config)
	}
	if err != nil {
		log.Printf("Read %s settings: %v", key, err)
		return defaults
	}
	return settings
}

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

func (app *App) PatriciaStatus() engine.Status { return app.patricia.Status() }

func (app *App) PickStockfish() (string, error) { return app.pickEngine("Stockfish") }

func (app *App) PickPatricia() (string, error) { return app.pickEngine("Patricia") }

func (app *App) Lc0Status() engine.Status { return app.lc0.Status() }

func (app *App) PickLc0() (string, error) { return app.pickEngine("Lc0") }

func (app *App) MaiaStatus() engine.Status { return app.maia.Status() }

func (app *App) SaveMaiaConfig(config engine.Config, enabled bool) (engine.Status, error) {
	config, err := engine.ValidateMaiaConfig(config)
	if err != nil {
		return engine.Status{}, err
	}
	app.engineSave.Lock()
	defer app.engineSave.Unlock()
	if err := app.saveEngineSetting(maiaSetting, optionalEngineSettings{Config: config, Enabled: enabled}); err != nil {
		return engine.Status{}, err
	}
	if config.Path == "" {
		config.Path = app.lc0.Status().Config.Path
	}
	return app.maia.ConfigureEnabled(config, enabled), nil
}

func (app *App) PickLc0Weights() (string, error) {
	return runtime.OpenFileDialog(app.ctx, runtime.OpenDialogOptions{Title: "Select Lc0 network weights",
		Filters: []runtime.FileFilter{{DisplayName: "Network weights", Pattern: "*.pb.gz;*.pb;*.onnx"}, {DisplayName: "All files", Pattern: "*"}}})
}

func (app *App) SaveLc0Config(config engine.Config, enabled bool) (engine.Status, error) {
	config, err := engine.ValidateLc0Config(config)
	if err != nil {
		return engine.Status{}, err
	}
	app.engineSave.Lock()
	defer app.engineSave.Unlock()
	if err := app.saveEngineSetting(lc0Setting, optionalEngineSettings{Config: config, Enabled: enabled}); err != nil {
		return engine.Status{}, err
	}
	return app.lc0.ConfigureEnabled(config, enabled), nil
}

func (app *App) pickEngine(name string) (string, error) {
	filters := []runtime.FileFilter{
		{DisplayName: "Windows executables", Pattern: "*.exe"},
		{DisplayName: "All files", Pattern: "*"},
	}
	return runtime.OpenFileDialog(app.ctx, runtime.OpenDialogOptions{Title: "Select " + name + " executable", Filters: filters})
}

func (app *App) SaveEngineConfig(config engine.Config) (engine.Status, error) {
	config, err := engine.ValidateConfig(config)
	if err != nil {
		return engine.Status{}, err
	}
	app.engineSave.Lock()
	defer app.engineSave.Unlock()
	if err := app.saveEngineSetting(engineSetting, config); err != nil {
		return engine.Status{}, err
	}
	return app.engine.Configure(config), nil
}

func (app *App) SavePatriciaConfig(config engine.Config, enabled bool) (engine.Status, error) {
	config, err := engine.ValidatePatriciaConfig(config)
	if err != nil {
		return engine.Status{}, err
	}
	app.engineSave.Lock()
	defer app.engineSave.Unlock()
	if err := app.saveEngineSetting(patriciaSetting, optionalEngineSettings{Config: config, Enabled: enabled}); err != nil {
		return engine.Status{}, err
	}
	return app.patricia.ConfigureEnabled(config, enabled), nil
}

func (app *App) saveEngineSetting(key string, value any) error {
	if app.storageErr != nil {
		return app.storageErr
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	return app.store.SaveSetting(ctx, key, string(data))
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
