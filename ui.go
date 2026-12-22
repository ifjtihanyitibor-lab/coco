package main

import (
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"
	"time"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type entryKind int

const (
	kUp entryKind = iota
	kDir
	kSession
)

type entry struct {
	kind  entryKind
	name  string // dir name, or ".."
	path  string // dir path
	count int    // sessions under a dir
	s     *Session
}

type previewCache struct {
	mod  time.Time
	msgs []Msg
}

type App struct {
	root     string
	claude   string
	dir      string
	filter   string
	sessions []*Session
	running  map[string]int
	entries  []entry
	cache    map[string]previewCache
	zoomed   bool

	app     *tview.Application
	pages   *tview.Pages
	body    *tview.Flex
	list    *tview.List
	preview *tview.TextView
	bottom  *tview.Pages
	input   *tview.InputField
}

const keyHelp = " [::b]Enter[::-] resume  [::b]F5[::-] fork  [::b]←/Bksp[::-] up  [::b]Tab[::-] preview  [::b]F3[::-] zoom  [::b]/[::-] search  [::b]r[::-] reload  [::b]q/F10[::-] quit"

func newApp(root, claude, start string) *App {
	a := &App{root: root, claude: claude, cache: map[string]previewCache{}}
	a.app = tview.NewApplication()

	a.list = tview.NewList().ShowSecondaryText(false).SetHighlightFullLine(true).
		SetWrapAround(false)
	a.list.SetBorder(true)
	a.list.SetChangedFunc(func(i int, _, _ string, _ rune) { a.showPreview(i) })
	a.list.SetInputCapture(a.listKeys)

	a.preview = tview.NewTextView().SetDynamicColors(true).SetWrap(true).SetWordWrap(true).
		SetScrollable(true)
	a.preview.SetBorder(true).SetTitle(" Preview ")
	a.preview.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		switch {
		case ev.Key() == tcell.KeyTab || ev.Key() == tcell.KeyEsc:
			a.app.SetFocus(a.list)
			return nil
		case ev.Key() == tcell.KeyF3:
			a.toggleZoom()
			return nil
		case ev.Key() == tcell.KeyEnter:
			a.openCurrent(false)
			return nil
		}
		return ev
	})

	a.input = tview.NewInputField().SetLabel(" / ").SetFieldBackgroundColor(tcell.ColorDefault)
	a.input.SetChangedFunc(func(t string) {
		a.filter = strings.TrimSpace(t)
		a.refresh("")
	})
	a.input.SetDoneFunc(func(k tcell.Key) {
		if k == tcell.KeyEsc {
			a.endFilter()
			return
		}
		a.app.SetFocus(a.list) // Enter: keep the filter, go to the list
	})

	help := tview.NewTextView().SetDynamicColors(true).SetText(keyHelp)
	a.bottom = tview.NewPages().
		AddPage("help", help, true, true).
		AddPage("input", a.input, true, false)

	a.body = tview.NewFlex().
		AddItem(a.list, 0, 1, true).
		AddItem(a.preview, 0, 1, false)
	main := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(a.body, 0, 1, true).
		AddItem(a.bottom, 1, 0, false)
	a.pages = tview.NewPages().AddPage("main", main, true, true)
	a.app.SetRoot(a.pages, true)

	a.reload()
	a.dir = a.startDir(start)
	a.refresh("")
	return a
}

func (a *App) reload() {
	a.sessions = scanAll(a.root)
	a.running = runningSessions(a.root)
}

// startDir: the requested directory if any session lives under it, otherwise
// the deepest directory that holds all sessions.
func (a *App) startDir(start string) string {
	start = filepath.Clean(start)
	for _, s := range a.sessions {
		if under(s.Cwd, start) {
			return start
		}
	}
	if len(a.sessions) == 0 {
		return start
	}
	common := a.sessions[0].Cwd
	for _, s := range a.sessions[1:] {
		for !under(s.Cwd, common) {
			common = filepath.Dir(common)
		}
	}
	return common
}

// under reports whether p is dir or inside it.
func under(p, dir string) bool {
	return p == dir || dir == "/" || strings.HasPrefix(p, dir+"/")
}

func (a *App) buildEntries() []entry {
	var out []entry
	if a.filter != "" {
		q := strings.ToLower(a.filter)
		for _, s := range a.sessions {
			if !under(s.Cwd, a.dir) {
				continue
			}
			hay := strings.ToLower(s.Title + "\n" + s.FirstPrompt + "\n" + s.LastPrompt + "\n" + s.Cwd + "\n" + s.ID)
			if strings.Contains(hay, q) {
				out = append(out, entry{kind: kSession, s: s})
			}
		}
		return out
	}
	if a.dir != "/" {
		out = append(out, entry{kind: kUp, name: "..", path: filepath.Dir(a.dir)})
	}
	dirs := map[string]int{}
	var here []entry
	for _, s := range a.sessions {
		switch {
		case s.Cwd == a.dir:
			here = append(here, entry{kind: kSession, s: s})
		case under(s.Cwd, a.dir):
			rel := strings.TrimPrefix(s.Cwd, a.dir)
			rel = strings.TrimPrefix(rel, "/")
			dirs[strings.SplitN(rel, "/", 2)[0]]++
		}
	}
	names := make([]string, 0, len(dirs))
	for n := range dirs {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		out = append(out, entry{kind: kDir, name: n, path: filepath.Join(a.dir, n), count: dirs[n]})
	}
	return append(out, here...) // sessions are already newest first
}

// refresh rebuilds the list; selectKey (a dir path or session id) is
// selected if present, otherwise the first session or the top.
func (a *App) refresh(selectKey string) {
	a.entries = a.buildEntries()
	a.list.Clear()
	sel := -1
	for i, e := range a.entries {
		a.list.AddItem(a.label(e), "", 0, nil)
		key := e.path
		if e.kind == kSession {
			key = e.s.ID
		}
		if sel < 0 && selectKey != "" && key == selectKey {
			sel = i
		}
	}
	if sel < 0 {
		sel = 0
		for i, e := range a.entries {
			if selectKey == "" && e.kind == kSession {
				sel = i
				break
			}
		}
	}
	title := " " + tildify(a.dir) + " "
	if a.filter != "" {
		title = fmt.Sprintf(" %s  /%s (%d) ", tildify(a.dir), a.filter, len(a.entries))
	}
	a.list.SetTitle(title)
	if len(a.entries) > 0 {
		a.list.SetCurrentItem(sel)
	}
	a.showPreview(a.list.GetCurrentItem())
}

func (a *App) label(e entry) string {
	switch e.kind {
	case kUp:
		return "[blue::b]..[-::-]"
	case kDir:
		return fmt.Sprintf("[blue::b]▸ %s/[-::-] [gray](%d)[-]", tview.Escape(e.name), e.count)
	}
	s := e.s
	mark := " "
	if _, ok := a.running[s.ID]; ok {
		mark = "[green::b]*[-::-]"
	}
	l := fmt.Sprintf("[gray]%s[-] %s %s", shortTime(s.ModTime), mark, tview.Escape(s.DisplayTitle()))
	if a.filter != "" && s.Cwd != a.dir {
		rel, _ := filepath.Rel(a.dir, s.Cwd)
		l += " [gray](" + tview.Escape(rel) + ")[-]"
	}
	return l
}

func (a *App) current() *entry {
	i := a.list.GetCurrentItem()
	if i < 0 || i >= len(a.entries) {
		return nil
	}
	return &a.entries[i]
}

func (a *App) showPreview(i int) {
	a.preview.Clear()
	if i < 0 || i >= len(a.entries) {
		a.preview.SetText("[gray]No sessions here.[-]")
		return
	}
	e := a.entries[i]
	var b strings.Builder
	switch e.kind {
	case kUp, kDir:
		fmt.Fprintf(&b, "[blue::b]%s[-::-]\n\n", tview.Escape(tildify(e.path)))
		n := 0
		for _, s := range a.sessions {
			if under(s.Cwd, e.path) {
				if n < 15 {
					fmt.Fprintf(&b, "[gray]%s[-] %s\n", shortTime(s.ModTime), tview.Escape(s.DisplayTitle()))
				}
				n++
			}
		}
		fmt.Fprintf(&b, "\n[gray]%d sessions[-]", n)
		a.preview.SetText(b.String()).ScrollToBeginning()
		return
	}
	s := e.s
	fmt.Fprintf(&b, "[yellow::b]%s[-::-]\n", tview.Escape(s.DisplayTitle()))
	fmt.Fprintf(&b, "[gray]%s · %s · %s", s.ModTime.Format("2006-01-02 15:04"), humanSize(s.Size), s.ID)
	if s.Branch != "" {
		fmt.Fprintf(&b, " · %s", tview.Escape(s.Branch))
	}
	fmt.Fprintf(&b, "\n%s[-]\n", tview.Escape(tildify(s.Cwd)))
	if pid, ok := a.running[s.ID]; ok {
		fmt.Fprintf(&b, "[green::b]running now (pid %d)[-::-]\n", pid)
	}
	if _, err := os.Stat(s.Cwd); err != nil {
		b.WriteString("[red::b]directory does not exist[-::-]\n")
	}
	b.WriteString("[gray]" + strings.Repeat("─", 40) + "[-]\n")

	c, ok := a.cache[s.Path]
	if !ok || !c.mod.Equal(s.ModTime) {
		c = previewCache{mod: s.ModTime, msgs: loadMessages(s.Path, 40)}
		a.cache[s.Path] = c
	}
	for _, m := range c.msgs {
		text := tview.Escape(truncate(m.Text, 1500))
		if m.User {
			fmt.Fprintf(&b, "\n[green::b]> [-::-][green]%s[-]\n", text)
		} else {
			fmt.Fprintf(&b, "\n%s\n", text)
		}
	}
	a.preview.SetText(b.String()).ScrollToEnd()
}

func (a *App) listKeys(ev *tcell.EventKey) *tcell.EventKey {
	switch ev.Key() {
	case tcell.KeyEnter, tcell.KeyRight:
		a.openCurrent(false)
		return nil
	case tcell.KeyLeft, tcell.KeyBackspace, tcell.KeyBackspace2:
		a.goUp()
		return nil
	case tcell.KeyF5:
		a.openCurrent(true)
		return nil
	case tcell.KeyF3:
		a.toggleZoom()
		return nil
	case tcell.KeyTab:
		a.app.SetFocus(a.preview)
		return nil
	case tcell.KeyF10:
		a.app.Stop()
		return nil
	case tcell.KeyEsc:
		if a.filter != "" {
			a.endFilter()
		}
		return nil
	case tcell.KeyCtrlR:
		a.rescan()
		return nil
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'q':
			a.app.Stop()
			return nil
		case '/':
			a.bottom.SwitchToPage("input")
			a.app.SetFocus(a.input)
			return nil
		case 'r':
			a.rescan()
			return nil
		case 'f':
			a.openCurrent(true)
			return nil
		case 'h':
			a.goUp()
			return nil
		case 'l':
			a.openCurrent(false)
			return nil
		}
	}
	return ev
}

func (a *App) endFilter() {
	a.filter = ""
	a.input.SetText("")
	a.bottom.SwitchToPage("help")
	a.app.SetFocus(a.list)
	a.refresh("")
}

func (a *App) toggleZoom() {
	a.zoomed = !a.zoomed
	if a.zoomed {
		a.body.ResizeItem(a.list, 0, 0)
		a.app.SetFocus(a.preview)
	} else {
		a.body.ResizeItem(a.list, 0, 1)
		a.app.SetFocus(a.list)
	}
}

func (a *App) goUp() {
	if a.filter != "" || a.dir == "/" {
		return
	}
	from := a.dir
	a.dir = filepath.Dir(a.dir)
	a.refresh(from)
}

func (a *App) rescan() {
	key := ""
	if e := a.current(); e != nil {
		key = e.path
		if e.kind == kSession {
			key = e.s.ID
		}
	}
	a.reload()
	a.refresh(key)
}

func (a *App) openCurrent(fork bool) {
	e := a.current()
	if e == nil {
		return
	}
	switch e.kind {
	case kUp:
		a.goUp()
	case kDir:
		a.dir = e.path
		a.refresh("")
	case kSession:
		a.resume(e.s, fork)
	}
}

func (a *App) resume(s *Session, fork bool) {
	if _, err := os.Stat(s.Cwd); err != nil {
		a.message(fmt.Sprintf("The session's directory is missing:\n%s", s.Cwd))
		return
	}
	if pid, ok := a.running[s.ID]; ok && !fork {
		a.confirm(fmt.Sprintf("This session is already open (pid %d).\nResume it here too?", pid),
			[]string{"Fork", "Resume", "Cancel"}, func(label string) {
				switch label {
				case "Fork":
					a.launch(s, true)
				case "Resume":
					a.launch(s, false)
				}
			})
		return
	}
	a.launch(s, fork)
}

// launch runs claude in the session's directory with the TUI suspended,
// then comes back to the browser.
func (a *App) launch(s *Session, fork bool) {
	args := []string{"--resume", s.ID}
	if fork {
		args = append(args, "--fork-session")
	}
	var runErr error
	a.app.Suspend(func() {
		fmt.Printf("ccmc: cd %s && claude %s\n", s.Cwd, strings.Join(args, " "))
		// Catch SIGINT/SIGQUIT here so a Ctrl-C meant for claude cannot kill
		// the browser; catching (unlike ignoring) is not inherited by claude.
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGQUIT)
		cmd := exec.Command(a.claude, args...)
		cmd.Dir = s.Cwd
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		runErr = cmd.Run()
		signal.Stop(sig)
	})
	a.reload()
	if fork {
		a.refresh("")
	} else {
		a.refresh(s.ID)
	}
	if runErr != nil {
		if _, ok := runErr.(*exec.ExitError); !ok {
			a.message("Could not start claude:\n" + runErr.Error())
		}
	}
}

func (a *App) confirm(text string, buttons []string, done func(label string)) {
	m := tview.NewModal().SetText(text).AddButtons(buttons).
		SetDoneFunc(func(_ int, label string) {
			a.pages.RemovePage("modal")
			a.app.SetFocus(a.list)
			done(label)
		})
	a.pages.AddPage("modal", m, true, true)
	a.app.SetFocus(m)
}

func (a *App) message(text string) {
	a.confirm(text, []string{"OK"}, func(string) {})
}

func (a *App) Run() error { return a.app.Run() }

func shortTime(t time.Time) string {
	if t.Year() == time.Now().Year() {
		return t.Format("01-02 15:04")
	}
	return t.Format("2006-01-02 ")
}

func humanSize(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%d KB", n>>10)
	}
	return fmt.Sprintf("%d B", n)
}

func truncate(s string, max int) string {
	if r := []rune(s); len(r) > max {
		return string(r[:max]) + " …"
	}
	return s
}

func tildify(p string) string {
	if h, err := os.UserHomeDir(); err == nil && under(p, h) && h != "/" {
		return "~" + strings.TrimPrefix(p, h)
	}
	return p
}
