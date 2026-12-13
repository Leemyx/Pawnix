package main

import (
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"strings"

	"chessnexus/internal/integrations"
	"chessnexus/internal/storage"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

func (app *App) LinkedChessAccounts() ([]storage.LinkedChessAccount, error) {
	if app.storageErr != nil {
		return nil, app.storageErr
	}
	return app.gameSync.Accounts(app.ctx)
}

func (app *App) LinkChessAccount(platform, username string) (integrations.SyncResult, error) {
	if app.storageErr != nil {
		return integrations.SyncResult{}, app.storageErr
	}
	return app.gameSync.Link(app.ctx, platform, username)
}

func (app *App) UnlinkChessAccount(platform string) error {
	if app.storageErr != nil {
		return app.storageErr
	}
	return app.gameSync.Unlink(app.ctx, platform)
}

func (app *App) SyncChessAccounts() ([]integrations.SyncResult, error) {
	if app.storageErr != nil {
		return nil, app.storageErr
	}
	return app.gameSync.SyncAll(app.ctx, integrations.ManualCooldown)
}

func (app *App) integrationMiddleware(next http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/integrations", func(w http.ResponseWriter, r *http.Request) {
		accounts, err := app.gameSync.Accounts(r.Context())
		writeIntegrationResult(w, accounts, err)
	})
	mux.HandleFunc("POST /api/integrations/link", func(w http.ResponseWriter, r *http.Request) {
		var input struct{ Platform, Username string }
		media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if media != "application/json" {
			http.Error(w, "Expected application/json", http.StatusUnsupportedMediaType)
			return
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&input); err != nil {
			writeIntegrationResult(w, nil, integrations.ErrInvalidAccount)
			return
		}
		result, err := app.gameSync.Link(r.Context(), input.Platform, input.Username)
		writeIntegrationResult(w, result, err)
	})
	mux.HandleFunc("DELETE /api/integrations/{platform}", func(w http.ResponseWriter, r *http.Request) {
		writeIntegrationResult(w, nil, app.gameSync.Unlink(r.Context(), r.PathValue("platform")))
	})
	mux.HandleFunc("POST /api/integrations/sync", func(w http.ResponseWriter, r *http.Request) {
		result, err := app.gameSync.SyncAll(r.Context(), integrations.ManualCooldown)
		writeIntegrationResult(w, result, err)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/integrations" && !strings.HasPrefix(r.URL.Path, "/api/integrations/") {
			next.ServeHTTP(w, r)
			return
		}
		if site := r.Header.Get("Sec-Fetch-Site"); site == "cross-site" || site == "same-site" {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		if app.gameSync == nil {
			http.Error(w, "Local storage unavailable", http.StatusServiceUnavailable)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

func writeIntegrationResult(w http.ResponseWriter, result any, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err != nil {
		status := http.StatusBadGateway
		switch {
		case errors.Is(err, integrations.ErrNotFound):
			status = http.StatusNotFound
		case errors.Is(err, integrations.ErrInvalidAccount):
			status = http.StatusBadRequest
		case errors.Is(err, integrations.ErrBusy):
			status = http.StatusConflict
		}
		w.WriteHeader(status)
		result = map[string]string{"error": err.Error()}
	}
	_ = json.NewEncoder(w).Encode(result)
}

func (app *App) ImportGameHistory(platform, username, contact string) (integrations.HistoryResult, error) {
	if app.storageErr != nil {
		return integrations.HistoryResult{}, app.storageErr
	}
	return app.gameSync.ImportHistory(app.ctx, platform, username, contact, func(result integrations.HistoryResult) {
		runtime.EventsEmit(app.ctx, "chess:history-progress", result)
	})
}

func (app *App) CancelGameHistory() {
	if app.gameSync != nil {
		app.gameSync.CancelHistory()
	}
}
