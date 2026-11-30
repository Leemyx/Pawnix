package engine

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type Config struct {
	Path    string `json:"path"`
	Profile string `json:"profile"`
	Threads int    `json:"threads"`
	Hash    int    `json:"hash"`
	Depth   int    `json:"depth"`
	MultiPV int    `json:"multiPV"`
	TimeMS  int    `json:"timeMS"`
}

func Profiles() []Config {
	cores := runtime.NumCPU()
	return []Config{
		{Profile: "Quick", Threads: min(cores, 2), Hash: 64, Depth: 13, MultiPV: 3, TimeMS: 1500},
		{Profile: "Balanced", Threads: min(cores, 4), Hash: 128, Depth: 18, MultiPV: 3, TimeMS: 5000},
		{Profile: "Deep", Threads: min(cores, 6), Hash: 256, Depth: 24, MultiPV: 3, TimeMS: 20000},
	}
}

func DefaultConfig() Config { return Profiles()[1] }

func ValidateConfig(config Config) (Config, error) {
	config.Path = strings.TrimSpace(config.Path)
	if config.Path != "" && (!filepath.IsAbs(config.Path) || strings.ContainsAny(config.Path, "\x00\r\n")) {
		return Config{}, errors.New("enter an absolute path to the Stockfish executable")
	}
	switch config.Profile {
	case "Quick", "Balanced", "Deep":
	default:
		return Config{}, errors.New("select a Stockfish analysis profile")
	}
	if config.Threads < 1 || config.Threads > 12 || config.Hash < 16 || config.Hash > 2048 ||
		config.Depth < 1 || config.Depth > 40 || config.MultiPV < 1 || config.MultiPV > 5 ||
		config.TimeMS < 250 || config.TimeMS > 120000 {
		return Config{}, errors.New("Stockfish settings are outside the supported ranges")
	}
	return config, nil
}

func executable(path string) bool {
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	if runtime.GOOS == "windows" {
		return strings.EqualFold(filepath.Ext(path), ".exe")
	}
	return info.Mode().Perm()&0111 != 0
}

var errMissing = errors.New("Stockfish was not found. Choose its executable in Settings.")

func detect(path string) (string, error) {
	if path != "" {
		if !executable(path) {
			return "", errors.New("the configured Stockfish path is not an executable file")
		}
		return path, nil
	}
	names := []string{"stockfish"}
	if runtime.GOOS == "windows" {
		names = []string{"stockfish.exe", "stockfish-windows-x86-64-universal.exe", "stockfish-windows-x86-64-avx2.exe"}
	}
	for _, name := range names {
		if found, err := exec.LookPath(name); err == nil && filepath.IsAbs(found) && executable(found) {
			return found, nil
		}
	}
	var directories []string
	if app, err := os.Executable(); err == nil {
		dir := filepath.Dir(app)
		directories = append(directories, dir, filepath.Join(dir, "engines"), filepath.Join(dir, "stockfish"))
	}
	if runtime.GOOS == "windows" {
		if local := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(local) {
			directories = append(directories, filepath.Join(local, "ChessNexus", "engines"), filepath.Join(local, "Programs", "Stockfish"))
		}
		if programs := os.Getenv("ProgramFiles"); filepath.IsAbs(programs) {
			directories = append(directories, filepath.Join(programs, "Stockfish"))
		}
	} else {
		directories = append(directories, "/usr/games", "/usr/local/games")
	}
	for _, dir := range directories {
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			candidate := filepath.Join(dir, entry.Name())
			if strings.HasPrefix(strings.ToLower(entry.Name()), "stockfish") && executable(candidate) {
				return candidate, nil
			}
		}
	}
	return "", errMissing
}
