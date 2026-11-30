package engine

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

var lc0UCI = uciAdapter{
	label: "Lc0",
	detect: func(path string) (string, error) {
		name := "lc0"
		if runtime.GOOS == "windows" {
			name += ".exe"
		}
		return findExecutable(path, "Lc0", []string{name}, nil)
	},
	matches:  func(name string) bool { return strings.HasPrefix(strings.ToLower(name), "lc0 ") },
	required: []string{"Threads", "MultiPV", "WeightsFile", "Backend"},
	profiles: lc0Profiles,
	network:  true,
}

func NewLc0(config Config, enabled bool) *Manager {
	return newUCIManager(config, engineCommand, lc0UCI, enabled)
}

func DefaultLc0Config() Config { return lc0Profiles()[1] }

func ValidateLc0Config(c Config) (Config, error) {
	return validateNetworkConfig(c, "Lc0")
}

func validateNetworkConfig(c Config, label string) (Config, error) {
	c, err := validateConfig(c, label)
	if err != nil {
		return c, err
	}
	c.Weights = strings.TrimSpace(c.Weights)
	if c.Weights != "" && (!filepath.IsAbs(c.Weights) || strings.ContainsAny(c.Weights, "\x00\r\n") || len(c.Weights) > 1024 || strings.Contains(c.Weights, " value ")) {
		return Config{}, errors.New("enter an absolute path to the Lc0 network weights")
	}
	switch c.Backend {
	case "blas", "eigen", "cuda-auto", "onnx-dml":
	default:
		return Config{}, errors.New("choose a supported Lc0 backend")
	}
	return c, nil
}

func lc0Profiles() []Config {
	profiles := patriciaProfiles()
	for i := range profiles {
		profiles[i].Backend = "blas"
	}
	return profiles
}

type networkFile struct {
	modified, size int64
}

func identifyNetwork(path string) (networkFile, error) {
	if path == "" {
		return networkFile{}, errors.New("choose a local Lc0 weights file in Settings")
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return networkFile{}, fmt.Errorf("Lc0 weights file is missing or unreadable: %s", path)
	}
	return networkFile{modified: info.ModTime().UnixNano(), size: info.Size()}, nil
}

func bundledWeights(executable string) string {
	dir := filepath.Dir(executable)
	for _, folder := range []string{dir, filepath.Join(dir, "weights")} {
		entries, _ := os.ReadDir(folder)
		var candidate string
		for _, entry := range entries {
			name := strings.ToLower(entry.Name())
			if entry.IsDir() || (!strings.HasSuffix(name, ".pb.gz") && !strings.HasSuffix(name, ".pb")) {
				continue
			}
			if candidate != "" {
				return ""
			}
			candidate = filepath.Join(folder, entry.Name())
		}
		if candidate != "" {
			return candidate
		}
	}
	return ""
}
