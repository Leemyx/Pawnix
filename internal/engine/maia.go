package engine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

var maiaUCI = func() uciAdapter {
	adapter := lc0UCI
	adapter.label = "Maia"
	adapter.prediction = true
	adapter.profiles = maiaProfiles
	return adapter
}()

func NewMaia(config Config, enabled bool) *Manager {
	return newUCIManager(config, engineCommand, maiaUCI, enabled)
}

func DefaultMaiaConfig() Config { return maiaProfiles()[1] }

func maiaProfiles() []Config {
	profiles := lc0Profiles()
	for i := range profiles {
		profiles[i].Rating = 1500
		profiles[i].MultiPV = 1
		profiles[i].Threads = 1
	}
	return profiles
}

func ValidateMaiaConfig(config Config) (Config, error) {
	config, err := validateNetworkConfig(config, "Maia")
	if err != nil {
		return Config{}, err
	}
	if config.Rating < 1100 || config.Rating > 1900 || config.Rating%100 != 0 {
		return Config{}, errors.New("choose a Maia model rating from 1100 to 1900 in steps of 100")
	}
	if config.Weights != "" && !strings.EqualFold(filepath.Base(config.Weights), maiaFileName(config.Rating)) {
		return Config{}, errors.New("choose the official Maia weight file for the selected rating")
	}
	config.MultiPV = 1
	return config, nil
}

func maiaFileName(rating int) string { return fmt.Sprintf("maia-%d.pb.gz", rating) }

func maiaWeights(executable string, rating int) string {
	name := maiaFileName(rating)
	dir := filepath.Dir(executable)
	candidates := []string{dir, filepath.Join(dir, "maia"), filepath.Join(dir, "weights")}
	if app, err := os.Executable(); err == nil {
		root := filepath.Clean(filepath.Join(filepath.Dir(app), "..", ".."))
		if _, err := os.Stat(filepath.Join(root, "wails.json")); err == nil {
			candidates = append(candidates, filepath.Join(root, ".tools", "maia-v1"))
		}
	}
	root := filepath.Clean(filepath.Join(dir, "..", ".."))
	if _, err := os.Stat(filepath.Join(root, "wails.json")); err == nil {
		candidates = append(candidates, filepath.Join(root, ".tools", "maia-v1"))
	}
	for _, folder := range candidates {
		path := filepath.Join(folder, name)
		if _, err := identifyNetwork(path); err == nil {
			return path
		}
	}
	return ""
}
