package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"chessnexus/internal/intelligence"
)

const styleProfilesSetting = "style-profiles"

func (app *App) StyleProfiles() ([]intelligence.StyleProfile, error) {
	if app.storageErr != nil {
		return nil, app.storageErr
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	value, err := app.store.Setting(ctx, styleProfilesSetting)
	if err != nil || value == "" {
		return nil, err
	}
	var list []intelligence.StyleProfile
	err = json.Unmarshal([]byte(value), &list)
	return list, err
}

func (app *App) SaveStyleProfile(profile intelligence.StyleProfile) ([]intelligence.StyleProfile, error) {
	profile.Name = strings.TrimSpace(profile.Name)
	if profile.Style != intelligence.StyleCustom || len(profile.Name) < 1 || len(profile.Name) > 60 {
		return nil, errors.New("provide a custom style name of 1–60 bytes")
	}
	if err := profile.Validate(); err != nil {
		return nil, err
	}
	app.engineSave.Lock()
	defer app.engineSave.Unlock()
	list, err := app.StyleProfiles()
	if err != nil {
		return nil, err
	}
	for i, existing := range list {
		if strings.EqualFold(existing.Name, profile.Name) {
			list[i] = profile
			return list, app.saveEngineSetting(styleProfilesSetting, list)
		}
	}
	if len(list) >= 20 {
		return nil, errors.New("up to 20 custom styles can be saved")
	}
	list = append(list, profile)
	return list, app.saveEngineSetting(styleProfilesSetting, list)
}
