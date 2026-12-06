package storage

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
)

func TestMoveClassificationCachePersistenceAndKeyIsolation(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "cache.sqlite")
	store, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.SaveMoveClassification(ctx, "history-a|v2", `{"Class":"Best"}`); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	if evidence, err := store.MoveClassification(ctx, "history-a|v2"); err != nil || evidence != `{"Class":"Best"}` {
		t.Fatalf("cached review: %s %v", evidence, err)
	}
	for _, key := range []string{"history-b|v2", "history-a|v3"} {
		if _, err := store.MoveClassification(ctx, key); !errors.Is(err, sql.ErrNoRows) {
			t.Fatalf("cache matched a different key %q: %v", key, err)
		}
	}
}
