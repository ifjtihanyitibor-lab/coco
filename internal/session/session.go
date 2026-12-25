// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Tihanyi Tibor

// Package session reads Claude Code's session transcripts (~/.claude/projects/*/*.jsonl).
// The format is internal to Claude Code and undocumented: every field is
// optional here and unknown line types are skipped.

package session

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ifjtihanyitibor-lab/coco/internal/i18n"
)

type Session struct {
	ID          string
	Path        string // the .jsonl file
	Cwd         string // directory the session runs in (from the transcript)
	Title       string // custom-title > ai-title > summary
	FirstPrompt string
	LastPrompt  string
	Branch      string
	Version     string
	ModTime     time.Time
	Size        int64
	Turns       int // real user prompts
}

// DisplayTitle is a one-line title, never empty.
func (s *Session) DisplayTitle() string {
	for _, t := range []string{s.Title, s.FirstPrompt, s.LastPrompt} {
		if t = oneLine(t, 100); t != "" {
			return t
		}
	}
	return i18n.T("no_title")
}

type rawLine struct {
	Type        string `json:"type"`
	Cwd         string `json:"cwd"`
	SessionID   string `json:"sessionId"`
	GitBranch   string `json:"gitBranch"`
	Version     string `json:"version"`
	Timestamp   string `json:"timestamp"`
	IsMeta      bool   `json:"isMeta"`
	IsSidechain bool   `json:"isSidechain"`
	Message     *struct {
		Content json.RawMessage `json:"content"`
	} `json:"message"`
	AiTitle     string `json:"aiTitle"`
	CustomTitle string `json:"customTitle"`
	Summary     string `json:"summary"`
	LastPrompt  string `json:"lastPrompt"`
}

// ClaudeDir is Claude Code's config directory: $CLAUDE_CONFIG_DIR or ~/.claude.
func ClaudeDir() string {
	if d := os.Getenv("CLAUDE_CONFIG_DIR"); d != "" {
		return d
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".claude")
}

// ScanAll indexes every session that has at least one real user prompt,
// newest first.
func ScanAll(root string) []*Session {
	files, _ := filepath.Glob(filepath.Join(root, "projects", "*", "*.jsonl"))
	res := make([]*Session, len(files))
	sem := make(chan struct{}, runtime.NumCPU())
	var wg sync.WaitGroup
	for i, f := range files {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			res[i] = scanFile(f)
		}()
	}
	wg.Wait()
	out := res[:0]
	for _, s := range res {
		if s != nil {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ModTime.After(out[j].ModTime) })
	return out
}

var (
	kUserOrAsst = [][]byte{[]byte(`"type":"user"`), []byte(`"type":"assistant"`)}
	kUser       = []byte(`"type":"user"`)
	kToolResult = []byte(`"tool_result"`)
	kIsMeta     = []byte(`"isMeta":true`)
	kSidechain  = []byte(`"isSidechain":true`)
	kMeta       = [][]byte{[]byte(`"ai-title"`), []byte(`"custom-title"`), []byte(`"summary"`), []byte(`"last-prompt"`)}
)

func containsAny(b []byte, keys [][]byte) bool {
	for _, k := range keys {
		if bytes.Contains(b, k) {
			return true
		}
	}
	return false
}

// eachLine calls f for every line of the file (lines can be megabytes long).
func eachLine(path string, f func([]byte)) error {
	fh, err := os.Open(path)
	if err != nil {
		return err
	}
	defer fh.Close()
	r := bufio.NewReaderSize(fh, 1<<20)
	for {
		line, err := r.ReadBytes('\n')
		if len(line) > 0 {
			f(line)
		}
		if err != nil {
			return nil
		}
	}
}

func scanFile(path string) *Session {
	st, err := os.Stat(path)
	if err != nil {
		return nil
	}
	s := &Session{
		ID:      strings.TrimSuffix(filepath.Base(path), ".jsonl"),
		Path:    path,
		ModTime: st.ModTime(),
		Size:    st.Size(),
	}
	var aiTitle, custom, summary, firstCmd string
	eachLine(path, func(line []byte) {
		// Turns are counted from the raw bytes: decoding every line is slow.
		if bytes.Contains(line, kUser) && !bytes.Contains(line, kToolResult) &&
			!bytes.Contains(line, kIsMeta) && !bytes.Contains(line, kSidechain) {
			s.Turns++
		}
		// Only the first real user prompt is needed from the (big) message lines.
		if s.FirstPrompt == "" && containsAny(line, kUserOrAsst) {
			// A bare slash command (/clear, /model) makes a poor title: keep
			// it only as a fallback.
			var l rawLine
			if json.Unmarshal(line, &l) != nil || l.Type != "user" || l.IsMeta || l.IsSidechain || l.Message == nil {
				return
			}
			t := contentText(l.Message.Content, false)
			if t == "" {
				return
			}
			s.Cwd, s.Branch, s.Version = l.Cwd, l.GitBranch, l.Version
			if strings.HasPrefix(t, "/") && !strings.ContainsAny(t, " \n") {
				if firstCmd == "" {
					firstCmd = t
				}
				return
			}
			s.FirstPrompt = t
			return
		}
		if len(line) < 64<<10 && containsAny(line, kMeta) {
			var l rawLine
			if json.Unmarshal(line, &l) != nil {
				return
			}
			switch l.Type {
			case "ai-title":
				aiTitle = l.AiTitle
			case "custom-title":
				custom = l.CustomTitle
			case "summary":
				summary = l.Summary
			case "last-prompt":
				s.LastPrompt = l.LastPrompt
			}
		}
	})
	if s.FirstPrompt == "" {
		s.FirstPrompt = firstCmd
	}
	if s.FirstPrompt == "" || s.Cwd == "" {
		return nil // metadata-only file, nothing to resume
	}
	s.Cwd = filepath.Clean(s.Cwd)
	switch {
	case custom != "":
		s.Title = custom
	case aiTitle != "":
		s.Title = aiTitle
	default:
		s.Title = summary
	}
	return s
}

var (
	reCmdName = regexp.MustCompile(`<command-name>(.*?)</command-name>`)
	reCmdArgs = regexp.MustCompile(`(?s)<command-args>(.*?)</command-args>`)
)

// contentText returns the human-readable text of a message's content.
// With tools, assistant tool calls are shown as [Name].
func contentText(raw json.RawMessage, tools bool) string {
	var str string
	if json.Unmarshal(raw, &str) == nil {
		return cleanText(str)
	}
	var blocks []struct {
		Type string `json:"type"`
		Text string `json:"text"`
		Name string `json:"name"`
	}
	if json.Unmarshal(raw, &blocks) != nil {
		return ""
	}
	var parts []string
	for _, b := range blocks {
		switch b.Type {
		case "text":
			if t := cleanText(b.Text); t != "" {
				parts = append(parts, t)
			}
		case "tool_use":
			if tools {
				parts = append(parts, "["+b.Name+"]")
			}
		}
	}
	return strings.Join(parts, "\n")
}

// cleanText drops harness noise and turns slash-command markup into "/cmd args".
func cleanText(t string) string {
	t = strings.TrimSpace(t)
	for _, p := range []string{"<system-reminder>", "<local-command-", "Caveat:", "<user-prompt-submit-hook>"} {
		if strings.HasPrefix(t, p) {
			return ""
		}
	}
	if strings.HasPrefix(t, "<command-") {
		m := reCmdName.FindStringSubmatch(t)
		if m == nil {
			return ""
		}
		cmd := m[1]
		if a := reCmdArgs.FindStringSubmatch(t); a != nil && strings.TrimSpace(a[1]) != "" {
			cmd += " " + strings.TrimSpace(a[1])
		}
		return cmd
	}
	return t
}

type Msg struct {
	User bool
	Text string
	Time time.Time
}

// LoadMessages returns the last max user/assistant messages of a transcript.
// Consecutive assistant lines (one per content block) are merged.
func LoadMessages(path string, max int, tools bool) []Msg {
	var msgs []Msg
	eachLine(path, func(line []byte) {
		if !containsAny(line, kUserOrAsst) {
			return
		}
		var l rawLine
		if json.Unmarshal(line, &l) != nil || l.Message == nil || l.IsMeta || l.IsSidechain {
			return
		}
		if l.Type != "user" && l.Type != "assistant" {
			return
		}
		user := l.Type == "user"
		t := contentText(l.Message.Content, tools && !user)
		if t == "" {
			return
		}
		ts, _ := time.Parse(time.RFC3339Nano, l.Timestamp)
		if n := len(msgs); n > 0 && !user && !msgs[n-1].User {
			prev := msgs[n-1].Text
			sep := "\n"
			// keep runs of tool calls on one line: [Bash] [Read] [Edit]
			if strings.HasPrefix(t, "[") && strings.HasPrefix(prev[strings.LastIndex(prev, "\n")+1:], "[") {
				sep = " "
			}
			msgs[n-1].Text = prev + sep + t
			return
		}
		msgs = append(msgs, Msg{User: user, Text: t, Time: ts})
		if len(msgs) > 4*max {
			msgs = append(msgs[:0], msgs[len(msgs)-max:]...)
		}
	})
	if len(msgs) > max {
		msgs = msgs[len(msgs)-max:]
	}
	return msgs
}

// Running maps session id -> pid for Claude processes that are alive,
// from ~/.claude/sessions/<pid>.json.
func Running(root string) map[string]int {
	out := map[string]int{}
	files, _ := filepath.Glob(filepath.Join(root, "sessions", "*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var v struct {
			PID       int    `json:"pid"`
			SessionID string `json:"sessionId"`
		}
		if json.Unmarshal(b, &v) != nil || v.PID <= 0 || v.SessionID == "" {
			continue
		}
		if alive(v.PID) {
			out[v.SessionID] = v.PID
		}
	}
	return out
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > max {
		s = string(r[:max-1]) + "…"
	}
	return s
}

// Under reports whether p is dir or inside it.
func Under(p, dir string) bool {
	return p == dir || dir == "/" || strings.HasPrefix(p, dir+"/")
}

// Rename gives the session a custom title the way Claude Code's /rename does:
// it appends a custom-title line to the transcript (the last one wins).
func Rename(s *Session, title string) error {
	b, err := json.Marshal(struct {
		Type        string `json:"type"`
		CustomTitle string `json:"customTitle"`
		SessionID   string `json:"sessionId"`
	}{"custom-title", title, s.ID})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(s.Path, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	// Never glue the line to an unterminated last line.
	if st, err := f.Stat(); err == nil && st.Size() > 0 {
		last := make([]byte, 1)
		if r, err := os.Open(s.Path); err == nil {
			r.ReadAt(last, st.Size()-1)
			r.Close()
		}
		if last[0] != '\n' {
			b = append([]byte{'\n'}, b...)
		}
	}
	if _, err := f.Write(append(b, '\n')); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
