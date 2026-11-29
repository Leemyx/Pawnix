package main

import (
	"context"
	"time"

	"chessnexus/internal/storage"
)

// App defines the desktop API consumed by the frontend.
type App struct {
	ctx        context.Context
	store      *storage.Store
	storageErr error
}

func (app *App) StorageStatus() (storage.Status, error) {
	if app.storageErr != nil {
		return storage.Status{}, app.storageErr
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	return app.store.Status(ctx)
}
