// Claude Commander (command: ccmc): a Norton Commander style browser for Claude Code sessions.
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
)

var version = "dev"

func main() {
	list := flag.Bool("list", false, "print the sessions (tab separated) instead of opening the browser")
	showVer := flag.Bool("version", false, "print the version")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "usage: ccmc [-list] [directory]\n\n"+
			"Claude Commander: Norton Commander style browser for Claude Code sessions; Enter resumes one.\n"+
			"Settings: ~/.config/ccmc/config.json (F9 > Options > Settings).\n"+
			"Reads $CLAUDE_CONFIG_DIR (default ~/.claude); claude binary from $CCMC_CLAUDE or PATH.\n\n")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *showVer {
		fmt.Println("Claude Commander (ccmc)", version)
		return
	}

	cfgPath := configPath()
	cfg := loadConfig(cfgPath)
	lang = cfg.Lang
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
	root := claudeDir()

	if *list {
		run := runningSessions(root)
		for _, s := range scanAll(root) {
			if !under(s.Cwd, start) {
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

	claude := os.Getenv("CCMC_CLAUDE")
	if claude == "" {
		var err error
		if claude, err = exec.LookPath("claude"); err != nil {
			fmt.Fprintln(os.Stderr, "ccmc: claude is not on PATH (set CCMC_CLAUDE)")
			os.Exit(1)
		}
	}
	if err := newApp(cfg, cfgPath, root, claude, start).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "ccmc:", err)
		os.Exit(1)
	}
}
