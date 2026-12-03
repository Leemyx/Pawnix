package storage

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"time"
)

type ReviewMetrics struct {
	Side, Phase             string
	Moves, Blunders, Scored int
	Quality                 float64
}

const insertReviewMetrics = "INSERT INTO review_metrics VALUES (?,?,?,?,?,?,?)"

func (s *Store) SaveReviewMetrics(ctx context.Context, gameID int64, metrics []ReviewMetrics) error {
	return s.saveReview(ctx, gameID, metrics, "")
}

func (s *Store) SaveCompletedGameReview(ctx context.Context, gameID int64, metrics []ReviewMetrics, report string) error {
	if report == "" {
		return errors.New("a completed review requires a report")
	}
	return s.saveReview(ctx, gameID, metrics, report)
}

func (s *Store) CompletedGameReview(ctx context.Context, gameID int64) (string, error) {
	var report string
	err := s.db.QueryRowContext(ctx, "SELECT report FROM game_reviews WHERE game_id = ?", gameID).Scan(&report)
	return report, err
}

func (s *Store) saveReview(ctx context.Context, gameID int64, metrics []ReviewMetrics, report string) error {
	if len(metrics) == 0 {
		return errors.New("a completed review requires move metrics")
	}
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(ctx, "DELETE FROM review_metrics WHERE game_id = ?", gameID); err != nil {
		return err
	}
	for _, row := range metrics {
		if _, err := tx.ExecContext(ctx, insertReviewMetrics, gameID, row.Side, row.Phase, row.Moves, row.Blunders, row.Scored, row.Quality); err != nil {
			return err
		}
	}
	if report != "" {
		if _, err := tx.ExecContext(ctx, `
 INSERT INTO game_reviews(game_id,report) VALUES (?,?)
 ON CONFLICT(game_id) DO UPDATE SET report = excluded.report`, gameID, report); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM review_checkpoints WHERE game_id = ?", gameID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

type StatisticsFilter struct {
	Player    string `json:"player"`
	Side      string `json:"side"`
	Since     string `json:"since"`
	TimeClass string `json:"timeClass"`
}

type SideResults struct {
	Side   string `json:"side"`
	Wins   int    `json:"wins"`
	Draws  int    `json:"draws"`
	Losses int    `json:"losses"`
}

type PhaseResults struct {
	Phase     string   `json:"phase"`
	Games     int      `json:"games"`
	Moves     int      `json:"moves"`
	Blunders  int      `json:"blunders"`
	Scored    int      `json:"scored"`
	Precision *float64 `json:"precision"`
}

type RatingPoint struct {
	GameID    int64  `json:"gameId"`
	Date      string `json:"date"`
	TimeClass string `json:"timeClass"`
	Elo       int    `json:"elo"`
}

type ReviewCoverage struct {
	InProgress int   `json:"inProgress"`
	NextGameID int64 `json:"nextGameId"`
}

type Statistics struct {
	Sides    []SideResults  `json:"sides"`
	Overall  PhaseResults   `json:"overall"`
	Phases   []PhaseResults `json:"phases"`
	Ratings  []RatingPoint  `json:"ratings"`
	Coverage ReviewCoverage `json:"coverage"`
}

func statisticsScope(filter StatisticsFilter) (string, []any, error) {
	player := strings.TrimSpace(filter.Player)
	if player == "" || len(player) > 100 || strings.ContainsAny(player, "\r\n\x00") ||
		!slices.Contains([]string{"", "w", "b"}, filter.Side) ||
		!slices.Contains([]string{"", "bullet", "blitz", "rapid", "daily"}, filter.TimeClass) {
		return "", nil, errors.New("choose a player and valid statistics filters")
	}
	args := []any{player, player}
	scope := `WITH player_games AS (
 SELECT id, result, played_on, time_class, pgn,
 CASE WHEN white = ?1 COLLATE NOCASE THEN 'w' ELSE 'b' END AS side
 FROM games WHERE result <> '*' AND ((white = ?1 COLLATE NOCASE) <> (black = ?2 COLLATE NOCASE))`
	if filter.Side != "" {
		scope += " AND (CASE WHEN white = ?1 COLLATE NOCASE THEN 'w' ELSE 'b' END) = ?"
		args = append(args, filter.Side)
	}
	if filter.TimeClass != "" {
		scope += " AND time_class = ?"
		args = append(args, filter.TimeClass)
	}
	if filter.Since != "" {
		date, err := time.Parse("2006-01-02", filter.Since)
		if err != nil {
			return "", nil, errors.New("enter a valid start date")
		}
		scope += " AND played_on GLOB '[0-9][0-9][0-9][0-9].[0-9][0-9].[0-9][0-9]' AND played_on >= ?"
		args = append(args, date.Format("2006.01.02"))
	}
	return scope + ")", args, nil
}

func (s *Store) PlayerStatistics(ctx context.Context, filter StatisticsFilter) (Statistics, error) {
	scope, args, err := statisticsScope(filter)
	if err != nil {
		return Statistics{}, err
	}
	report := Statistics{Sides: []SideResults{}, Phases: []PhaseResults{}, Ratings: []RatingPoint{}}
	// A read transaction keeps totals and the chart on one snapshot during import or review.
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return Statistics{}, err
	}
	defer tx.Rollback()
	query := func(statement string, each func(*sql.Rows) error) error {
		rows, err := tx.QueryContext(ctx, scope+statement, args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			if err := each(rows); err != nil {
				return err
			}
		}
		return rows.Err()
	}
	if err := query(`
 SELECT side, sum(result = CASE side WHEN 'w' THEN '1-0' ELSE '0-1' END),
 sum(result = '1/2-1/2'), sum(result = CASE side WHEN 'w' THEN '0-1' ELSE '1-0' END)
 FROM player_games GROUP BY side ORDER BY side DESC`, func(rows *sql.Rows) error {
		var row SideResults
		if err := rows.Scan(&row.Side, &row.Wins, &row.Draws, &row.Losses); err != nil {
			return err
		}
		report.Sides = append(report.Sides, row)
		return nil
	}); err != nil {
		return Statistics{}, err
	}
	if err := query(`
 , matched AS (SELECT r.* FROM player_games p JOIN review_metrics r ON r.game_id = p.id AND r.side = p.side)
 SELECT '', count(DISTINCT game_id), coalesce(sum(moves),0), coalesce(sum(blunders),0), coalesce(sum(scored),0),
   sum(quality) / nullif(sum(scored),0) FROM matched
 UNION ALL
 SELECT phase, count(*), sum(moves), sum(blunders), sum(scored), sum(quality) / nullif(sum(scored),0)
 FROM matched GROUP BY phase`, func(rows *sql.Rows) error {
		var row PhaseResults
		if err := rows.Scan(&row.Phase, &row.Games, &row.Moves, &row.Blunders, &row.Scored, &row.Precision); err != nil {
			return err
		}
		if row.Phase == "" {
			report.Overall = row
		} else {
			report.Phases = append(report.Phases, row)
		}
		return nil
	}); err != nil {
		return Statistics{}, err
	}
	if err := query(`
 , pending AS (
   SELECT p.id, p.played_on, EXISTS(SELECT 1 FROM review_checkpoints c WHERE c.game_id = p.id) AS started
   FROM player_games p
   WHERE NOT EXISTS(SELECT 1 FROM review_metrics r WHERE r.game_id = p.id AND r.side = p.side)
 )
 SELECT (SELECT count(*) FROM pending WHERE started),
   coalesce((SELECT id FROM pending ORDER BY started DESC, played_on DESC, id DESC LIMIT 1), 0)`, func(rows *sql.Rows) error {
		return rows.Scan(&report.Coverage.InProgress, &report.Coverage.NextGameID)
	}); err != nil {
		return Statistics{}, err
	}
	if err := query(`
 , headers AS (
   SELECT id, played_on, time_class, substr(pgn,1,4096) AS head,
     CASE side WHEN 'w' THEN '[WhiteElo "' ELSE '[BlackElo "' END AS tag
   FROM player_games WHERE time_class IN ('bullet','blitz','rapid','daily')
    AND played_on GLOB '[0-9][0-9][0-9][0-9].[0-9][0-9].[0-9][0-9]'
 ), tags AS (
   SELECT id, played_on, time_class, substr(head,instr(head,tag)+length(tag)) AS tail
   FROM headers WHERE instr(head,tag)>0
 ), values_only AS (
   SELECT id, played_on, time_class, substr(tail,1,instr(tail,'"')-1) AS value FROM tags
 ), ranked AS (
   SELECT id, played_on, time_class, CAST(value AS INTEGER) AS elo,
   row_number() OVER (PARTITION BY time_class ORDER BY played_on DESC,id DESC) AS place
   FROM values_only WHERE value <> '' AND value NOT GLOB '*[^0-9]*' AND CAST(value AS INTEGER) BETWEEN 1 AND 5000
 )
 SELECT id, played_on, time_class, elo FROM ranked WHERE place <= 60 ORDER BY played_on,id`, func(rows *sql.Rows) error {
		var row RatingPoint
		if err := rows.Scan(&row.GameID, &row.Date, &row.TimeClass, &row.Elo); err != nil {
			return err
		}
		report.Ratings = append(report.Ratings, row)
		return nil
	}); err != nil {
		return Statistics{}, err
	}
	return report, tx.Commit()
}

type LibraryCounts struct {
	Completed int `json:"completed"`
	Reviewed  int `json:"reviewed"`
}

func (s *Store) GameCounts(ctx context.Context) (LibraryCounts, error) {
	var counts LibraryCounts
	err := s.db.QueryRowContext(ctx, `
 SELECT (SELECT count(*) FROM games WHERE result <> '*'),
        (SELECT count(DISTINCT game_id) FROM review_metrics)`).Scan(&counts.Completed, &counts.Reviewed)
	return counts, err
}
