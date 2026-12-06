package pubapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"chessnexus/internal/storage"
	"github.com/corentings/chess/v2"
)

const endpoint = "https://api.chess.com/pub/player/"
const maxResponse = 16 << 20

var ErrNotFound = errors.New("Chess.com player or archive was not found")

var usernamePattern = regexp.MustCompile("^[a-z0-9_-]{1,50}$")
var monthPattern = regexp.MustCompile("^/[0-9]{4}/(0[1-9]|1[0-2])$")

type Client struct {
	base       string
	http       *http.Client
	gate       chan struct{}
	cache      map[string]cachedResponse
	cacheBytes int
	retryAfter time.Time
}

type cachedResponse struct {
	etag, modified string
	body           []byte
}

func New() *Client {
	return &Client{
		base:  endpoint,
		http:  &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		gate:  make(chan struct{}, 1),
		cache: make(map[string]cachedResponse),
	}
}

type archiveGame struct {
	UUID         string
	URL          string
	White, Black struct {
		Username string
		Rating   int
	}
	PGN       string
	Rules     string
	TimeClass string `json:"time_class"`
	EndTime   int64  `json:"end_time"`
}

type Rating struct {
	Category string `json:"category"`
	Value    int    `json:"value"`
}

type RatingSnapshot struct {
	Username  string   `json:"username"`
	FetchedAt string   `json:"fetchedAt"`
	Ratings   []Rating `json:"ratings"`
}

func (c *Client) Ratings(ctx context.Context, username, contact string) (RatingSnapshot, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if !usernamePattern.MatchString(username) {
		return RatingSnapshot{}, errors.New("enter a valid Chess.com username")
	}
	agent, err := userAgent(contact)
	if err != nil {
		return RatingSnapshot{}, err
	}
	select {
	case <-ctx.Done():
		return RatingSnapshot{}, ctx.Err()
	case c.gate <- struct{}{}:
	}
	defer func() { <-c.gate }()
	type ratingStats struct {
		Last struct{ Rating int }
	}
	var data struct {
		Bullet ratingStats `json:"chess_bullet"`
		Blitz  ratingStats `json:"chess_blitz"`
		Rapid  ratingStats `json:"chess_rapid"`
		Daily  ratingStats `json:"chess_daily"`
	}
	if err := c.get(ctx, c.base+username+"/stats", agent, &data); err != nil {
		return RatingSnapshot{}, err
	}
	result := RatingSnapshot{Username: username, FetchedAt: time.Now().UTC().Format(time.RFC3339), Ratings: []Rating{}}
	for _, entry := range []Rating{{"bullet", data.Bullet.Last.Rating}, {"blitz", data.Blitz.Last.Rating},
		{"rapid", data.Rapid.Last.Rating}, {"daily", data.Daily.Last.Rating}} {
		if entry.Value > 0 && entry.Value <= 5000 {
			result.Ratings = append(result.Ratings, entry)
		}
	}
	return result, nil
}

func userAgent(contact string) (string, error) {
	contact = strings.TrimSpace(contact)
	if len(contact) > 200 || strings.ContainsAny(contact, "\r\n") {
		return "", errors.New("invalid PubAPI contact")
	}
	if contact == "" {
		return "Pawnix/1.0", nil
	}
	return "Pawnix/1.0 (contact: " + contact + ")", nil
}

func (c *Client) CompletedGames(ctx context.Context, username, contact string, limit int) ([]storage.GameInput, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	if !usernamePattern.MatchString(username) || limit < 1 || limit > 500 {
		return nil, errors.New("enter a Chess.com username and a game count from 1 to 500")
	}
	agent, err := userAgent(contact)
	if err != nil {
		return nil, err
	}
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case c.gate <- struct{}{}:
	}
	defer func() { <-c.gate }()

	prefix := c.base + username + "/games"
	var index struct{ Archives []string }
	if err := c.get(ctx, prefix+"/archives", agent, &index); err != nil {
		return nil, err
	}
	slices.Sort(index.Archives)
	index.Archives = slices.Compact(index.Archives)
	var games []storage.GameInput
	total := 0
	for i := len(index.Archives) - 1; i >= 0 && len(games) < limit; i-- {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		month, ok := strings.CutPrefix(index.Archives[i], prefix)
		if !ok || !monthPattern.MatchString(month) {
			return nil, errors.New("Chess.com returned an invalid archive address")
		}
		var archive struct{ Games []archiveGame }
		if err := c.get(ctx, prefix+month, agent, &archive); err != nil {
			return nil, err
		}
		slices.SortStableFunc(archive.Games, func(a, b archiveGame) int {
			switch {
			case a.EndTime > b.EndTime:
				return -1
			case a.EndTime < b.EndTime:
				return 1
			default:
				return 0
			}
		})
		for _, source := range archive.Games {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			game, ok := source.completed()
			if !ok {
				continue
			}
			total += len(game.PGN)
			if total > storage.MaxPGNBytes {
				return nil, errors.New("Chess.com import exceeds 4 MiB. Choose a smaller game count.")
			}
			games = append(games, game)
			if len(games) == limit {
				break
			}
		}
	}
	slices.Reverse(games) // The library lists the most recently inserted games first.
	return games, nil
}

func (c *Client) get(ctx context.Context, url, agent string, out any) error {
	if time.Now().Before(c.retryAfter) {
		return fmt.Errorf("Chess.com rate limited requests. Try again in %s", max(time.Second, time.Until(c.retryAfter).Round(time.Second)))
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	request.Header.Set("User-Agent", agent)
	entry, cached := c.cache[url]
	if entry.etag != "" {
		request.Header.Set("If-None-Match", entry.etag)
	}
	if entry.modified != "" {
		request.Header.Set("If-Modified-Since", entry.modified)
	}
	response, err := c.http.Do(request)
	if err != nil {
		return fmt.Errorf("Chess.com request failed: %w", err)
	}
	defer response.Body.Close()
	switch response.StatusCode {
	case http.StatusNotModified:
		if !cached {
			return errors.New("Chess.com returned 304 without a cached response")
		}
		return json.Unmarshal(entry.body, out)
	case http.StatusTooManyRequests:
		delay := time.Minute
		if until, err := http.ParseTime(response.Header.Get("Retry-After")); err == nil {
			delay = max(time.Second, time.Until(until))
		} else if wait, err := time.ParseDuration(response.Header.Get("Retry-After") + "s"); err == nil {
			delay = max(time.Second, wait)
		}
		c.retryAfter = time.Now().Add(delay)
		return fmt.Errorf("Chess.com rate limited requests. Try again in %s", max(time.Second, time.Until(c.retryAfter).Round(time.Second)))
	case http.StatusNotFound:
		return ErrNotFound
	case http.StatusOK:
	default:
		return fmt.Errorf("Chess.com returned HTTP %d", response.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxResponse+1))
	if err != nil {
		return err
	}
	if len(body) > maxResponse {
		return errors.New("Chess.com archive response is too large")
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("invalid Chess.com response: %w", err)
	}
	c.cacheBytes -= len(entry.body)
	if c.cacheBytes+len(body) > 2*maxResponse || len(c.cache) >= 64 {
		clear(c.cache)
		c.cacheBytes = 0
	}
	c.cache[url] = cachedResponse{response.Header.Get("ETag"), response.Header.Get("Last-Modified"), body}
	c.cacheBytes += len(body)
	return nil
}

func (source archiveGame) completed() (storage.GameInput, bool) {
	if source.Rules != "chess" || source.EndTime <= 0 || len(source.PGN) > storage.MaxPGNBytes {
		return storage.GameInput{}, false
	}
	return ParseCompletedPGN(source.PGN, source.TimeClass)
}

// ParseCompletedPGN converts a standard public game to the local library format.
func ParseCompletedPGN(pgn, timeClass string) (storage.GameInput, bool) {
	pgn = strings.TrimSpace(pgn)
	if pgn == "" || len(pgn) > storage.MaxPGNBytes {
		return storage.GameInput{}, false
	}
	load, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return storage.GameInput{}, false
	}
	game := chess.NewGame(load)
	result := string(game.Outcome())
	if result == "*" {
		result = strings.TrimSpace(game.GetTagPair("Result"))
	}
	if result != "1-0" && result != "0-1" && result != "1/2-1/2" {
		return storage.GameInput{}, false
	}
	moves := game.Moves()
	if len(moves) == 0 || len(moves) > 2048 {
		return storage.GameInput{}, false
	}
	positions := game.Positions()
	tag := func(name, fallback string) string {
		if value := strings.TrimSpace(game.GetTagPair(name)); value != "" {
			return value
		}
		return fallback
	}
	input := storage.GameInput{
		TimeClass: timeClass, PGN: pgn, InitialFEN: positions[0].String(), Result: result,
		White: tag("White", "?"), Black: tag("Black", "?"), Event: tag("Event", "?"),
		Site: tag("Site", "?"), Round: tag("Round", "?"), PlayedOn: tag("Date", "????.??.??"),
		Moves: make([]string, len(moves)),
	}
	for i, move := range moves {
		input.Moves[i] = (chess.UCINotation{}).Encode(positions[i], move)
	}
	return input, true
}
