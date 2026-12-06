package pubapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"testing"

	"chessnexus/internal/storage"
)

func TestIncrementalArchivesAndUUIDDeduplication(t *testing.T) {
	var base string
	var requests []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != syncAgent {
			t.Errorf("missing descriptive user agent: %s", r.Header.Get("User-Agent"))
		}
		requests = append(requests, r.URL.Path)
		if r.URL.Path == "/player/test/games/archives" {
			_ = json.NewEncoder(w).Encode(map[string][]string{"archives": {base + "test/games/2026/12", base + "test/games/2026/11", base + "test/games/2026/10", base + "test/games/2026/09"}})
			return
		}
		const pgn = "[White \"test\"]\n[Black \"opponent\"]\n[Result \"0-1\"]\n\n1. f3 e5 2. g4 Qh4# 0-1"
		_ = json.NewEncoder(w).Encode(map[string][]map[string]any{"games": {{"uuid": "same-id", "url": "https://www.chess.com/game/live/123", "pgn": pgn, "rules": "chess", "end_time": int64(10000), "time_class": "blitz", "white": map[string]any{"username": "test", "rating": 1200}, "black": map[string]any{"username": "opponent", "rating": 1300}}}})
	}))
	defer server.Close()
	base = server.URL + "/player/"
	client := New()
	client.base = base
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "sync.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	var added int
	emit := func(game storage.ExternalChessGame) error {
		created, err := store.SaveExternalChessGame(t.Context(), "chesscom", game)
		if created {
			added++
		}
		return err
	}
	month, err := client.SyncArchives(t.Context(), "test", "2026-11", emit)
	if err != nil || month != "2026-12" {
		t.Fatalf("checkpoint %q: %v", month, err)
	}
	if _, err := client.SyncArchives(t.Context(), "test", month, emit); err != nil {
		t.Fatal(err)
	}
	expected := []string{"/player/test/games/archives", "/player/test/games/2026/11", "/player/test/games/2026/12", "/player/test/games/archives", "/player/test/games/2026/12"}
	if !reflect.DeepEqual(requests, expected) || added != 1 {
		t.Fatalf("requests %v, imported %d", requests, added)
	}
}

func TestChessComSync404(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	client := New()
	client.base = server.URL + "/"
	if err := client.ValidateAccount(context.Background(), "missing"); err != ErrNotFound {
		t.Fatalf("404 = %v", err)
	}
}
