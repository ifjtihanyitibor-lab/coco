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

    ccmc [directory]    # start in directory (default: current)
    ccmc -list [dir]    # print sessions under dir, tab separated (scriptable)

| Key | Action |
|---|---|
| ↑ ↓ PgUp PgDn Home End, j k | move |
| Enter, →, l | open directory / resume session |
| ←, Backspace, h | parent directory |
| F5, f | resume as a fork (`--fork-session`, new session id) |
| Tab | focus the preview (scroll it), Tab/Esc back |
| F3 | full-screen preview |
| / | search titles, prompts, paths, ids below the current directory; Esc clears |
| r, Ctrl-R | rescan |
| q, F10 | quit |

`*` marks a session that is open right now in another claude process; resuming it asks first
(fork, resume anyway, cancel).

## Where the data comes from

- `~/.claude/projects/*/<session-id>.jsonl`: the transcripts. The session's directory is read from the
  `cwd` field inside, not from the folder name (that encoding is lossy: `/` and `-` both become `-`).
  Title: `custom-title` (set with `/rename`) > `ai-title` > `summary` > first prompt.
- `~/.claude/sessions/<pid>.json`: running claude processes (pid alive and its cmdline contains "claude").
- `$CLAUDE_CONFIG_DIR` replaces `~/.claude`; `$CCMC_CLAUDE` sets the claude binary (default: from PATH).

The transcript format is internal to Claude Code and undocumented. The parser skips what it does not
know; if a Claude Code update changes the format, titles or previews may go missing, but listing and
resume rely only on `cwd` and the file name.
