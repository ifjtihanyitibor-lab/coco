# ccmc

Midnight Commander style browser for Claude Code sessions. Instead of files, the left panel lists the
directories where Claude sessions were started and the sessions of the current directory; the right panel
previews the selected one. Enter runs `claude --resume <id>` in the session's own directory and brings you
back to the browser when claude exits.

One static binary, no runtime dependencies: runs on any Linux (Debian, Ubuntu, Mint, LMDE, amd64/arm64).

## Build and install

    make install        # -> ~/.local/bin/ccmc
    make dist           # dist/ccmc-linux-amd64, dist/ccmc-linux-arm64

Needs Go 1.22+ only to build.

## Use

    ccmc [directory]    # start in directory (default: see Settings > Start in)
    ccmc -list [dir]    # print sessions under dir, tab separated (scriptable)

Norton Commander layout: menu bar (F9), the session panel with a mini status, the preview panel, and the
function key bar.

| Key | Action |
|---|---|
| ↑ ↓ PgUp PgDn Home End | move |
| Enter, → | open directory / resume session |
| ←, Backspace | parent directory |
| Tab | panel ⇄ preview (in the preview ↑ ↓ PgUp PgDn Home End scroll) |
| Shift+PgUp/PgDn/Home/End | scroll the preview from the panel |
| F1 | help and about |
| F2 | tree / flat list (flat: every session below the current directory) |
| F3 | full-screen preview |
| F5 | resume as a fork (`--fork-session`, new session id) |
| F6 | sort: date, name, turns, size |
| F7, / | search titles, prompts, paths, ids below the current directory; Esc clears |
| F8, Del | delete: moves the transcript to `~/.local/share/ccmc/trash` |
| F9 | menu |
| F10, q | quit |
| r, Ctrl-R | rescan |

`*` marks a session that is open right now in another claude process; resuming it asks first.
Turns = real user prompts in the session.

## Settings

F9 > Options > Settings, stored in `~/.config/ccmc/config.json`: language (English / Magyar), theme
(Norton blue, dark, black & white, Hercules green, Hercules amber, terminal colors), default view, sort, where the preview opens (top / bottom), date
format (short, ISO, relative), start directory (current, last used, home), tool calls in the preview,
confirm before resuming a running session, menu bar always visible, clock, extra claude arguments.

## Where the data comes from

- `~/.claude/projects/*/<session-id>.jsonl`: the transcripts. The session's directory is read from the
  `cwd` field inside, not from the folder name (that encoding is lossy: `/` and `-` both become `-`).
  Title: `custom-title` (set with `/rename`) > `ai-title` > `summary` > first prompt.
- `~/.claude/sessions/<pid>.json`: running claude processes (pid alive and its cmdline contains "claude").
- `$CLAUDE_CONFIG_DIR` replaces `~/.claude`; `$CCMC_CLAUDE` sets the claude binary (default: from PATH).

The transcript format is internal to Claude Code and undocumented. The parser skips what it does not
know; if a Claude Code update changes the format, titles or previews may go missing, but listing and
resume rely only on `cwd` and the file name.
