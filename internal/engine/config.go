package engine

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type Config struct {
	Tablebases string `json:"tablebases"`
	Rating     int    `json:"rating"`
	Weights    string `json:"weights"`
	Backend    string `json:"backend"`
	Path       string `json:"path"`
	Profile    string `json:"profile"`
	Threads    int    `json:"threads"`
	Hash       int    `json:"hash"`
	Depth      int    `json:"depth"`
	MultiPV    int    `json:"multiPV"`
	TimeMS     int    `json:"timeMS"`
}

func Profiles() []Config {
	cores := runtime.NumCPU()
	return []Config{
		{Profile: "Battery Saver", Threads: 1, Hash: 32, Depth: 14, MultiPV: 1, TimeMS: 1000},
		{Profile: "Balanced", Threads: min(cores, 4), Hash: 128, Depth: 18, MultiPV: 3, TimeMS: 5000},
		{Profile: "Maximum Performance", Threads: min(cores, 6), Hash: 256, Depth: 24, MultiPV: 3, TimeMS: 20000},
	}
}

func DefaultConfig() Config { return Profiles()[1] }

func ValidateConfig(config Config) (Config, error) {
	switch config.Profile {
	case "Quick":
		config.Profile = "Battery Saver"
	case "Deep":
		config.Profile = "Maximum Performance"
	case "Battery Saver", "Balanced", "Maximum Performance":
	default:
		return Config{}, errors.New("select a Stockfish analysis profile")
	}
	config, err := validateConfig(config, "Stockfish")
	if err != nil {
		return Config{}, err
	}
	config.Tablebases = strings.TrimSpace(config.Tablebases)
	if config.Tablebases != "" {
		if !filepath.IsAbs(config.Tablebases) || len(config.Tablebases) > 1024 ||
			strings.ContainsAny(config.Tablebases, "\r\n\x00;") || strings.Contains(config.Tablebases, " value ") {
			return Config{}, errors.New("enter one absolute Syzygy tablebase directory")
		}
	}
	return config, nil
}

func validateConfig(config Config, label string) (Config, error) {
	config.Path = strings.TrimSpace(config.Path)
	if config.Path != "" && (!filepath.IsAbs(config.Path) || strings.ContainsAny(config.Path, "\x00\r\n")) {
		return Config{}, fmt.Errorf("enter an absolute path to the %s executable", label)
	}
	if label != "Stockfish" && config.Profile != "Quick" && config.Profile != "Balanced" && config.Profile != "Deep" {
		return Config{}, fmt.Errorf("select a %s analysis profile", label)
	}
	if config.Threads < 1 || config.Threads > 12 || config.Hash < 16 || config.Hash > 2048 ||
		config.Depth < 1 || config.Depth > 40 || config.MultiPV < 1 || config.MultiPV > 5 ||
		config.TimeMS < 250 || config.TimeMS > 120000 {
		return Config{}, fmt.Errorf("%s settings are outside the supported ranges", label)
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

var errMissing = errors.New("engine executable not found")

func detect(path string) (string, error) {
	names := []string{"stockfish"}
	if runtime.GOOS == "windows" {
		names = []string{"stockfish.exe", "stockfish-windows-x86-64-universal.exe", "stockfish-windows-x86-64-avx2.exe"}
	}
	return findExecutable(path, "Stockfish", names, func(name string) bool {
		return strings.HasPrefix(name, "stockfish")
	})
}

func findExecutable(path, label string, names []string, matches func(string) bool) (string, error) {
	if path != "" {
		if !executable(path) {
			return "", fmt.Errorf("the configured %s path is not an executable file", label)
		}
		return path, nil
	}
	for _, name := range names {
		if found, err := exec.LookPath(name); err == nil && filepath.IsAbs(found) && executable(found) {
			return found, nil
		}
	}
	var directories []string
	if app, err := os.Executable(); err == nil {
		dir := filepath.Dir(app)
		directories = append(directories, dir, filepath.Join(dir, "engines"), filepath.Join(dir, strings.ToLower(label)))
		root := filepath.Clean(filepath.Join(dir, "..", ".."))
		if _, err := os.Stat(filepath.Join(root, "wails.json")); err == nil {
			switch label {
			case "Patricia":
				directories = append(directories, filepath.Join(root, ".tools", "patricia-5.1"))
			case "Lc0":
				directories = append(directories, filepath.Join(root, ".tools", "lc0-0.32.1"))
			case "Stockfish":
				directories = append(directories, filepath.Join(root, ".tools", "stockfish-19", "stockfish"))
			}
		}
	}
	if runtime.GOOS == "windows" {
		if local := os.Getenv("LOCALAPPDATA"); filepath.IsAbs(local) {
			directories = append(directories, filepath.Join(local, "ChessNexus", "engines"), filepath.Join(local, "Programs", label))
		}
		if programs := os.Getenv("ProgramFiles"); filepath.IsAbs(programs) {
			directories = append(directories, filepath.Join(programs, label))
		}
	} else {
		directories = append(directories, "/usr/games", "/usr/local/games")
	}
	for _, dir := range directories {
		for _, name := range names {
			candidate := filepath.Join(dir, name)
			if executable(candidate) {
				return candidate, nil
			}
		}
		if matches == nil {
			continue
		}
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			candidate := filepath.Join(dir, entry.Name())
			if matches(strings.ToLower(entry.Name())) && executable(candidate) {
				return candidate, nil
			}
		}
	}
	return "", errMissing
}
