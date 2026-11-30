package main

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"chessnexus/internal/intelligence"
)

const brillianceSetting = "brilliance-preferences"

type BrillianceSettings struct {
	InvestmentCP int `json:"investmentCP"`
	NearBestCP   int `json:"nearBestCP"`
	Rating       int `json:"rating"`
	Experience   int `json:"experience"`
}

func defaultBrillianceSettings() BrillianceSettings {
	opts := intelligence.DefaultOptions()
	return BrillianceSettings{opts.InvestmentCP, opts.NearBestCP, opts.Rating, opts.Experience}
}

func (s BrillianceSettings) valid() bool {
	return slices.Contains([]int{100, 150, 200, 250, 300}, s.InvestmentCP) &&
		slices.Contains([]int{15, 25, 35, 50}, s.NearBestCP) &&
		s.Rating >= 800 && s.Rating <= 2600 && s.Rating%200 == 0 &&
		s.Experience >= 0 && s.Experience <= 2
}

func (app *App) BrilliancePreferences() (BrillianceSettings, error) {
	settings := defaultBrillianceSettings()
	if app.storageErr != nil {
		return settings, app.storageErr
	}
	if app.store == nil {
		return settings, nil
	}
	ctx, cancel := context.WithTimeout(app.ctx, 3*time.Second)
	defer cancel()
	value, err := app.store.Setting(ctx, brillianceSetting)
	if err != nil || value == "" {
		return settings, err
	}
	if err := json.Unmarshal([]byte(value), &settings); err != nil || !settings.valid() {
		return defaultBrillianceSettings(), errors.New("saved brilliance settings are invalid; save the defaults to restore them")
	}
	return settings, nil
}

func (app *App) SaveBrilliancePreferences(settings BrillianceSettings) error {
	if !settings.valid() {
		return errors.New("choose brilliance settings from the supported values")
	}
	return app.saveEngineSetting(brillianceSetting, settings)
}
