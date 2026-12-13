package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
)

type LinkedChessAccount struct {
	Platform         string `json:"platform"`
	Username         string `json:"username"`
	LastSyncedAt     int64  `json:"lastSyncedAt"`
	SinceMS          int64  `json:"-"`
	LastArchiveMonth string `json:"-"`
	Status           string `json:"status"`
	LastError        string `json:"lastError,omitempty"`
}

type ExternalChessGame struct {
	GameInput
	ID, URL                  string
	WhiteRating, BlackRating int
	PlayedAt                 int64
}

func (s *Store) LinkedChessAccounts(ctx context.Context) ([]LinkedChessAccount, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT platform, username, last_synced_at, since_ms,
   last_archive_month, sync_status, COALESCE(last_error, '') FROM linked_chess_accounts WHERE user_id=1 ORDER BY platform`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	accounts := []LinkedChessAccount{}
	for rows.Next() {
		var a LinkedChessAccount
		if err := rows.Scan(&a.Platform, &a.Username, &a.LastSyncedAt, &a.SinceMS, &a.LastArchiveMonth, &a.Status, &a.LastError); err != nil {
			return nil, err
		}
		accounts = append(accounts, a)
	}
	return accounts, rows.Err()
}

func (s *Store) LinkChessAccount(ctx context.Context, platform, username string) error {
	_, err := s.db.ExecContext(ctx, `INSERT INTO linked_chess_accounts(platform,username) VALUES(?,?)
  ON CONFLICT(user_id,platform) DO UPDATE SET username=excluded.username,last_synced_at=0,since_ms=0,
  last_archive_month='',sync_status='idle',last_error=NULL WHERE username<>excluded.username`, platform, username)
	return err
}

func (s *Store) UnlinkChessAccount(ctx context.Context, platform string) error {
	_, err := s.db.ExecContext(ctx, "DELETE FROM linked_chess_accounts WHERE user_id=1 AND platform=?", platform)
	return err
}

func (s *Store) ResetChessSyncStatus(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, "UPDATE linked_chess_accounts SET sync_status='idle' WHERE sync_status='syncing'")
	return err
}

func (s *Store) SaveChessSyncStatus(ctx context.Context, a LinkedChessAccount) error {
	_, err := s.db.ExecContext(ctx, `UPDATE linked_chess_accounts SET last_synced_at=?,since_ms=?,last_archive_month=?,sync_status=?,last_error=NULLIF(?, '')
  WHERE user_id=1 AND platform=? AND username=?`, a.LastSyncedAt, a.SinceMS, a.LastArchiveMonth, a.Status, a.LastError, a.Platform, a.Username)
	return err
}

// SaveExternalChessGame records the service ID and library row in one transaction.
func (s *Store) SaveExternalChessGame(ctx context.Context, platform string, game ExternalChessGame) (bool, error) {
	if game.ID == "" || len(game.PGN) > MaxPGNBytes {
		return false, errors.New("invalid external game")
	}
	key, err := game.fingerprint()
	if err != nil {
		return false, err
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	var exists int
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM external_chess_games
   WHERE user_id=1 AND platform=? AND external_game_id=?)`, platform, game.ID).Scan(&exists); err != nil || exists != 0 {
		return false, err
	}
	// A repeated opening, players, result and date can still be distinct games.
	// Keep matching older manual imports by their original fingerprint first.
	var other int
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM games g JOIN external_chess_games e ON e.game_id=g.id
 WHERE g.fingerprint=? AND (e.platform<>? OR (?='' OR e.external_url<>?)))`, key, platform, game.URL, game.URL).Scan(&other); err != nil {
		return false, err
	}
	if other != 0 {
		digest := sha256.Sum256([]byte(key + "\x00" + platform + "\x00" + game.ID))
		key = hex.EncodeToString(digest[:])
	}
	var id int64
	searchText := strings.ToLower(strings.Join([]string{game.White, game.Black, game.Event, game.PlayedOn}, " "))
	err = tx.QueryRowContext(ctx, insertGame+" RETURNING id", key, game.PGN, game.White, game.Black, game.Event, game.PlayedOn, searchText, game.Result, len(game.Moves), game.TimeClass).Scan(&id)
	added := err == nil
	if errors.Is(err, sql.ErrNoRows) {
		err = tx.QueryRowContext(ctx, "SELECT id FROM games WHERE fingerprint=?", key).Scan(&id)
		if err == nil && game.TimeClass != "" {
			_, err = tx.ExecContext(ctx, "UPDATE games SET time_class=? WHERE id=? AND time_class=''", game.TimeClass, id)
		}
	}
	if err != nil {
		return false, err
	}
	_, err = tx.ExecContext(ctx, `INSERT INTO external_chess_games
  (platform,external_game_id,game_id,white_username,black_username,white_rating,black_rating,played_at,external_url)
  VALUES(?,?,?,?,?,?,?,?,?) ON CONFLICT(user_id,platform,external_game_id) DO NOTHING`,
		platform, game.ID, id, game.White, game.Black, game.WhiteRating, game.BlackRating, game.PlayedAt, game.URL)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(); err != nil {
		return false, err
	}
	return added, nil
}
