package main

import (
	"context"
	"sync"
	"time"

	"chessnexus/internal/engine"
	"chessnexus/internal/integrations"
	"chessnexus/internal/intelligence"
	"chessnexus/internal/pubapi"
	"chessnexus/internal/storage"
)

// App defines the desktop API consumed by the frontend.
type App struct {
	ctx            context.Context
	pubAPI         *pubapi.Client
	gameSync       *integrations.Service
	store          *storage.Store
	storageErr     error
	restoreSafety  string
	restoreError   string
	engine         *engine.Manager
	patricia       *engine.Manager
	lc0            *engine.Manager
	maia           *engine.Manager
	engineSave     sync.Mutex
	verifyMu       sync.Mutex
	verifyStop     context.CancelFunc
	verifyID       int
	verifyName     string
	activeName     string
	activeID       int
	taskID         string
	taskGeneration uint64
	taskExclusive  bool
	taskCancel     context.CancelFunc
	lastCompare    *verifiedComparison
	lastReview     *verifiedReview
	studyChances   map[[32]byte]intelligence.ExpectedPoints // guarded by verifyMu
}

type verifiedComparison struct {
	fen   string
	style string
	moves []intelligence.VerifiedMove
}

func (app *App) StorageStatus() (storage.Status, error) {
	if app.storageErr != nil {
		return storage.Status{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	status, err := app.store.Status(ctx)
	status.RestoreSafetyBackup = app.restoreSafety
	status.RestoreError = app.restoreError
	return status, err
}
