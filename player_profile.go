package main

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"chessnexus/internal/engine"
	"chessnexus/internal/intelligence"
	"chessnexus/internal/storage"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const playerProfileSetting = storage.PlayerProfileSetting

type savedPlayerProfile struct {
	Profile   intelligence.PlayerProfile
	EngineKey [32]byte
	Games     []intelligence.ProfileGameResult
}

type PlayerProfileProgress struct {
	Game  int `json:"game"`
	Games int `json:"games"`
	Move  int `json:"move"`
	Moves int `json:"moves"`
}

func (app *App) loadPlayerProfile(ctx context.Context) (*savedPlayerProfile, error) {
	data, err := app.store.Setting(ctx, playerProfileSetting)
	if err != nil || data == "" {
		return nil, err
	}
	var saved savedPlayerProfile
	if err := json.Unmarshal([]byte(data), &saved); err != nil {
		return nil, fmt.Errorf("read saved player profile: %w", err)
	}
	return &saved, nil
}

func (app *App) PlayerProfile() (*intelligence.PlayerProfile, error) {
	if app.storageErr != nil {
		return nil, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	saved, err := app.loadPlayerProfile(ctx)
	if err != nil || saved == nil {
		return nil, err
	}
	return &saved.Profile, nil
}

func (app *App) GeneratePlayerProfile(id, player string) (intelligence.PlayerProfile, error) {
	if app.storageErr != nil {
		return intelligence.PlayerProfile{}, app.storageErr
	}
	ctx, done, err := app.startStudyTask(id, 45*time.Minute, true)
	if err != nil {
		return intelligence.PlayerProfile{}, err
	}
	defer done()
	return app.buildPlayerProfile(ctx, player, func(progress PlayerProfileProgress) {
		runtime.EventsEmit(app.ctx, "chess:player-profile:"+id, progress)
	})
}

func (app *App) buildPlayerProfile(ctx context.Context, player string, publish func(PlayerProfileProgress)) (intelligence.PlayerProfile, error) {
	player = strings.TrimSpace(player)
	games, err := app.store.ProfileGames(ctx, player)
	if err != nil {
		return intelligence.PlayerProfile{}, err
	}
	if len(games) == 0 {
		return intelligence.PlayerProfile{}, errors.New("no completed games found for this player in My Games")
	}
	status := app.engine.Status()
	if status.Kind != "ready" {
		return intelligence.PlayerProfile{}, errors.New("set up Stockfish to analyze the player profile")
	}
	opts := intelligence.DefaultOptions()
	settings, _ := app.BrilliancePreferences()
	opts.Thresholds = settings.ExpectedPoints
	opts.GradingModel = settings.GradingModel
	opts.ProbeDepth = min(12, max(8, status.Config.Depth))
	opts.VerifyDepth = opts.ProbeDepth + 1
	opts.ProbeMS = min(600, status.Config.TimeMS)
	detector, err := intelligence.NewDetector(app.engine, opts)
	if err != nil {
		return intelligence.PlayerProfile{}, err
	}
	key, err := profileEngineKey(status, opts)
	if err != nil {
		return intelligence.PlayerProfile{}, err
	}
	previous, err := app.loadPlayerProfile(ctx)
	if err != nil {
		return intelligence.PlayerProfile{}, err
	}
	cache := make(map[int64]intelligence.ProfileGameResult)
	if previous != nil && previous.EngineKey == key && strings.EqualFold(previous.Profile.Player, player) {
		for _, result := range previous.Games {
			cache[result.Game.ID] = result
		}
	}
	results := make([]intelligence.ProfileGameResult, 0, len(games))
	for i, game := range games {
		if err := ctx.Err(); err != nil {
			return intelligence.PlayerProfile{}, err
		}
		if publish != nil {
			publish(PlayerProfileProgress{Game: i + 1, Games: len(games)})
		}
		if hit, ok := cache[game.ID]; ok && hit.Game == game {
			results = append(results, hit)
			continue
		}
		pgn, err := app.store.GamePGN(ctx, game.ID)
		if err != nil {
			return intelligence.PlayerProfile{}, err
		}
		lastUpdate := time.Time{}
		result, err := detector.ProfileGame(ctx, game, pgn, func(done, total int) {
			if publish != nil && (done == total || time.Since(lastUpdate) >= 100*time.Millisecond) {
				publish(PlayerProfileProgress{Game: i + 1, Games: len(games), Move: done, Moves: total})
				lastUpdate = time.Now()
			}
		})
		if err != nil {
			return intelligence.PlayerProfile{}, fmt.Errorf("game %d: %w", game.ID, err)
		}
		results = append(results, result)
	}
	if app.engine.Status().Revision != status.Revision {
		return intelligence.PlayerProfile{}, errors.New("Stockfish settings changed during profile analysis")
	}
	report := intelligence.BuildPlayerProfile(player, results)
	data, err := json.Marshal(savedPlayerProfile{Profile: report, EngineKey: key, Games: results})
	if err != nil {
		return intelligence.PlayerProfile{}, err
	}
	if err := app.store.SavePlayerProfile(ctx, string(data)); err != nil {
		return intelligence.PlayerProfile{}, err
	}
	return report, nil
}

func profileEngineKey(status engine.Status, opts intelligence.Options) ([32]byte, error) {
	file, err := os.Stat(status.Path)
	if err != nil {
		return [32]byte{}, fmt.Errorf("check Stockfish executable: %w", err)
	}
	data, err := json.Marshal(struct {
		Name, Path, Algorithm string
		Size, Modified        int64
		Config                engine.Config
		Options               intelligence.Options
	}{status.Name, status.Path, intelligence.ClassificationVersion, file.Size(), file.ModTime().UnixNano(), status.Config, opts})
	if err != nil {
		return [32]byte{}, err
	}
	return sha256.Sum256(data), nil
}
