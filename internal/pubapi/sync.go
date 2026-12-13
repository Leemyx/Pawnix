package pubapi

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"chessnexus/internal/storage"
)

const syncAgent = "Pawnix/1.0 (desktop public game sync)"

func (c *Client) ValidateAccount(ctx context.Context, username string) error {
	if !usernamePattern.MatchString(username) {
		return errors.New("enter a valid Chess.com username")
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case c.gate <- struct{}{}:
	}
	defer func() { <-c.gate }()
	var player struct{ Username string }
	return c.get(ctx, c.base+username, syncAgent, &player)
}

// SyncArchives emits completed games in archive order and returns a checkpoint
// only when every selected archive and its imports have succeeded.
func (c *Client) SyncArchives(ctx context.Context, username, lastMonth string, emit func(storage.ExternalChessGame) error) (string, error) {
	return c.walkArchives(ctx, username, lastMonth, syncAgent, false, emit, nil)
}

// ImportHistory deliberately ignores the incremental cursor, including for existing accounts.
func (c *Client) ImportHistory(ctx context.Context, username, contact string, emit func(storage.ExternalChessGame) error, skipped func()) error {
	agent, err := userAgent(contact)
	if err != nil {
		return err
	}
	_, err = c.walkArchives(ctx, username, "", agent, true, emit, skipped)
	return err
}

func (c *Client) walkArchives(ctx context.Context, username, lastMonth, agent string, full bool, emit func(storage.ExternalChessGame) error, skipped func()) (string, error) {
	if !usernamePattern.MatchString(username) {
		return lastMonth, errors.New("enter a valid Chess.com username")
	}
	select {
	case <-ctx.Done():
		return lastMonth, ctx.Err()
	case c.gate <- struct{}{}:
	}
	defer func() { <-c.gate }()

	prefix := c.base + username + "/games"
	var index struct{ Archives []string }
	if err := c.get(ctx, prefix+"/archives", agent, &index); err != nil {
		return lastMonth, err
	}
	months, err := selectArchives(prefix, index.Archives, lastMonth)
	if err != nil {
		return lastMonth, err
	}
	if !full && lastMonth == "" && len(months) > 3 {
		months = months[len(months)-3:]
	}
	latest := lastMonth
	for i, month := range months {
		if i > 0 {
			timer := time.NewTimer(200 * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return lastMonth, ctx.Err()
			case <-timer.C:
			}
		}
		var archive struct{ Games []archiveGame }
		if err := c.get(ctx, prefix+month, agent, &archive); err != nil {
			return lastMonth, err
		}
		for _, source := range archive.Games {
			if err := ctx.Err(); err != nil {
				return lastMonth, err
			}
			game, ok := source.completed()
			if !ok {
				if skipped != nil {
					skipped()
				}
				continue
			}
			id := source.UUID
			if id == "" {
				id = source.URL
			}
			if id == "" {
				if skipped != nil {
					skipped()
				}
				continue
			}
			if source.White.Username != "" {
				game.White = source.White.Username
			}
			if source.Black.Username != "" {
				game.Black = source.Black.Username
			}
			if err := emit(storage.ExternalChessGame{GameInput: game, ID: id, URL: source.URL, WhiteRating: source.White.Rating, BlackRating: source.Black.Rating, PlayedAt: source.EndTime * 1000}); err != nil {
				return lastMonth, err
			}
		}
		latest = max(latest, strings.ReplaceAll(month[1:], "/", "-"))
	}
	return latest, nil
}

func selectArchives(prefix string, urls []string, lastMonth string) ([]string, error) {
	months := make([]string, 0, len(urls))
	for _, url := range urls {
		month, ok := strings.CutPrefix(url, prefix)
		if !ok || !monthPattern.MatchString(month) {
			return nil, errors.New("Chess.com returned an invalid archive address")
		}
		if strings.ReplaceAll(month[1:], "/", "-") >= lastMonth {
			months = append(months, month)
		}
	}
	slices.Sort(months)
	months = slices.Compact(months)
	return months, nil
}
