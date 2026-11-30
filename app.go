package main

import (
	"context"
	"sync"
	"time"

	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
	"chessnexus/internal/pubapi"
	"chessnexus/internal/storage"
)

// App defines the desktop API consumed by the frontend.
type App struct {
	ctx           context.Context
	pubAPI        *pubapi.Client
	store         *storage.Store
	storageErr    error
	engine        *engine.Manager
	patricia      *engine.Manager
	lc0           *engine.Manager
	maia          *engine.Manager
	engineSave    sync.Mutex
	verifyMu      sync.Mutex
	verifyStop    context.CancelFunc
	verifyID      int
	verifyName    string
	activeName    string
	activeID      int
	taskID        string
	taskExclusive bool
	taskCancel    context.CancelFunc
	lastCompare   *verifiedComparison
	lastReview    *verifiedReview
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
	return app.store.Status(ctx)
}
