// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Tihanyi Tibor

// Conversation Commander (command: coco): a Midnight Commander style browser for Claude Code sessions.
// Walk the directory tree, see which sessions were started where, preview
// them, and press Enter to run `claude --resume` in the right directory.
package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ifjtihanyitibor-lab/coco/internal/config"
	"github.com/ifjtihanyitibor-lab/coco/internal/i18n"
	"github.com/ifjtihanyitibor-lab/coco/internal/session"
	"github.com/ifjtihanyitibor-lab/coco/internal/ui"
)

var version = "dev"

func main() {
	list := flag.Bool("list", false, "print the sessions (tab separated) instead of opening the browser")
	showVer := flag.Bool("version", false, "print the version")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: coco [-list] [directory]\n\n"+
			"Conversation Commander: Midnight Commander style browser for Claude Code sessions; Enter resumes one.\n"+
			"Settings: ~/.config/coco/config.json (F9 > Options > Settings).\n"+
			"Reads $CLAUDE_CONFIG_DIR (default ~/.claude); claude binary from $COCO_CLAUDE or PATH.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVer {
		fmt.Println("Conversation Commander (coco)", version)
		return
	}

	cfgPath := config.Path()
	cfg := config.Load(cfgPath)
	i18n.SetLang(cfg.Lang)
	start, _ := os.Getwd()
	switch {
	case flag.NArg() > 0:
		start = flag.Arg(0)
	case cfg.StartIn == "home":
		start, _ = os.UserHomeDir()
	case cfg.StartIn == "last" && cfg.LastDir != "":
		start = cfg.LastDir
	}
	start, _ = filepath.Abs(start)
	root := session.ClaudeDir()

	if *list {
		run := session.Running(root)
		for _, s := range session.ScanAll(root) {
			if !session.Under(s.Cwd, start) {
				continue
			}
			mark := ""
			if _, ok := run[s.ID]; ok {
				mark = "*"
			}
			fmt.Printf("%s\t%s%s\t%s\t%s\n", s.ModTime.Format("2006-01-02 15:04"), mark, s.ID, s.Cwd,
				strings.ReplaceAll(s.DisplayTitle(), "\t", " "))
		}
		return
	}

	claude := os.Getenv("COCO_CLAUDE")
	if claude == "" {
		claude = os.Getenv("CCMC_CLAUDE") // the name before the rename to coco
	}
	if claude == "" {
		var err error
		if claude, err = exec.LookPath("claude"); err != nil {
			fmt.Fprintln(os.Stderr, "coco: claude is not on PATH (set COCO_CLAUDE)")
			os.Exit(1)
		}
	}
	ui.Version = version
	if err := ui.New(cfg, cfgPath, root, claude, start).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "coco:", err)
		os.Exit(1)
	}
}
