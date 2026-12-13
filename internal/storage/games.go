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
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const MaxPGNBytes = 4 * 1024 * 1024
const gamePageSize = 40

// Both PGN import and backup recovery use the same ID allocation after deletions.
const insertGame = `INSERT INTO games (id, fingerprint, pgn, white, black, event, played_on, search_text, result, plies, time_class)
 VALUES (MAX(COALESCE((SELECT MAX(id) FROM games), 0),
             COALESCE((SELECT CAST(value AS INTEGER) FROM settings WHERE key = 'deleted_game_id_floor'), 0)) + 1,
         ?, ?, ?, ?, ?, ?, ?, ?, ?, ?) ON CONFLICT(fingerprint) DO NOTHING`

var uciMove = regexp.MustCompile(`^[a-h][1-8][a-h][1-8][qrbn]?$`)

type GameInput struct {
	TimeClass  string   `json:"timeClass,omitempty"`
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
	Platform      string `json:"platform"`
	ID            int64  `json:"id"`
	White         string `json:"white"`
	Black         string `json:"black"`
	Event         string `json:"event"`
	PlayedOn      string `json:"playedOn"`
	Result        string `json:"result"`
	Plies         int    `json:"plies"`
	AnalysisState string `json:"analysisState"`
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
		err := tx.QueryRowContext(ctx, insertGame+" RETURNING id",
			keys[i], game.PGN, game.White, game.Black, game.Event, game.PlayedOn, searchText, game.Result, len(game.Moves), game.TimeClass).Scan(&id)
		switch {
		case errors.Is(err, sql.ErrNoRows):
			if err := tx.QueryRowContext(ctx, "SELECT id FROM games WHERE fingerprint = ?", keys[i]).Scan(&id); err != nil {
				return ImportResult{}, err
			}
			if game.TimeClass != "" {
				if _, err := tx.ExecContext(ctx, "UPDATE games SET time_class = ? WHERE id = ? AND length(time_class) = 0", game.TimeClass, id); err != nil {
					return ImportResult{}, err
				}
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

type GameFilters struct {
	Platform      string `json:"platform"`
	Player        string `json:"player"`
	Side          string `json:"side"`
	DateFrom      string `json:"dateFrom"`
	DateTo        string `json:"dateTo"`
	MinRating     int    `json:"minRating"`
	MaxRating     int    `json:"maxRating"`
	TimeClass     string `json:"timeClass"`
	AnalysisState string `json:"analysisState"`
}

func (s *Store) ListGames(ctx context.Context, search, result string, offset int) (GamePage, error) {
	return s.FilterGames(ctx, search, result, offset, GameFilters{})
}

func (s *Store) FilterGames(ctx context.Context, search, result string, offset int, filters GameFilters) (GamePage, error) {
	if len(search) > 1024 || offset < 0 || (result != "" && result != "completed" && !validResult(result)) {
		return GamePage{}, errors.New("invalid game filter")
	}
	// Older manual imports have PGN headers but no external game row.
	query := `SELECT id, white, black, event, played_on, result, plies,
 COALESCE((SELECT platform FROM external_chess_games WHERE game_id=games.id ORDER BY platform LIMIT 1),
 CASE
 WHEN substr(pgn,1,4096) LIKE '%[Site "Chess.com"]%' OR substr(pgn,1,4096) LIKE '%[Link "https://www.chess.com/game/%' OR substr(pgn,1,4096) LIKE '%[Site "https://www.chess.com/%' THEN 'chesscom'
 WHEN substr(pgn,1,4096) LIKE '%[Site "https://lichess.org/%' OR substr(pgn,1,4096) LIKE '%[Site "Lichess.org"]%' THEN 'lichess'
 ELSE 'local' END) AS game_platform, CASE
 WHEN result = '*' THEN ''
 WHEN EXISTS(SELECT 1 FROM game_reviews r WHERE r.game_id = games.id) THEN 'saved'
 WHEN EXISTS(SELECT 1 FROM review_checkpoints c WHERE c.game_id = games.id) THEN 'started'
 WHEN EXISTS(SELECT 1 FROM review_metrics m WHERE m.game_id = games.id) THEN 'metrics'
 ELSE 'pending' END AS analysis_state FROM games WHERE 1=1`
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
	if !slices.Contains([]string{"", "white", "black"}, filters.Side) || len(filters.Player) > 100 ||
		filters.MinRating < 0 || filters.MaxRating < 0 || filters.MaxRating > 5000 || filters.MinRating > 5000 ||
		(filters.MaxRating > 0 && filters.MinRating > filters.MaxRating) ||
		!slices.Contains([]string{"", "bullet", "blitz", "rapid", "daily"}, filters.TimeClass) ||
		!slices.Contains([]string{"", "pending", "started", "metrics", "saved"}, filters.AnalysisState) {
		return GamePage{}, errors.New("invalid game filters")
	}
	if filters.Side != "" && strings.TrimSpace(filters.Player) == "" {
		return GamePage{}, errors.New("enter a player to filter by color")
	}
	if filters.TimeClass != "" {
		query += " AND time_class = ?"
		args = append(args, filters.TimeClass)
	}
	for _, date := range []struct{ value, operator string }{{filters.DateFrom, ">="}, {filters.DateTo, "<="}} {
		if date.value != "" {
			parsed, err := time.Parse("2006-01-02", date.value)
			if err != nil {
				return GamePage{}, errors.New("invalid game date")
			}
			query += " AND played_on NOT LIKE '%?%' AND played_on " + date.operator + " ?"
			args = append(args, parsed.Format("2006.01.02"))
		}
	}
	if player := strings.TrimSpace(filters.Player); player != "" || filters.MinRating > 0 || filters.MaxRating > 0 {
		sides := []string{"white", "black"}
		if filters.Side != "" {
			sides = []string{filters.Side}
		}
		var conditions []string
		for _, side := range sides {
			condition := "1=1"
			if player != "" {
				condition += " AND " + side + " = ? COLLATE NOCASE"
				args = append(args, player)
			}
			if filters.MinRating > 0 || filters.MaxRating > 0 {
				tag := map[string]string{"white": "WhiteElo", "black": "BlackElo"}[side]
				prefix := "[" + tag + " \""
				tail := "substr(pgn, instr(pgn, '" + prefix + "') + " + fmt.Sprint(len(prefix)) + ")"
				rating := "substr(" + tail + ", 1, instr(" + tail + ", char(34)) - 1)"
				condition += " AND instr(pgn, '" + prefix + "') > 0 AND " + rating + " <> '' AND " + rating +
					" NOT GLOB '*[^0-9]*' AND CAST(" + rating + " AS INTEGER) BETWEEN ? AND ?"
				upper := filters.MaxRating
				if upper == 0 {
					upper = 5000
				}
				args = append(args, max(1, filters.MinRating), upper)
			}
			conditions = append(conditions, "("+condition+")")
		}
		query += " AND (" + strings.Join(conditions, " OR ") + ")"
	}
	if filters.AnalysisState != "" {
		query = "SELECT * FROM (" + query + ") WHERE analysis_state = ?"
		args = append(args, filters.AnalysisState)
	}
	if filters.Platform != "" {
		if !slices.Contains([]string{"chesscom", "lichess", "local"}, filters.Platform) {
			return GamePage{}, errors.New("invalid platform")
		}
		query = "SELECT * FROM (" + query + ") WHERE game_platform = ?"
		args = append(args, filters.Platform)
		if filters.Platform != "local" {
			query += " ORDER BY played_on DESC, COALESCE((SELECT MAX(played_at) FROM external_chess_games WHERE game_id=id),0) DESC, id DESC"
		} else {
			query += " ORDER BY id DESC"
		}
	} else {
		query += " ORDER BY id DESC"
	}
	query += " LIMIT ? OFFSET ?"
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
		if err := rows.Scan(&game.ID, &game.White, &game.Black, &game.Event, &game.PlayedOn, &game.Result, &game.Plies, &game.Platform, &game.AnalysisState); err != nil {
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
