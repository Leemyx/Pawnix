package engine

import (
	"runtime"
	"strings"
)

var patriciaUCI = uciAdapter{
	label:    "Patricia",
	detect:   detectPatricia,
	matches:  func(name string) bool { return strings.EqualFold(strings.SplitN(name, " ", 2)[0], "Patricia") },
	required: []string{"Threads", "Hash", "MultiPV"},
	profiles: patriciaProfiles,
}

// Patricia supplies stylistic candidates. Its scores are specific to its
// aggressive evaluation. Use Stockfish to verify candidate quality.
func NewPatricia(config Config, enabled bool) *Manager {
	return newUCIManager(config, engineCommand, patriciaUCI, enabled)
}

func DefaultPatriciaConfig() Config { return patriciaProfiles()[1] }

func ValidatePatriciaConfig(config Config) (Config, error) { return validateConfig(config, "Patricia") }

func patriciaProfiles() []Config {
	cores := runtime.NumCPU()
	return []Config{
		{Profile: "Quick", Threads: 1, Hash: 32, Depth: 10, MultiPV: 3, TimeMS: 800},
		{Profile: "Balanced", Threads: min(cores, 2), Hash: 64, Depth: 14, MultiPV: 3, TimeMS: 1500},
		{Profile: "Deep", Threads: min(cores, 3), Hash: 128, Depth: 18, MultiPV: 3, TimeMS: 3500},
	}
}

func detectPatricia(path string) (string, error) {
	names := []string{"patricia", "patricia_v3", "patricia_v2"}
	if runtime.GOOS == "windows" {
		for i := range names {
			names[i] += ".exe"
		}
	}
	return findExecutable(path, "Patricia", names, nil)
}
