package storage

import (
	"context"
	"errors"
	"strings"
)

type ProfileGame struct {
	ID   int64  `json:"id"`
	Side string `json:"side"`
	Date string `json:"date"`
}

const PlayerProfileSetting = "player_profile_v1"

// SavePlayerProfile rejects results if a game was removed during analysis.
func (s *Store) SavePlayerProfile(ctx context.Context, value string) error {
	result, err := s.db.ExecContext(ctx, `INSERT INTO settings (key, value)
		SELECT ?, ? WHERE NOT EXISTS (
			SELECT 1 FROM json_each(?, '$.Games') AS source
			WHERE NOT EXISTS (SELECT 1 FROM games WHERE id = json_extract(source.value, '$.game.id')))
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, PlayerProfileSetting, value, value)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("a game was deleted during profile analysis")
	}
	return nil
}

func (s *Store) ProfileGames(ctx context.Context, player string) ([]ProfileGame, error) {
	player = strings.TrimSpace(player)
	if player == "" || len(player) > 100 || strings.ContainsAny(player, "\r\n\x00") {
		return nil, errors.New("enter a player name from My Games")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id, CASE WHEN white = ? COLLATE NOCASE THEN 'w' ELSE 'b' END, played_on
  FROM games WHERE result <> '*' AND plies > 0
   AND ((white = ? COLLATE NOCASE) <> (black = ? COLLATE NOCASE))
  ORDER BY CASE WHEN played_on GLOB '[0-9][0-9][0-9][0-9].[0-9][0-9].[0-9][0-9]' THEN played_on END DESC, id DESC
  LIMIT 40`, player, player, player)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	games := make([]ProfileGame, 0, 40)
	for rows.Next() {
		var game ProfileGame
		if err := rows.Scan(&game.ID, &game.Side, &game.Date); err != nil {
			return nil, err
		}
		games = append(games, game)
	}
	return games, rows.Err()
}
