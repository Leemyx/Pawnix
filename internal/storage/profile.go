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
