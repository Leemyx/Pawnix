package pubapi

import (
	"context"
	"encoding/json"
	"fmt"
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

func TestImportHistoryBackfillsAcrossRecentWindow(t *testing.T) {
	var base string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		prefix := base + "test/games/"
		if r.URL.Path == "/player/test/games/archives" {
			json.NewEncoder(w).Encode(map[string][]string{"archives": {prefix + "2025/12", prefix + "2026/02", prefix + "2026/01", prefix + "2026/03", prefix + "2026/03"}})
			return
		}
		const pgn = `[White "test"]
[Black "other"]
[Site "Chess.com"]
[Result "0-1"]

1. f3 {[%clk 0:02:59]} e5 2. g4 Qh4# 0-1`
		id := r.URL.Path
		json.NewEncoder(w).Encode(map[string][]map[string]any{"games": {{"uuid": id, "url": fmt.Sprintf("https://example.test%s", id), "pgn": pgn, "rules": "chess", "end_time": 123}, {"rules": "chess960"}}})
	}))
	defer server.Close()
	base = server.URL + "/player/"
	c := New()
	c.base = base
	store, err := storage.Open(t.Context(), filepath.Join(t.TempDir(), "full.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	added, known, skipped := 0, 0, 0
	emit := func(g storage.ExternalChessGame) error {
		ok, err := store.SaveExternalChessGame(t.Context(), "chesscom", g)
		if ok {
			added++
		} else {
			known++
		}
		return err
	}
	if _, err = c.SyncArchives(t.Context(), "test", "", emit); err != nil || added != 3 {
		t.Fatalf("initial %d: %v", added, err)
	}
	for i := 0; i < 2; i++ {
		added, known, skipped = 0, 0, 0
		err = c.ImportHistory(t.Context(), "test", "", emit, func() { skipped++ })
		if err != nil || added != 1-i || known != 3+i || skipped != 4 {
			t.Fatalf("pass %d: %d/%d/%d %v", i, added, known, skipped, err)
		}
	}
}
