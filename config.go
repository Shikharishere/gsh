package main

import (
	"encoding/json/v2"
	"os"
	"path/filepath"
	"strings"
)

type PromptConfig struct {
	Emoji string `json:"emoji"`
	NameColor [3]int `json:"nameColor"` // RGB [0, 255, 255]
	DirColor [3]int `json:"dirColor"`
}

type Config struct {
	Prompt PromptConfig `json:"prompt"`
	ExtraPaths []string `json:"extra_paths"`
	Aliases map[string]string `json:"aliases"`
	HistorySize int `json:"history_size"`
}

func DefaultConfig() Config {
	return Config{
		Prompt: PromptConfig{
			Emoji: "👀",
			NameColor: [3]int{0, 200, 255},
			DirColor: [3]int{255, 220, 0},
		},
		Aliases: map[string]string{},
		HistorySize: 100,
	}
}

func LoadConfig() Config {
	cfg := DefaultConfig()

	home, err := os.UserHomeDir()

	if err != nil {
		return cfg
	}

	data, err := os.ReadFile(filepath.Join(home, ".gshrc.json"));

	if err != nil {
		return cfg // fall back to default config
	}

	_ = json.Unmarshal(data, &cfg)

	// Append custom dirs to $PATH so non-$PATH commands work
	if len(cfg.ExtraPaths) > 0 {
		currentPath := os.Getenv("PATH")
		joined := strings.Join(cfg.ExtraPaths, string(os.PathListSeparator))
		_ = os.Setenv("PATH", currentPath+string(os.PathListSeparator)+joined)
	}

	// if invalid history size
	if cfg.HistorySize <= 0 {
		cfg.HistorySize = 100
	}

	return cfg
}