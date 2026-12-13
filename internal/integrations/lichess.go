package integrations

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"chessnexus/internal/pubapi"
	"chessnexus/internal/storage"
)

const lichessOrigin = "https://lichess.org"

var ErrNotFound = errors.New("public chess account not found")

type lichessClient struct {
	base       string
	http       *http.Client
	retryAfter time.Time
}

func newLichessClient() *lichessClient {
	return &lichessClient{base: lichessOrigin, http: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (c *lichessClient) get(ctx context.Context, path, accept string) (*http.Response, error) {
	if time.Now().Before(c.retryAfter) {
		return nil, fmt.Errorf("Lichess rate limited requests. Try again in %s", time.Until(c.retryAfter).Round(time.Second))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "Pawnix/1.0 (desktop public game sync)")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Lichess request failed: %w", err)
	}
	if resp.StatusCode == http.StatusOK {
		return resp, nil
	}
	resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNotFound:
		return nil, fmt.Errorf("Lichess username was not found: %w", ErrNotFound)
	case http.StatusTooManyRequests:
		wait := time.Minute
		retry := resp.Header.Get("Retry-After")
		if date, err := http.ParseTime(retry); err == nil {
			wait = max(wait, time.Until(date))
		} else if delay, err := time.ParseDuration(retry + "s"); err == nil {
			wait = max(wait, delay)
		}
		c.retryAfter = time.Now().Add(wait)
		return nil, fmt.Errorf("Lichess rate limited requests. Try again in %s", wait.Round(time.Second))
	default:
		return nil, fmt.Errorf("Lichess returned HTTP %d", resp.StatusCode)
	}
}

func (c *lichessClient) validate(ctx context.Context, username string) error {
	response, err := c.get(ctx, "/api/user/"+url.PathEscape(username), "application/json")
	if err != nil {
		return err
	}
	return response.Body.Close()
}

func (c *lichessClient) sync(ctx context.Context, username string, cursor int64, now time.Time, emit func(storage.ExternalChessGame) error) (int64, error) {
	since := cursor
	query := url.Values{"pgnInJson": {"true"}, "clocks": {"true"}, "moves": {"true"}, "opening": {"false"}, "ongoing": {"false"}, "finished": {"true"}}
	if cursor == 0 {
		since = now.AddDate(0, -3, 0).UnixMilli()
		query.Set("max", "500")
	} else {
		// Export windows filter on game creation. Overlap covers games that
		// started before the last completion cursor and finished after it.
		since = max(0, cursor-(24*time.Hour).Milliseconds())
	}
	query.Set("since", strconv.FormatInt(since, 10))
	response, err := c.get(ctx, "/api/games/user/"+url.PathEscape(username)+"?"+query.Encode(), "application/x-ndjson")
	if err != nil {
		return cursor, err
	}
	defer response.Body.Close()
	latest, err := readLichessGames(response.Body, emit)
	if err != nil {
		return cursor, err
	}
	return max(cursor, latest), nil
}

type lichessPlayer struct {
	Rating int
	User   struct{ Name string }
}

func readLichessGames(reader io.Reader, emit func(storage.ExternalChessGame) error) (int64, error) {
	return scanGames(reader, emit, nil)
}

func (c *lichessClient) history(ctx context.Context, username string, emit func(storage.ExternalChessGame) error, skip func()) error {
	query := url.Values{"pgnInJson": {"true"}, "clocks": {"true"}, "moves": {"true"}, "opening": {"false"}, "ongoing": {"false"}, "finished": {"true"}}
	response, err := c.get(ctx, "/api/games/user/"+url.PathEscape(username)+"?"+query.Encode(), "application/x-ndjson")
	if err != nil {
		return err
	}
	defer response.Body.Close()
	_, err = scanGames(response.Body, emit, skip)
	return err
}

func scanGames(reader io.Reader, emit func(storage.ExternalChessGame) error, skip func()) (int64, error) {
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	var latest int64
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var entry struct {
			ID, Variant, Speed, Status, PGN string
			CreatedAt, LastMoveAt           int64
			Players                         struct{ White, Black lichessPlayer }
		}
		if err := json.Unmarshal(line, &entry); err != nil {
			return 0, fmt.Errorf("invalid Lichess game: %w", err)
		}
		switch entry.Status {
		case "mate", "resign", "stalemate", "timeout", "draw", "outoftime", "cheat", "noStart", "variantEnd":
		default:
			if skip != nil {
				skip()
			}
			continue
		}
		accepted := false
		if entry.Variant == "standard" && entry.ID != "" {
			speed := entry.Speed
			if speed == "correspondence" {
				speed = "daily"
			}
			game, ok := pubapi.ParseCompletedPGN(entry.PGN, speed)
			if ok {
				if entry.Players.White.User.Name != "" {
					game.White = entry.Players.White.User.Name
				}
				if entry.Players.Black.User.Name != "" {
					game.Black = entry.Players.Black.User.Name
				}
				event := storage.ExternalChessGame{GameInput: game, ID: entry.ID, URL: lichessOrigin + "/" + url.PathEscape(entry.ID), WhiteRating: entry.Players.White.Rating, BlackRating: entry.Players.Black.Rating, PlayedAt: entry.CreatedAt}
				accepted = true
				if err := emit(event); err != nil {
					return 0, err
				}
			}
		}
		if !accepted && skip != nil {
			skip()
		}
		if timestamp := max(entry.LastMoveAt, entry.CreatedAt); timestamp > 0 && timestamp < 1<<62 {
			latest = max(latest, timestamp+1)
		}
	}
	return latest, scanner.Err()
}
