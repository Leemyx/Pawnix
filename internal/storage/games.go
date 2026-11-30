package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

const MaxPGNBytes = 4 * 1024 * 1024
const gamePageSize = 40

var uciMove = regexp.MustCompile(`^[a-h][1-8][a-h][1-8][qrbn]?$`)

type GameInput struct {
	PGN        string   `json:"pgn"`
	InitialFEN string   `json:"initialFen"`
	Moves      []string `json:"moves"`
	White      string   `json:"white"`
	Black      string   `json:"black"`
	Event      string   `json:"event"`
	Site       string   `json:"site"`
	Round      string   `json:"round"`
	PlayedOn   string   `json:"playedOn"`
	Result     string   `json:"result"`
}

type GameSummary struct {
	ID       int64  `json:"id"`
	White    string `json:"white"`
	Black    string `json:"black"`
	Event    string `json:"event"`
	PlayedOn string `json:"playedOn"`
	Result   string `json:"result"`
	Plies    int    `json:"plies"`
}

type GamePage struct {
	Games   []GameSummary `json:"games"`
	HasMore bool          `json:"hasMore"`
}

type ImportResult struct {
	FirstID    int64 `json:"firstId"`
	Added      int   `json:"added"`
	Duplicates int   `json:"duplicates"`
}

func validResult(result string) bool {
	switch result {
	case "*", "1-0", "0-1", "1/2-1/2":
		return true
	}
	return false
}

func (game GameInput) fingerprint() (string, error) {
	if strings.TrimSpace(game.PGN) == "" || !utf8.ValidString(game.PGN) || !validResult(game.Result) {
		return "", errors.New("invalid PGN or result")
	}
	fen := strings.Fields(game.InitialFEN)
	if len(fen) != 6 || len(game.InitialFEN) > 128 || len(game.Moves) > 2048 {
		return "", errors.New("invalid initial position or move count")
	}
	for _, move := range game.Moves {
		if !uciMove.MatchString(move) {
			return "", errors.New("invalid move identifier")
		}
	}
	identity := []string{strings.Join(fen, " "), strings.Join(game.Moves, " "), game.Result}
	for _, tag := range []string{game.White, game.Black, game.Event, game.Site, game.Round, game.PlayedOn} {
		if len(tag) > 1024 || strings.ContainsRune(tag, 0) {
			return "", errors.New("invalid or oversized PGN tag")
		}
		identity = append(identity, strings.ToLower(strings.Join(strings.Fields(tag), " ")))
	}
	encoded, err := json.Marshal(identity)
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(encoded)
	return hex.EncodeToString(digest[:]), nil
}

func (s *Store) SaveGames(ctx context.Context, games []GameInput) (ImportResult, error) {
	if len(games) == 0 || len(games) > 500 {
		return ImportResult{}, errors.New("provide between 1 and 500 games")
	}
	keys := make([]string, len(games))
	var size int
	for i, game := range games {
		size += len(game.PGN)
		if size > MaxPGNBytes {
			return ImportResult{}, errors.New("PGN import exceeds 4 MiB")
		}
		key, err := game.fingerprint()
		if err != nil {
			return ImportResult{}, fmt.Errorf("game %d: %w", i+1, err)
		}
		keys[i] = key
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return ImportResult{}, err
	}
	defer tx.Rollback()

	var result ImportResult
	for i, game := range games {
		var id int64
		searchText := strings.ToLower(strings.Join([]string{game.White, game.Black, game.Event, game.PlayedOn}, " "))
		err := tx.QueryRowContext(ctx, `INSERT INTO games (fingerprint, pgn, white, black, event, played_on, search_text, result, plies)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(fingerprint) DO NOTHING RETURNING id`,
			keys[i], game.PGN, game.White, game.Black, game.Event, game.PlayedOn, searchText, game.Result, len(game.Moves)).Scan(&id)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			if err := tx.QueryRowContext(ctx, "SELECT id FROM games WHERE fingerprint = ?", keys[i]).Scan(&id); err != nil {
				return ImportResult{}, err
			}
			result.Duplicates++
		case err != nil:
			return ImportResult{}, err
		default:
			result.Added++
		}
		if i == 0 {
			result.FirstID = id
		}
	}
	if err := tx.Commit(); err != nil {
		return ImportResult{}, err
	}
	return result, nil
}

func (s *Store) ListGames(ctx context.Context, search, result string, offset int) (GamePage, error) {
	if len(search) > 1024 || offset < 0 || (result != "" && result != "completed" && !validResult(result)) {
		return GamePage{}, errors.New("invalid game filter")
	}
	query := `SELECT id, white, black, event, played_on, result, plies FROM games WHERE 1=1`
	args := []any{}
	if result == "completed" {
		query += " AND result <> '*'"
	} else if result != "" {
		query += " AND result = ?"
		args = append(args, result)
	}
	// Escape wildcard characters so player and event searches match literal text.
	if search = strings.ToLower(strings.TrimSpace(search)); search != "" {
		query += ` AND search_text LIKE ? ESCAPE '\'`
		escaped := strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(search)
		args = append(args, "%"+escaped+"%")
	}
	query += " ORDER BY id DESC LIMIT ? OFFSET ?"
	args = append(args, gamePageSize+1, offset)
	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return GamePage{}, err
	}
	defer rows.Close()
	page := GamePage{Games: make([]GameSummary, 0, gamePageSize)}
	for rows.Next() {
		if len(page.Games) == gamePageSize {
			page.HasMore = true
			break
		}
		var game GameSummary
		if err := rows.Scan(&game.ID, &game.White, &game.Black, &game.Event, &game.PlayedOn, &game.Result, &game.Plies); err != nil {
			return GamePage{}, err
		}
		page.Games = append(page.Games, game)
	}
	return page, rows.Err()
}

func (s *Store) GamePGN(ctx context.Context, id int64) (string, error) {
	var pgn string
	err := s.db.QueryRowContext(ctx, "SELECT pgn FROM games WHERE id = ?", id).Scan(&pgn)
	if errors.Is(err, sql.ErrNoRows) {
		return "", errors.New("this game could not be found in the library")
	}
	return pgn, err
}
