package storage

import (
	"context"
	"database/sql"
	_ "embed"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed migrations/001_settings.sql
var settingsMigration string

//go:embed migrations/002_games.sql
var gamesMigration string

//go:embed migrations/003_training.sql
var trainingMigration string

//go:embed migrations/004_game_import.sql
var gameImportMigration string

//go:embed migrations/005_training_schedule.sql
var trainingScheduleMigration string

//go:embed migrations/006_review_metrics.sql
var reviewMetricsMigration string

//go:embed migrations/007_training_outcomes.sql
var trainingOutcomesMigration string

//go:embed migrations/008_game_reviews.sql
var gameReviewsMigration string

//go:embed migrations/009_review_checkpoints.sql
var reviewCheckpointsMigration string

//go:embed migrations/010_move_classifications.sql
var moveClassificationsMigration string

//go:embed migrations/011_chess_sync.sql
var chessSyncMigration string

// The index of each migration is its previous schema version.
var migrations = []string{settingsMigration, gamesMigration, trainingMigration, gameImportMigration, trainingScheduleMigration, reviewMetricsMigration, trainingOutcomesMigration, gameReviewsMigration, reviewCheckpointsMigration, moveClassificationsMigration, chessSyncMigration}

type Store struct {
	db   *sql.DB
	path string
}

type Status struct {
	Path                string `json:"path"`
	SchemaVersion       int    `json:"schemaVersion"`
	RestoreSafetyBackup string `json:"restoreSafetyBackup,omitempty"`
	RestoreError        string `json:"restoreError,omitempty"`
}

func OpenDefault(ctx context.Context) (*Store, error) {
	dir, err := dataDirectory()
	if err != nil {
		return nil, fmt.Errorf("find application data directory: %w", err)
	}
	return Open(ctx, filepath.Join(dir, "ChessNexus", "chess-nexus.db"))
}

func dataDirectory() (string, error) {
	if runtime.GOOS == "windows" {
		if local := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(local) {
			return local, nil
		}
	}
	return os.UserConfigDir()
}

func Open(ctx context.Context, path string) (*Store, error) {
	path, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolve database path: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}

	uri := databaseURI(path)
	uri.RawQuery = url.Values{
		"_pragma": {"busy_timeout(5000)", "foreign_keys(1)"},
		"_txlock": {"immediate"},
	}.Encode()
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return nil, fmt.Errorf("open SQLite database: %w", err)
	}
	db.SetMaxOpenConns(1)
	if err := migrate(ctx, db); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize SQLite database: %w", err)
	}
	return &Store{db: db, path: path}, nil
}

func databaseURI(path string) url.URL {
	uriPath := filepath.ToSlash(path)
	if !strings.HasPrefix(uriPath, "/") {
		uriPath = "/" + uriPath
	}
	return url.URL{Scheme: "file", Path: uriPath}
}

func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var version int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version < 0 || version > len(migrations) {
		return fmt.Errorf("unsupported schema version %d (current version %d)", version, len(migrations))
	}
	for i, migration := range migrations[version:] {
		if _, err := tx.ExecContext(ctx, migration); err != nil {
			return fmt.Errorf("apply migration %d: %w", version+i+1, err)
		}
	}
	if version < len(migrations) {
		if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", len(migrations))); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (s *Store) Status(ctx context.Context) (Status, error) {
	status := Status{Path: s.path}
	if err := s.db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&status.SchemaVersion); err != nil {
		return Status{}, fmt.Errorf("read SQLite schema version: %w", err)
	}
	return status, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}
