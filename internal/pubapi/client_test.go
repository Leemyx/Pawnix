package pubapi

import (
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func fixtureResponse(status int, value any) *http.Response {
	body, _ := json.Marshal(value)
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(body)))}
}

func TestCompletedArchivesAndConditionalRequests(t *testing.T) {
	c := New()
	prefix := endpoint + "demo/games"
	oldest, newest := prefix+"/2024/01", prefix+"/2024/02"
	var requests []string
	pgn := "[White \"Demo\"]\n[Black \"Other\"]\n[Result \"1-0\"]\n\n1. e4 e5 1-0"
	oldGame := archiveGame{PGN: strings.Replace(pgn, "e4 e5", "d4 d5", 1), Rules: "chess", EndTime: 1, TimeClass: "daily"}
	newGame := archiveGame{PGN: pgn, Rules: "chess", EndTime: 2, TimeClass: "blitz"}
	unfinished := archiveGame{PGN: strings.ReplaceAll(pgn, "1-0", "*"), Rules: "chess", EndTime: 3}
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		url := r.URL.String()
		requests = append(requests, url)
		if r.UserAgent() != "ChessNexus/1.0 (contact: fixture@example.org)" {
			t.Fatalf("user agent = %q", r.UserAgent())
		}
		if len(requests) > 3 {
			if r.Header.Get("If-None-Match") != "fixture" || r.Header.Get("If-Modified-Since") != "Mon, 01 Jan 2024 00:00:00 GMT" {
				t.Fatalf("missing cache validators: %v", r.Header)
			}
			return fixtureResponse(http.StatusNotModified, nil), nil
		}
		var response *http.Response
		switch url {
		case prefix + "/archives":
			response = fixtureResponse(http.StatusOK, map[string]any{"archives": []string{newest, oldest}})
		case newest:
			response = fixtureResponse(http.StatusOK, map[string]any{"games": []archiveGame{newGame, unfinished}})
		case oldest:
			response = fixtureResponse(http.StatusOK, map[string]any{"games": []archiveGame{oldGame}})
		default:
			t.Fatalf("unexpected URL %s", url)
		}
		response.Header.Set("ETag", "fixture")
		response.Header.Set("Last-Modified", "Mon, 01 Jan 2024 00:00:00 GMT")
		return response, nil
	})

	for range 2 {
		games, err := c.CompletedGames(t.Context(), "Demo", "fixture@example.org", 2)
		if err != nil || len(games) != 2 || games[0].Moves[0] != "d2d4" || games[1].Moves[0] != "e2e4" || games[1].TimeClass != "blitz" {
			t.Fatalf("games = %+v, error = %v", games, err)
		}
	}
	if want := []string{prefix + "/archives", newest, oldest}; !slices.Equal(requests[:3], want) || !slices.Equal(requests[3:], want) {
		t.Fatalf("requested archives = %v", requests)
	}
}

func TestRateLimitAndUntrustedArchive(t *testing.T) {
	c := New()
	calls := 0
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Path == "/pub/player/invalid/games/archives" {
			return fixtureResponse(http.StatusOK, map[string]any{"archives": []string{"https://example.org/2024/01"}}), nil
		}
		response := fixtureResponse(http.StatusTooManyRequests, nil)
		response.Header.Set("Retry-After", "60")
		return response, nil
	})
	if _, err := c.CompletedGames(t.Context(), "invalid", "", 1); err == nil || !strings.Contains(err.Error(), "invalid archive") {
		t.Fatalf("archive check = %v", err)
	}
	for range 2 {
		if _, err := c.CompletedGames(t.Context(), "limited", "", 1); err == nil || !strings.Contains(err.Error(), "rate limited") {
			t.Fatalf("rate limit = %v", err)
		}
	}
	if calls != 2 {
		t.Fatalf("unexpected requests: %d", calls)
	}
}

func TestRatingsUsePublicCategoriesOnly(t *testing.T) {
	c := New()
	c.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != endpoint+"demo/stats" || r.UserAgent() != "ChessNexus/1.0" {
			t.Fatal("unexpected ratings request", r.URL)
		}
		return fixtureResponse(http.StatusOK, map[string]any{
			"fide": 0, "chess960_daily": map[string]any{"last": map[string]int{"rating": 1920}},
			"chess_blitz": map[string]any{"last": map[string]int{"rating": 1500}},
			"chess_rapid": map[string]any{"last": map[string]int{"rating": 1608}},
			"chess_daily": map[string]any{"last": map[string]int{"rating": 0}},
		}), nil
	})
	got, err := c.Ratings(t.Context(), " Demo ", "")
	if err != nil || got.Username != "demo" || got.FetchedAt == "" || !slices.Equal(got.Ratings, []Rating{{"blitz", 1500}, {"rapid", 1608}}) {
		t.Fatalf("ratings = %+v, error = %v", got, err)
	}
}
