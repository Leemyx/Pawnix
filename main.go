package main

import (
	"context"
	"embed"
	"log"
	"os"
	"time"

	"chessnexus/internal/engine"
	"chessnexus/internal/pubapi"
	"chessnexus/internal/storage"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}

func run() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	store, storageErr := storage.OpenDefault(ctx)
	cancel()
	if storageErr != nil {
		log.Printf("Initialize local storage: %v", storageErr)
	} else {
		defer store.Close()
	}

	var restoreSafety, restoreError string
	if store != nil {
		restoreCtx, stopRestore := context.WithTimeout(context.Background(), 2*time.Minute)
		var err error
		restoreSafety, err = store.ApplyPendingRestore(restoreCtx)
		stopRestore()
		if err != nil {
			restoreError = err.Error()
			log.Printf("Restore local storage: %v", err)
		}
	}
	manager := engine.New(loadEngineConfig(store))
	defer manager.Close()
	patriciaPrefs := loadPatriciaSettings(store)
	patricia := engine.NewPatricia(patriciaPrefs.Config, patriciaPrefs.Enabled)
	defer patricia.Close()
	lc0Prefs := loadOptionalEngine(store, lc0Setting, engine.DefaultLc0Config(), engine.ValidateLc0Config)
	lc0 := engine.NewLc0(lc0Prefs.Config, lc0Prefs.Enabled)
	defer lc0.Close()
	maiaPrefs := loadOptionalEngine(store, maiaSetting, engine.DefaultMaiaConfig(), engine.ValidateMaiaConfig)
	if maiaPrefs.Config.Path == "" {
		maiaPrefs.Config.Path = lc0Prefs.Config.Path
	}
	maia := engine.NewMaia(maiaPrefs.Config, maiaPrefs.Enabled)
	defer maia.Close()
	app := &App{pubAPI: pubapi.New(), store: store, storageErr: storageErr, engine: manager, patricia: patricia, lc0: lc0, maia: maia,
		restoreSafety: restoreSafety, restoreError: restoreError}
	return wails.Run(&options.App{
		Title:            "Chess Nexus",
		Width:            1240,
		Height:           800,
		MinWidth:         640,
		MinHeight:        520,
		BackgroundColour: options.NewRGB(15, 16, 24),
		AssetServer:      &assetserver.Options{Assets: assets},
		Windows:          &windows.Options{Theme: windows.Dark},
		OnStartup:        func(ctx context.Context) { app.ctx = ctx },
		OnShutdown: func(context.Context) {
			manager.Close()
			patricia.Close()
			lc0.Close()
			maia.Close()
		},
		Bind: []any{app},
	})
}
