# Claude Commander (`ccmc`)

Norton Commander style browser for Claude Code sessions. Instead of files, the left panel lists the
directories where Claude sessions were started and the sessions of the current directory; the right panel
previews the selected one. Enter runs `claude --resume <id>` in the session's own directory and brings you
back to the browser when claude exits.

One static binary, no runtime dependencies: runs on any Linux (Debian, Ubuntu, Mint, LMDE, amd64/arm64).

## Install

Linux and macOS, amd64 and arm64. Pick one:

**Script** (any Linux, macOS): downloads the latest release to `~/.local/bin`, checks its checksum.

    curl -fsSL https://raw.githubusercontent.com/ifjtihanyitibor-lab/ccmc/main/install.sh | sh

**Homebrew** (macOS, Linux):

    brew install ifjtihanyitibor-lab/tap/ccmc

**Debian / Ubuntu / Mint / LMDE**: the `.deb` from the
[latest release](https://github.com/ifjtihanyitibor-lab/ccmc/releases/latest)
(`ccmc_amd64.deb` or `ccmc_arm64.deb`):

    sudo apt install ./ccmc_amd64.deb

Or any archive from the release page: one static binary, no dependencies.

### macOS notes

- The binary is not signed with an Apple Developer ID. The script and Homebrew install it without the
  quarantine flag, so it just runs. If you downloaded the archive with a browser, run once:
  `xattr -d com.apple.quarantine ccmc`
- Terminal.app gives F1–F12 to the system (brightness, volume). Press **Esc, then 1..9 / 0** for F1..F10
  (as in mc), or Alt/Option+digit, or turn on "Use F1, F2, etc. keys as standard function keys".
- Shift+PgUp/PgDn scroll Terminal.app itself: use Tab to move into the preview instead.

## Build from source

    make install        # -> ~/.local/bin/ccmc (needs Go 1.22+)
    make dist           # static binaries for linux amd64/arm64

## Release

Push a tag: `git tag v0.2.0 && git push origin v0.2.0`. The `release` workflow runs GoReleaser
(`.goreleaser.yaml`): binaries and `.deb`s on the GitHub release, the cask in
`ifjtihanyitibor-lab/homebrew-tap` (write deploy key, secret `TAP_DEPLOY_KEY`). Tags like `v0.2.0-rc1`
make a pre-release and leave the tap alone.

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
