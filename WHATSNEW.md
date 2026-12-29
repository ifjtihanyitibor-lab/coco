# What's new

## 0.3.8 (2026-12-29)

- Fix (#1): a directory without sessions disappeared from the tree once you
  left it, so you could not walk back to it and start a session there, e.g. on
  a machine where Claude Code was never used. The start directory, the home
  directory and the directory of a newly started session now always stay in
  the tree (with 0 sessions).
- coco now always starts in the directory you asked for (current, last used,
  home or the argument), even if no session was started there; it used to jump
  to the directory that holds all sessions.

## 0.3.7 (2026-12-25)

- License: GNU GPL version 3 or later (`LICENSE`). Release archives and the
  `.deb` also carry `THIRD_PARTY_LICENSES`, the licenses of the compiled-in
  Go modules.
- Installer (`install.sh`): if `~/.local/bin` is not on the PATH, it adds it
  to the login shell's startup file: `~/.zshrc` for zsh (the macOS default),
  `~/.bash_profile` (macOS) or `~/.bashrc` for bash, `config.fish` for fish,
  `~/.profile` otherwise. Only once; `COCO_NO_MODIFY_PATH=1` just prints the
  line. It used to suggest `~/.profile`, which zsh does not read.

## 0.3.6 (2026-12-23)

- F3 is called View (Nézet), as in Midnight Commander.

## 0.3.5 (2026-12-23)

- New session in any directory: `n` or Ins (also Session > New session...)
  asks for a directory, offering the selected one, and starts `claude` there.
  Afterwards the panel shows that directory with the new session selected.
- On a directory, fork (F5), rename (F6) and delete (F8) do nothing: their
  key labels are blank and the menu shows them dimmed. F5 used to open the
  directory.

## 0.3.4 (2026-12-22)

- Fix: after the rename dialog (F6) was closed with Enter, the panel lost the
  keyboard (no cursor bar, arrows and Tab did nothing until F9).

## 0.3.3 (2026-12-22)

- The Midnight theme uses Midnight Commander's colors: light gray text and
  borders on blue, white directories, yellow headers, gray secondary text.

## 0.3.2 (2026-12-22)

- F6 renames a session, the same way `/rename` does in claude (a custom title
  in the transcript). Running sessions cannot be renamed.
- Sort moves to F4.

## 0.3.1 (2026-12-22)

- F3 is called Preview (it was Zoom).
- The language switch left the Options menu; set it in Settings.

## 0.3.0 (2026-12-22)

- Source split into packages: `cmd/coco` and `internal/` (config, i18n,
  session, ui). `go install` path: `github.com/ifjtihanyitibor-lab/coco/cmd/coco@latest`.

## 0.2.0 (2026-12-22)

- New name: Conversation Commander, command `coco` (was `ccmc`).
- Settings and trash moved to `~/.config/coco` and `~/.local/share/coco`;
  an old `~/.config/ccmc/config.json` is read until the first save.
- `COCO_CLAUDE` replaces `CCMC_CLAUDE` (the old one still works).
- The blue theme is called Midnight (old "norton" configs still work).

## 0.1.0 (2026-12-22)

First release.

- Midnight Commander style browser for Claude Code sessions: directories and
  sessions on the left, a preview on the right; Enter resumes a session in its
  own directory and comes back when claude exits.
- Menu bar (F9), function key bar, help (F1), tree / flat view (F2), zoomed
  preview (F3), fork (F5), sort (F6), search (F7, /), delete to the trash (F8).
- Running sessions marked with `*`.
- Settings dialog: English / Magyar, six themes (blue, dark, black & white,
  Hercules green and amber, terminal colors), date format, start directory
  and more.
- Linux and macOS (amd64, arm64): GitHub releases, `.deb`, Homebrew tap,
  `install.sh`. Esc / Alt + digit for F1..F10 where the terminal keeps the
  F keys.
