package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config is stored as JSON in $XDG_CONFIG_HOME/ccmc/config.json.
type Config struct {
	Lang           string `json:"lang"`        // en | hu
	Theme          string `json:"theme"`       // norton | dark | terminal
	View           string `json:"view"`        // tree | flat
	Sort           string `json:"sort"`        // date | name | turns | size
	PreviewAt      string `json:"preview_at"`  // top | bottom
	DateFormat     string `json:"date_format"` // short | iso | relative
	StartIn        string `json:"start_in"`    // current | last | home
	LastDir        string `json:"last_dir"`
	ShowTools      bool   `json:"show_tools"`
	ConfirmRunning bool   `json:"confirm_running"`
	MenuBar        bool   `json:"menu_bar"` // always visible (else only while F9 is open)
	Clock          bool   `json:"clock"`
	ExtraArgs      string `json:"extra_args"` // appended to every claude call
}

func defaultConfig() *Config {
	return &Config{
		Lang: "en", Theme: "norton", View: "tree", Sort: "date", PreviewAt: "top",
		DateFormat: "short", StartIn: "current", ShowTools: true, ConfirmRunning: true,
		MenuBar: true, Clock: true,
	}
}

func configPath() string {
	d := os.Getenv("XDG_CONFIG_HOME")
	if d == "" {
		h, _ := os.UserHomeDir()
		d = filepath.Join(h, ".config")
	}
	return filepath.Join(d, "ccmc", "config.json")
}

func dataDir() string {
	d := os.Getenv("XDG_DATA_HOME")
	if d == "" {
		h, _ := os.UserHomeDir()
		d = filepath.Join(h, ".local", "share")
	}
	return filepath.Join(d, "ccmc")
}

// loadConfig returns the defaults overlaid with the file, if any.
func loadConfig(path string) *Config {
	c := defaultConfig()
	if b, err := os.ReadFile(path); err == nil {
		json.Unmarshal(b, c)
	}
	return c
}

func (c *Config) save(path string) error {
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append(b, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}
