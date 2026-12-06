package integrations

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"chessnexus/internal/pubapi"
	"chessnexus/internal/storage"
)

const syncPGN = "[White \"test\"]\n[Black \"opponent\"]\n[Result \"0-1\"]\n\n1. f3 e5 2. g4 Qh4# 0-1"

func lichessLine(id, variant, status string, finish int64, pgn string) string {
	raw, _ := json.Marshal(map[string]any{"id": id, "variant": variant, "speed": "blitz", "status": status, "pgn": pgn, "createdAt": 100, "lastMoveAt": finish})
	return string(raw) + "\n"
}

func TestLichessStreamingAndCursor(t *testing.T) {
	content := "\n" + lichessLine("standard", "standard", "mate", 200, syncPGN) +
		lichessLine("unfinished", "standard", "started", 950, syncPGN) +
		lichessLine("variant", "atomic", "mate", 300, syncPGN) +
		lichessLine("long", "standard", "mate", 400, syncPGN+strings.Repeat(" ", 70*1024))
	var ids []string
	emit := func(game storage.ExternalChessGame) error { ids = append(ids, game.ID); return nil }
	cursor, err := readLichessGames(strings.NewReader(content), emit)
	if err != nil || cursor != 401 || strings.Join(ids, ",") != "standard,long" {
		t.Fatalf("cursor %d, games %v, error %v", cursor, ids, err)
	}
	cursor, err = readLichessGames(strings.NewReader("\n"), emit)
	if err != nil || cursor != 0 || len(ids) != 2 {
		t.Fatalf("empty stream: cursor %d, games %v, error %v", cursor, ids, err)
	}
	if _, err := readLichessGames(strings.NewReader("invalid\n"), emit); err == nil {
		t.Fatal("invalid NDJSON was accepted")
	}
}

func TestPublicAccountsRateLimitAndRetry(t *testing.T) {
	var calls atomic.Int32
	var fail atomic.Bool
	fail.Store(true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/user/missing":
			http.NotFound(w, r)
		case "/api/user/test":
			fmt.Fprint(w, `{"username":"test"}`)
		case "/api/games/user/test":
			calls.Add(1)
			if r.Header.Get("Accept") != "application/x-ndjson" || r.URL.Query().Get("pgnInJson") != "true" {
				t.Errorf("wrong NDJSON request: %s", r.URL)
			}
			if fail.Load() {
				w.Header().Set("Retry-After", "120")
				w.WriteHeader(http.StatusTooManyRequests)
				return
			}
			fmt.Fprint(w, lichessLine("standard", "standard", "mate", 200, syncPGN))
		default:
			t.Errorf("unexpected path %s", r.URL.Path)
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	sync := New(store, pubapi.New(), nil)
	sync.lichess.base = server.URL
	if _, err := sync.Link(t.Context(), "lichess", "missing"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("404 = %v", err)
	}
	if accounts, _ := sync.Accounts(t.Context()); len(accounts) != 0 {
		t.Fatal("invalid account was linked")
	}
	result, err := sync.Link(t.Context(), "lichess", " Test ")
	if err != nil || !strings.Contains(result.Error, "rate limited") {
		t.Fatalf("429 = %+v, %v", result, err)
	}
	if _, err := sync.SyncAll(t.Context(), 0); err != nil || calls.Load() != 1 {
		t.Fatalf("backoff = %d requests, %v", calls.Load(), err)
	}
	accounts, err := sync.Accounts(t.Context())
	if err != nil || len(accounts) != 1 || accounts[0].Username != "test" || accounts[0].Status != "error" || accounts[0].SinceMS != 0 {
		t.Fatalf("failed state: %+v, %v", accounts, err)
	}
	fail.Store(false)
	sync.lichess.retryAfter = time.Now().Add(-time.Second)
	results, err := sync.SyncAll(t.Context(), 0)
	if err != nil || len(results) != 1 || results[0].ImportedCount != 1 || results[0].Error != "" {
		t.Fatalf("retry: %+v, %v", results, err)
	}
	accounts, err = sync.Accounts(t.Context())
	if err != nil || accounts[0].Status != "idle" || accounts[0].SinceMS != 201 || accounts[0].LastSyncedAt <= 0 {
		t.Fatalf("saved state: %+v, %v", accounts, err)
	}
	if _, err := sync.SyncAll(t.Context(), ManualCooldown); err != nil || calls.Load() != 2 {
		t.Fatalf("cooldown = %d requests, %v", calls.Load(), err)
	}
	if err := sync.Unlink(t.Context(), "lichess"); err != nil {
		t.Fatal(err)
	}
	games, err := store.ListGames(t.Context(), "", "completed", 0)
	if err != nil || len(games.Games) != 1 || games.Games[0].AnalysisState != "pending" {
		t.Fatalf("unlinked library: %+v, %v", games, err)
	}
}
