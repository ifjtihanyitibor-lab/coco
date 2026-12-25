// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Tihanyi Tibor

// Package config loads and saves coco's settings.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// Config is stored as JSON in $XDG_CONFIG_HOME/coco/config.json.
type Config struct {
	Lang           string `json:"lang"`        // en | hu
	Theme          string `json:"theme"`       // midnight | dark | mono | hgreen | hamber | terminal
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

func Default() *Config {
	return &Config{
		Lang: "en", Theme: "midnight", View: "tree", Sort: "date", PreviewAt: "top",
		DateFormat: "short", StartIn: "current", ShowTools: true, ConfirmRunning: true,
		MenuBar: true, Clock: true,
	}
}

// Path is the settings file: $XDG_CONFIG_HOME/coco/config.json.
func Path() string {
	d := os.Getenv("XDG_CONFIG_HOME")
	if d == "" {
		h, _ := os.UserHomeDir()
		d = filepath.Join(h, ".config")
	}
	return filepath.Join(d, "coco", "config.json")
}

// DataDir is coco's data directory (the trash lives here).
func DataDir() string {
	d := os.Getenv("XDG_DATA_HOME")
	if d == "" {
		h, _ := os.UserHomeDir()
		d = filepath.Join(h, ".local", "share")
	}
	return filepath.Join(d, "coco")
}

// Load returns the defaults overlaid with the file, if any. Before the
// rename to coco the file was ccmc/config.json: it is read if there is no
// new one yet (the next save writes the new path).
func Load(path string) *Config {
	c := Default()
	b, err := os.ReadFile(path)
	if err != nil {
		b, err = os.ReadFile(filepath.Join(filepath.Dir(filepath.Dir(path)), "ccmc", "config.json"))
	}
	if err == nil {
		json.Unmarshal(b, c)
	}
	if c.Theme == "norton" {
		c.Theme = "midnight"
	}
	return c
}

// Save writes the config atomically.
func (c *Config) Save(path string) error {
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
