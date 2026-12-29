// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Tihanyi Tibor

// Package ui is the Norton Commander style terminal interface.
package ui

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

	"github.com/ifjtihanyitibor-lab/coco/internal/config"
	"github.com/ifjtihanyitibor-lab/coco/internal/i18n"
	"github.com/ifjtihanyitibor-lab/coco/internal/session"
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
	s     *session.Session
}

func (e entry) key() string {
	if e.kind == kSession {
		return e.s.ID
	}
	return e.path
}

type previewCache struct {
	mod   time.Time
	tools bool
	msgs  []session.Msg
}

type App struct {
	cfg          *config.Config
	cfgPath      string
	root, claude string
	dir          string
	anchors      []string // directories kept in the tree even without sessions
	filter       string
	searching    bool
	menuOpen     int // index of the open menu, -1 if none
	zoomed       bool
	sessions     []*session.Session
	running      map[string]int
	entries      []entry
	cache        map[string]previewCache
	th           Theme
	modal        bool // a dialog is open
	escAt        time.Time

	app     *tview.Application
	pages   *tview.Pages
	mainBox *tview.Flex
	body    *tview.Flex
	left    *tview.Flex
	table   *tview.Table
	status  *tview.TextView
	preview *tview.TextView
	menubar *tview.Box
	keybar  *tview.Box
	input   *tview.InputField
}

// New creates the browser; Run starts it.
func New(cfg *config.Config, cfgPath, root, claude, start string) *App {
	a := &App{cfg: cfg, cfgPath: cfgPath, root: root, claude: claude, menuOpen: -1,
		cache: map[string]previewCache{}}
	a.app = tview.NewApplication()
	a.app.SetInputCapture(a.globalKeys)
	a.reload()
	a.dir = filepath.Clean(start)
	home, _ := os.UserHomeDir()
	a.anchor(a.dir)
	a.anchor(home)
	a.build("")
	go a.clock()
	return a
}

func (a *App) Run() error {
	err := a.app.Run()
	a.cfg.LastDir = a.dir
	a.cfg.Save(a.cfgPath)
	return err
}

func (a *App) clock() {
	for range time.Tick(15 * time.Second) {
		if a.cfg.Clock {
			a.app.QueueUpdateDraw(func() {})
		}
	}
}

func (a *App) reload() {
	a.sessions = session.ScanAll(a.root)
	a.running = session.Running(a.root)
}

// anchor keeps a directory in the tree even if no session was started under
// it (the start directory, home, a new session's directory): one can always
// walk back to it and start a session there.
func (a *App) anchor(d string) {
	if d == "" {
		return
	}
	d = filepath.Clean(d)
	for _, x := range a.anchors {
		if x == d {
			return
		}
	}
	a.anchors = append(a.anchors, d)
}

// ---------------------------------------------------------------- layout

// build (re)creates every widget from the config: used at start and after
// the theme or the language changed.
func (a *App) build(selectKey string) {
	i18n.SetLang(a.cfg.Lang)
	a.th = themeByName(a.cfg.Theme)
	a.th.applyGlobal()
	th := a.th

	a.table = tview.NewTable().SetSelectable(true, false).SetFixed(1, 0).SetSeparator('│')
	a.table.SetBordersColor(th.Border).SetBackgroundColor(th.Bg)
	a.table.SetSelectionChangedFunc(func(int, int) { a.onSelect() })
	a.table.SetInputCapture(a.panelKeys)
	a.table.SetFocusFunc(func() { a.focusStyle(true) })
	a.table.SetBlurFunc(func() { a.focusStyle(false) })

	a.status = tview.NewTextView().SetDynamicColors(true).SetWrap(false)
	a.status.SetBackgroundColor(th.Bg)

	sep := tview.NewBox().SetBackgroundColor(th.Bg)
	sep.SetDrawFunc(func(sc tcell.Screen, x, y, w, h int) (int, int, int, int) {
		st := style(th.Border, th.Bg)
		sc.SetContent(x-1, y, '╟', nil, st)
		for i := 0; i < w; i++ {
			sc.SetContent(x+i, y, '─', nil, st)
		}
		sc.SetContent(x+w, y, '╢', nil, st)
		return x, y, w, h
	})

	a.left = tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(a.table, 0, 1, true).
		AddItem(sep, 1, 0, false).
		AddItem(a.status, 2, 0, false)
	a.left.SetBorder(true).SetBorderColor(th.Border).SetBackgroundColor(th.Bg)
	a.left.SetDrawFunc(titleDraw(func() (string, tcell.Style) {
		return a.panelTitle(), a.titleStyle(a.table.HasFocus())
	}))

	a.preview = tview.NewTextView().SetDynamicColors(true).SetWrap(true).SetWordWrap(true).SetScrollable(true)
	a.preview.SetBorder(true).SetBorderColor(th.Border).SetBackgroundColor(th.Bg)
	a.preview.SetTextColor(th.Fg)
	a.preview.SetDrawFunc(titleDraw(func() (string, tcell.Style) {
		return T("preview"), a.titleStyle(a.preview.HasFocus())
	}))
	a.preview.SetInputCapture(a.previewKeys)

	a.input = tview.NewInputField().SetLabel(" " + T("mi.search") + ": ").
		SetText(a.filter).
		SetLabelColor(th.KeyLblFg).SetFieldBackgroundColor(th.KeyLblBg).SetFieldTextColor(th.KeyLblFg)
	a.input.SetBackgroundColor(th.KeyLblBg)
	a.input.SetChangedFunc(func(t string) {
		a.filter = strings.TrimSpace(t)
		a.refresh("")
	})
	a.input.SetDoneFunc(func(k tcell.Key) {
		if k == tcell.KeyEsc {
			a.endSearch()
			return
		}
		a.app.SetFocus(a.table) // Enter keeps the filter
	})

	a.menubar = tview.NewBox()
	a.menubar.SetDrawFunc(a.drawMenubar)
	a.keybar = tview.NewBox()
	a.keybar.SetDrawFunc(a.drawKeybar)

	a.body = tview.NewFlex().AddItem(a.left, 0, 1, true).AddItem(a.preview, 0, 1, false)
	if a.zoomed {
		a.body.ResizeItem(a.left, 0, 0)
	}
	a.mainBox = tview.NewFlex().SetDirection(tview.FlexRow)
	a.pages = tview.NewPages().AddPage("main", a.mainBox, true, true)
	a.app.SetRoot(a.pages, true)
	a.layout()
	a.refresh(selectKey)
	if a.zoomed {
		a.app.SetFocus(a.preview)
	} else {
		a.app.SetFocus(a.table)
	}
}

// layout arranges menu bar, panels, search line and key bar.
func (a *App) layout() {
	a.mainBox.Clear()
	if a.cfg.MenuBar || a.menuOpen >= 0 {
		a.mainBox.AddItem(a.menubar, 1, 0, false)
	}
	a.mainBox.AddItem(a.body, 0, 1, true)
	if a.searching {
		a.mainBox.AddItem(a.input, 1, 0, false)
	}
	a.mainBox.AddItem(a.keybar, 1, 0, false)
}

func (a *App) focusStyle(focused bool) {
	if focused {
		a.table.SetSelectedStyle(style(a.th.CurFg, a.th.CurBg))
	} else {
		a.table.SetSelectedStyle(style(a.th.Fg, a.th.Bg).Underline(true))
	}
}

func (a *App) panelTitle() string {
	title := tildify(a.dir)
	if a.filter != "" {
		title += "  /" + a.filter + "  " + Tf("found", a.countSessions())
	}
	return title
}

// titleDraw draws a centered title over a bordered box's top line; the
// active panel's title is highlighted, as in NC. (tview's own titles show a
// stray "…" when the title holds color tags or accented letters.)
// padX/padY are the inner padding (the returned rect replaces tview's).
func titleDraw(get func() (string, tcell.Style), pad ...int) func(tcell.Screen, int, int, int, int) (int, int, int, int) {
	px, py := 0, 0
	if len(pad) == 2 {
		px, py = pad[0], pad[1]
	}
	return func(sc tcell.Screen, x, y, w, h int) (int, int, int, int) {
		text, st := get()
		r := []rune(" " + text + " ")
		if len(r) > w-2 {
			r = append(r[:max(w-3, 0)], '…')
		}
		start := x + (w-len(r))/2
		for i, c := range r {
			sc.SetContent(start+i, y, c, nil, st)
		}
		return x + 1 + px, y + 1 + py, max(w-2-2*px, 0), max(h-2-2*py, 0)
	}
}

func (a *App) titleStyle(active bool) tcell.Style {
	if active {
		return style(a.th.CurFg, a.th.CurBg)
	}
	return style(a.th.Title, a.th.Bg)
}

func (a *App) countSessions() int {
	n := 0
	for _, e := range a.entries {
		if e.kind == kSession {
			n++
		}
	}
	return n
}

// tag is a color's name for tview's [fg:bg] style tags.
func tag(c tcell.Color) string {
	return c.String() // a name, "default" or #rrggbb
}

// ---------------------------------------------------------------- panel

func (a *App) flat() bool { return a.cfg.View == "flat" || a.filter != "" }

func (a *App) buildEntries() []entry {
	var out []entry
	var sess []entry
	if a.flat() {
		q := strings.ToLower(a.filter)
		for _, s := range a.sessions {
			if !session.Under(s.Cwd, a.dir) {
				continue
			}
			if q != "" {
				hay := strings.ToLower(s.Title + "\n" + s.FirstPrompt + "\n" + s.LastPrompt + "\n" + s.Cwd + "\n" + s.ID)
				if !strings.Contains(hay, q) {
					continue
				}
			}
			sess = append(sess, entry{kind: kSession, s: s})
		}
		if a.dir != "/" && a.filter == "" {
			out = append(out, entry{kind: kUp, name: "..", path: filepath.Dir(a.dir)})
		}
		a.sortSessions(sess)
		return append(out, sess...)
	}
	if a.dir != "/" {
		out = append(out, entry{kind: kUp, name: "..", path: filepath.Dir(a.dir)})
	}
	dirs := map[string]int{}
	for _, s := range a.sessions {
		switch {
		case s.Cwd == a.dir:
			sess = append(sess, entry{kind: kSession, s: s})
		case session.Under(s.Cwd, a.dir):
			rel := strings.TrimPrefix(strings.TrimPrefix(s.Cwd, a.dir), "/")
			dirs[strings.SplitN(rel, "/", 2)[0]]++
		}
	}
	for _, d := range a.anchors {
		if d != a.dir && session.Under(d, a.dir) {
			rel := strings.TrimPrefix(strings.TrimPrefix(d, a.dir), "/")
			dirs[strings.SplitN(rel, "/", 2)[0]] += 0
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
	a.sortSessions(sess)
	return append(out, sess...)
}

func (a *App) sortSessions(es []entry) {
	less := map[string]func(x, y *session.Session) bool{
		"name": func(x, y *session.Session) bool {
			return strings.ToLower(x.DisplayTitle()) < strings.ToLower(y.DisplayTitle())
		},
		"turns": func(x, y *session.Session) bool { return x.Turns > y.Turns },
		"size":  func(x, y *session.Session) bool { return x.Size > y.Size },
	}[a.cfg.Sort]
	if less == nil {
		less = func(x, y *session.Session) bool { return x.ModTime.After(y.ModTime) }
	}
	sort.SliceStable(es, func(i, j int) bool { return less(es[i].s, es[j].s) })
}

// refresh rebuilds the panel; selectKey (dir path or session id) is
// selected if present, otherwise the first session or the top.
func (a *App) refresh(selectKey string) {
	th := a.th
	a.entries = a.buildEntries()
	a.table.Clear()

	cols := []struct {
		key, sort string
		align     int
	}{{"col.name", "name", tview.AlignCenter}}
	if a.flat() {
		cols = append(cols, struct {
			key, sort string
			align     int
		}{"col.dir", "", tview.AlignCenter})
	}
	cols = append(cols, []struct {
		key, sort string
		align     int
	}{{"col.turns", "turns", tview.AlignCenter}, {"col.size", "size", tview.AlignCenter}, {"col.date", "date", tview.AlignCenter}}...)
	for i, c := range cols {
		text := ""
		if c.key != "" {
			text = T(c.key)
			if c.sort == a.cfg.Sort || (c.sort == "date" && a.cfg.Sort == "") {
				text += "↓"
				if c.sort == "name" {
					text = T(c.key) + "↑"
				}
			}
		}
		hc := tview.NewTableCell(text).SetAlign(c.align).SetSelectable(false).
			SetTextColor(th.Header).SetBackgroundColor(th.Bg)
		if i == 0 {
			hc.SetMaxWidth(8).SetExpansion(1) // the name column takes what is left
		}
		a.table.SetCell(0, i, hc)
	}

	cell := func(text string, fg tcell.Color, align int) *tview.TableCell {
		return tview.NewTableCell(tview.Escape(text)).SetTextColor(fg).SetBackgroundColor(th.Bg).SetAlign(align)
	}
	sel := -1
	for i, e := range a.entries {
		row := i + 1
		var c []*tview.TableCell
		switch e.kind {
		case kUp:
			c = []*tview.TableCell{cell(" ..", th.Dir, 0)}
			if a.flat() {
				c = append(c, cell("", th.Fg, 0))
			}
			c = append(c, cell("", th.Fg, 0), cell(T("updir"), th.Dir, tview.AlignCenter), cell("", th.Fg, 0))
		case kDir:
			c = []*tview.TableCell{cell(" /"+e.name, th.Dir, 0)}
			c = append(c, cell(fmt.Sprint(e.count), th.Dim, tview.AlignRight),
				cell(T("subdir"), th.Dir, tview.AlignCenter), cell("", th.Fg, 0))
		case kSession:
			s := e.s
			name := cell(" "+s.DisplayTitle(), th.Fg, 0)
			if _, ok := a.running[s.ID]; ok {
				name.SetText(fmt.Sprintf("[%s]*[-]%s", tag(th.Running), tview.Escape(s.DisplayTitle())))
			}
			c = []*tview.TableCell{name}
			if a.flat() {
				rel, _ := filepath.Rel(a.dir, s.Cwd)
				c = append(c, cell(rel, th.Dim, 0).SetMaxWidth(18))
			}
			c = append(c, cell(fmt.Sprint(s.Turns), th.Fg, tview.AlignRight),
				cell(humanSize(s.Size), th.Fg, tview.AlignRight),
				cell(a.fmtTime(s.ModTime), th.Fg, tview.AlignRight))
		}
		c[0].SetMaxWidth(8).SetExpansion(1)
		for j, x := range c {
			a.table.SetCell(row, j, x)
		}
		if sel < 0 && selectKey != "" && e.key() == selectKey {
			sel = row
		}
	}
	if sel < 0 {
		sel = 1
		if selectKey == "" {
			for i, e := range a.entries {
				if e.kind == kSession {
					sel = i + 1
					break
				}
			}
		}
	}
	if len(a.entries) > 0 {
		a.table.Select(sel, 0)
	}
	a.table.ScrollToBeginning()
	a.table.Select(sel, 0)
	a.onSelect()
}

func (a *App) current() *entry {
	r, _ := a.table.GetSelection()
	if r < 1 || r > len(a.entries) {
		return nil
	}
	return &a.entries[r-1]
}

func (a *App) currentKey() string {
	if e := a.current(); e != nil {
		return e.key()
	}
	return ""
}

func (a *App) onSelect() {
	a.updateStatus()
	a.showPreview()
}

// updateStatus fills the mini status under the panel (NC style).
func (a *App) updateStatus() {
	e := a.current()
	th := a.th
	if e == nil {
		a.status.SetText("")
		return
	}
	switch e.kind {
	case kUp, kDir:
		a.status.SetText(fmt.Sprintf("[%s]%s[-]\n[%s]%s[-]", tag(th.Dir), tview.Escape(tildify(e.path)),
			tag(th.Dim), Tf("n_sessions", a.countUnder(e.path))))
	case kSession:
		s := e.s
		info := s.ID
		if s.Branch != "" {
			info += " · " + s.Branch
		}
		info += " · " + tildify(s.Cwd)
		a.status.SetText(fmt.Sprintf("[%s]%s[-]\n[%s]%s[-]", tag(th.Title), tview.Escape(s.DisplayTitle()),
			tag(th.Dim), tview.Escape(info)))
	}
}

func (a *App) countUnder(dir string) int {
	n := 0
	for _, s := range a.sessions {
		if session.Under(s.Cwd, dir) {
			n++
		}
	}
	return n
}

func (a *App) fmtTime(t time.Time) string {
	switch a.cfg.DateFormat {
	case "iso":
		return t.Format("2006-01-02 15:04")
	case "relative":
		d := time.Since(t)
		switch {
		case d < time.Minute:
			return T("rel.now")
		case d < time.Hour:
			return Tf("rel.m", int(d.Minutes()))
		case d < 48*time.Hour:
			return Tf("rel.h", int(d.Hours()))
		}
		return Tf("rel.d", int(d.Hours()/24))
	}
	if t.Year() == time.Now().Year() {
		return t.Format("01-02 15:04")
	}
	return t.Format("2006-01-02")
}

// ---------------------------------------------------------------- preview

func (a *App) showPreview() {
	th := a.th
	e := a.current()
	a.preview.Clear()
	if e == nil {
		a.preview.SetText(fmt.Sprintf("[%s]%s[-]", tag(th.Dim), T("empty")))
		return
	}
	var b strings.Builder
	if e.kind != kSession {
		fmt.Fprintf(&b, "[%s::b]%s[-::-]\n\n", tag(th.Dir), tview.Escape(tildify(e.path)))
		n := 0
		for _, s := range a.sessions {
			if session.Under(s.Cwd, e.path) {
				if n < 20 {
					fmt.Fprintf(&b, "[%s]%s[-] %s\n", tag(th.Dim), a.fmtTime(s.ModTime), tview.Escape(s.DisplayTitle()))
				}
				n++
			}
		}
		fmt.Fprintf(&b, "\n[%s]%s[-]", tag(th.Dim), Tf("n_sessions", n))
		a.preview.SetText(b.String()).ScrollToBeginning()
		return
	}
	s := e.s
	fmt.Fprintf(&b, "[%s::b]%s[-::-]\n", tag(th.Title), tview.Escape(s.DisplayTitle()))
	fmt.Fprintf(&b, "[%s]%s · %s · %d %s", tag(th.Dim), s.ModTime.Format("2006-01-02 15:04"),
		humanSize(s.Size), s.Turns, strings.ToLower(T("col.turns")))
	if s.Branch != "" {
		fmt.Fprintf(&b, " · %s", tview.Escape(s.Branch))
	}
	fmt.Fprintf(&b, "\n%s\n%s[-]\n", tview.Escape(tildify(s.Cwd)), s.ID)
	if pid, ok := a.running[s.ID]; ok {
		fmt.Fprintf(&b, "[%s::b]%s[-::-]\n", tag(th.Running), Tf("running_now", pid))
	}
	if _, err := os.Stat(s.Cwd); err != nil {
		fmt.Fprintf(&b, "[%s::b]%s[-::-]\n", tag(th.Running), T("dir_missing"))
	}
	fmt.Fprintf(&b, "[%s]%s[-]\n", tag(th.Border), strings.Repeat("─", 40))

	c, ok := a.cache[s.Path]
	if !ok || !c.mod.Equal(s.ModTime) || c.tools != a.cfg.ShowTools {
		c = previewCache{mod: s.ModTime, tools: a.cfg.ShowTools, msgs: session.LoadMessages(s.Path, 5000, a.cfg.ShowTools)}
		a.cache[s.Path] = c
	}
	for _, m := range c.msgs {
		text := tview.Escape(truncate(m.Text, 3000))
		if m.User {
			fmt.Fprintf(&b, "\n[%s::b]> [-::-][%s]%s[-]\n", tag(th.User), tag(th.User), text)
		} else {
			fmt.Fprintf(&b, "\n%s\n", text)
		}
	}
	a.preview.SetText(b.String())
	if a.cfg.PreviewAt == "bottom" {
		a.preview.ScrollToEnd()
	} else {
		a.preview.ScrollToBeginning()
	}
}

// scrollPreview scrolls the preview from the panel (Shift+PgUp etc.).
func (a *App) scrollPreview(k tcell.Key) {
	_, _, _, h := a.preview.GetInnerRect()
	row, _ := a.preview.GetScrollOffset()
	switch k {
	case tcell.KeyPgUp:
		row -= h
	case tcell.KeyPgDn:
		row += h
	case tcell.KeyUp:
		row--
	case tcell.KeyDown:
		row++
	case tcell.KeyHome:
		a.preview.ScrollToBeginning()
		return
	case tcell.KeyEnd:
		a.preview.ScrollToEnd()
		return
	}
	if row < 0 {
		row = 0
	}
	a.preview.ScrollTo(row, 0)
}

// ---------------------------------------------------------------- bars

func (a *App) drawKeybar(sc tcell.Screen, x, y, w, h int) (int, int, int, int) {
	view := "k.flat"
	if a.cfg.View == "flat" {
		view = "k.tree"
	}
	labels := []string{T("k.help"), T(view), T("k.preview"), T("k.sort"), T("k.fork"), T("k.rename"), T("k.search"),
		T("k.delete"), T("k.menu"), T("k.quit")}
	if !a.onSession() { // F5 fork, F6 rename, F8 delete
		labels[4], labels[5], labels[7] = "", "", ""
	}
	th := a.th
	slot := w / 10
	for i, l := range labels {
		sx := x + i*slot
		sw := slot
		if i == 9 {
			sw = w - 9*slot
		}
		num := fmt.Sprint(i + 1)
		for j, r := range num {
			sc.SetContent(sx+j, y, r, nil, style(th.KeyNumFg, th.KeyNumBg))
		}
		lw := sw - len(num)
		lr := []rune(l)
		for j := 0; j < lw; j++ {
			r := ' '
			if j < len(lr) && j < lw-1 {
				r = lr[j]
			}
			sc.SetContent(sx+len(num)+j, y, r, nil, style(th.KeyLblFg, th.KeyLblBg))
		}
	}
	return x, y, w, h
}

func (a *App) drawMenubar(sc tcell.Screen, x, y, w, h int) (int, int, int, int) {
	th := a.th
	for i := 0; i < w; i++ {
		sc.SetContent(x+i, y, ' ', nil, style(th.MenuFg, th.MenuBg))
	}
	pos := x + 2
	for i, m := range a.menus() {
		st := style(th.MenuFg, th.MenuBg)
		if i == a.menuOpen {
			st = style(th.MenuSelFg, th.MenuSelBg)
		}
		label := "  " + m.title + "  "
		for j, r := range []rune(label) {
			sc.SetContent(pos+j, y, r, nil, st)
		}
		pos += len([]rune(label))
	}
	if a.cfg.Clock {
		clk := time.Now().Format("15:04") + " "
		for j, r := range clk {
			sc.SetContent(x+w-len(clk)+j, y, r, nil, style(th.MenuFg, th.MenuBg))
		}
	}
	return x, y, w, h
}

// menuX is the screen column where menu i's title starts.
func (a *App) menuX(i int) int {
	pos := 2
	for j, m := range a.menus() {
		if j == i {
			return pos
		}
		pos += len([]rune(m.title)) + 4
	}
	return pos
}

// ---------------------------------------------------------------- keys

func (a *App) globalKeys(ev *tcell.EventKey) *tcell.EventKey {
	if a.modal || a.menuOpen >= 0 {
		return ev
	}
	ev = a.fkeyAlias(ev)
	switch ev.Key() {
	case tcell.KeyF1:
		a.showHelp()
		return nil
	case tcell.KeyF9:
		a.openMenu(0)
		return nil
	case tcell.KeyF10:
		a.app.Stop()
		return nil
	}
	return ev
}

// fkeyAlias turns Esc+digit (and Alt+digit) into F1..F10, as in mc: on macOS
// the function keys are often taken by the system (brightness, volume).
func (a *App) fkeyAlias(ev *tcell.EventKey) *tcell.EventKey {
	if ev.Key() == tcell.KeyEsc {
		a.escAt = time.Now()
		return ev
	}
	if ev.Key() != tcell.KeyRune || ev.Rune() < '0' || ev.Rune() > '9' || a.app.GetFocus() == a.input {
		return ev
	}
	alt := ev.Modifiers()&tcell.ModAlt != 0
	if !alt && time.Since(a.escAt) > 1500*time.Millisecond {
		return ev
	}
	a.escAt = time.Time{}
	n := int(ev.Rune() - '0')
	if n == 0 {
		n = 10
	}
	return tcell.NewEventKey(tcell.KeyF1+tcell.Key(n-1), 0, tcell.ModNone)
}

func (a *App) panelKeys(ev *tcell.EventKey) *tcell.EventKey {
	if ev.Modifiers()&tcell.ModShift != 0 {
		switch ev.Key() {
		case tcell.KeyPgUp, tcell.KeyPgDn, tcell.KeyHome, tcell.KeyEnd, tcell.KeyUp, tcell.KeyDown:
			a.scrollPreview(ev.Key())
			return nil
		}
	}
	switch ev.Key() {
	case tcell.KeyEnter, tcell.KeyRight:
		a.openCurrent(false)
	case tcell.KeyLeft, tcell.KeyBackspace, tcell.KeyBackspace2:
		a.goUp()
	case tcell.KeyTab:
		a.app.SetFocus(a.preview)
	case tcell.KeyF2:
		a.toggleView()
	case tcell.KeyF3:
		a.toggleZoom()
	case tcell.KeyF5:
		a.openCurrent(true)
	case tcell.KeyF4:
		a.cycleSort()
	case tcell.KeyF6:
		a.renameCurrent()
	case tcell.KeyF7:
		a.startSearch()
	case tcell.KeyF8, tcell.KeyDelete:
		a.deleteCurrent()
	case tcell.KeyEsc:
		if a.filter != "" {
			a.endSearch()
		}
	case tcell.KeyCtrlR:
		a.rescan()
	case tcell.KeyInsert:
		a.newSession()
	case tcell.KeyRune:
		switch ev.Rune() {
		case 'q':
			a.app.Stop()
		case '/':
			a.startSearch()
		case 'r':
			a.rescan()
		case 'h':
			a.goUp()
		case 'l':
			a.openCurrent(false)
		case 'n':
			a.newSession()
		default:
			return ev
		}
	default:
		return ev
	}
	return nil
}

func (a *App) previewKeys(ev *tcell.EventKey) *tcell.EventKey {
	switch ev.Key() {
	case tcell.KeyTab, tcell.KeyEsc:
		if a.zoomed {
			a.toggleZoom()
		} else {
			a.app.SetFocus(a.table)
		}
		return nil
	case tcell.KeyF3:
		a.toggleZoom()
		return nil
	case tcell.KeyEnter:
		a.openCurrent(false)
		return nil
	case tcell.KeyF5:
		a.openCurrent(true)
		return nil
	}
	if ev.Key() == tcell.KeyRune && ev.Rune() == 'q' {
		a.app.Stop()
		return nil
	}
	return ev
}

// ---------------------------------------------------------------- actions

func (a *App) startSearch() {
	a.searching = true
	a.layout()
	a.app.SetFocus(a.input)
}

func (a *App) endSearch() {
	a.searching = false
	a.filter = ""
	a.input.SetText("")
	a.layout()
	a.app.SetFocus(a.table)
	a.refresh("")
}

func (a *App) toggleView() {
	if a.cfg.View == "flat" {
		a.cfg.View = "tree"
	} else {
		a.cfg.View = "flat"
	}
	a.cfg.Save(a.cfgPath)
	a.refresh(a.currentKey())
}

func (a *App) setSort(s string) {
	a.cfg.Sort = s
	a.cfg.Save(a.cfgPath)
	a.refresh(a.currentKey())
}

func (a *App) cycleSort() {
	order := []string{"date", "name", "turns", "size"}
	next := "date"
	for i, s := range order {
		if s == a.cfg.Sort {
			next = order[(i+1)%len(order)]
		}
	}
	a.setSort(next)
}

func (a *App) toggleZoom() {
	a.zoomed = !a.zoomed
	if a.zoomed {
		a.body.ResizeItem(a.left, 0, 0)
		a.app.SetFocus(a.preview)
	} else {
		a.body.ResizeItem(a.left, 0, 1)
		a.app.SetFocus(a.table)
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

func (a *App) chdir(d string) {
	a.dir = filepath.Clean(d)
	a.refresh("")
}

func (a *App) rescan() {
	key := a.currentKey()
	a.reload()
	a.refresh(key)
}

// onSession reports whether a session is selected: fork, rename and delete
// apply only to sessions.
func (a *App) onSession() bool {
	e := a.current()
	return e != nil && e.kind == kSession
}

func (a *App) openCurrent(fork bool) {
	e := a.current()
	if e == nil || (fork && e.kind != kSession) {
		return
	}
	switch e.kind {
	case kUp:
		a.goUp()
	case kDir:
		a.chdir(e.path)
	case kSession:
		a.resume(e.s, fork)
	}
}

func (a *App) resume(s *session.Session, fork bool) {
	if _, err := os.Stat(s.Cwd); err != nil {
		a.message(Tf("dir_gone", s.Cwd), true)
		return
	}
	if pid, ok := a.running[s.ID]; ok && !fork && a.cfg.ConfirmRunning {
		a.confirm(Tf("running_q", pid), []string{T("btn.fork"), T("btn.resume"), T("cancel")}, false,
			func(i int) {
				switch i {
				case 0:
					a.launch(s, true)
				case 1:
					a.launch(s, false)
				}
			})
		return
	}
	a.launch(s, fork)
}

// launch runs claude in the session's directory with the TUI suspended,
// then comes back to the browser.
func (a *App) launch(s *session.Session, fork bool) {
	args := []string{"--resume", s.ID}
	if fork {
		args = append(args, "--fork-session")
	}
	err := a.runClaude(s.Cwd, args)
	a.reload()
	if fork {
		a.refresh("")
	} else {
		a.refresh(s.ID)
	}
	a.claudeError(err)
}

// runClaude runs claude in dir with the TUI suspended and returns when it exits.
func (a *App) runClaude(dir string, args []string) error {
	args = append(args, strings.Fields(a.cfg.ExtraArgs)...)
	var runErr error
	a.app.Suspend(func() {
		fmt.Printf("coco: cd %s && claude %s\n", dir, strings.Join(args, " "))
		// Catch SIGINT/SIGQUIT so a Ctrl-C meant for claude cannot kill the
		// browser; catching (unlike ignoring) is not inherited by claude.
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt, syscall.SIGQUIT)
		cmd := exec.Command(a.claude, args...)
		cmd.Dir = dir
		cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
		runErr = cmd.Run()
		signal.Stop(sig)
	})
	return runErr
}

// claudeError reports a claude that could not start (its own exit codes are not errors here).
func (a *App) claudeError(err error) {
	if err == nil {
		return
	}
	if _, ok := err.(*exec.ExitError); !ok {
		a.message(Tf("claude_fail", err.Error()), true)
	}
}

// newDir is the directory a new session is offered in: the selected
// directory, the selected session's directory, or the current one.
func (a *App) newDir() string {
	if e := a.current(); e != nil {
		switch e.kind {
		case kDir:
			return e.path
		case kSession:
			return e.s.Cwd
		}
	}
	return a.dir
}

// newSession asks for a directory and starts a new claude session in it.
func (a *App) newSession() {
	th := a.th
	f := tview.NewForm().SetItemPadding(0)
	f.SetBackgroundColor(th.DlgBg)
	f.SetLabelColor(th.DlgFg).SetFieldBackgroundColor(th.FieldBg).SetFieldTextColor(th.FieldFg).
		SetButtonBackgroundColor(th.FieldBg).SetButtonTextColor(th.FieldFg)
	f.SetBorder(true).SetBorderColor(th.DlgFg)
	f.SetDrawFunc(titleDraw(func() (string, tcell.Style) { return strings.TrimSpace(T("new.title")), style(th.DlgFg, th.DlgBg) }, 2, 1))
	in := tview.NewInputField().SetLabel(T("new.label")).SetText(tildify(a.newDir())).SetFieldWidth(56)
	f.AddFormItem(in)
	var closeFn func()
	start := func() {
		d := expandHome(strings.TrimSpace(in.GetText()))
		if d == "" {
			return
		}
		d, _ = filepath.Abs(d)
		closeFn() // first: a message would replace the dialog page
		if st, err := os.Stat(d); err != nil || !st.IsDir() {
			a.message(Tf("new_nodir", d), true)
			return
		}
		err := a.runClaude(d, nil)
		a.anchor(d)
		a.reload()
		// Show the directory with its newest session (the one just made).
		a.dir = d
		key := ""
		for _, s := range a.sessions { // newest first
			if s.Cwd == d {
				key = s.ID
				break
			}
		}
		a.refresh(key)
		a.claudeError(err)
	}
	// Enter is caught before the input field: see renameCurrent.
	f.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		if ev.Key() == tcell.KeyEnter && in.HasFocus() {
			start()
			return nil
		}
		return ev
	})
	f.AddButton(T("new.start"), start)
	f.AddButton(T("cancel"), func() { closeFn() })
	f.SetCancelFunc(func() { closeFn() })
	f.SetButtonsAlign(tview.AlignCenter)
	closeFn = a.openDialog(center(f, 72, 7), f)
}

// renameCurrent sets the selected session's title (as /rename in claude).
func (a *App) renameCurrent() {
	e := a.current()
	if e == nil || e.kind != kSession {
		return
	}
	s := e.s
	if _, ok := a.running[s.ID]; ok {
		a.message(T("ren_running"), true)
		return
	}
	th := a.th
	cur := s.Title
	if cur == "" {
		cur = s.DisplayTitle()
	}
	f := tview.NewForm().SetItemPadding(0)
	f.SetBackgroundColor(th.DlgBg)
	f.SetLabelColor(th.DlgFg).SetFieldBackgroundColor(th.FieldBg).SetFieldTextColor(th.FieldFg).
		SetButtonBackgroundColor(th.FieldBg).SetButtonTextColor(th.FieldFg)
	f.SetBorder(true).SetBorderColor(th.DlgFg)
	f.SetDrawFunc(titleDraw(func() (string, tcell.Style) { return strings.TrimSpace(T("ren.title")), style(th.DlgFg, th.DlgBg) }, 2, 1))
	in := tview.NewInputField().SetLabel(T("ren.label")).SetText(cur).SetFieldWidth(56)
	f.AddFormItem(in)
	var closeFn func()
	save := func() {
		t := strings.TrimSpace(in.GetText())
		closeFn()
		if t == "" || t == s.Title {
			return
		}
		if err := session.Rename(s, t); err != nil {
			a.message(Tf("ren_fail", err.Error()), true)
			return
		}
		s.Title = t
		a.refresh(s.ID)
	}
	// Enter is caught before the input field sees it: otherwise the form's
	// own handler, run after save closed the dialog, moves the focus to the
	// (removed) Save button and the panel stops getting keys.
	f.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		if ev.Key() == tcell.KeyEnter && in.HasFocus() {
			save()
			return nil
		}
		return ev
	})
	f.AddButton(T("save"), save)
	f.AddButton(T("cancel"), func() { closeFn() })
	f.SetCancelFunc(func() { closeFn() })
	f.SetButtonsAlign(tview.AlignCenter)
	closeFn = a.openDialog(center(f, 72, 7), f)
}

func (a *App) trashDir() string { return filepath.Join(config.DataDir(), "trash") }

func (a *App) deleteCurrent() {
	e := a.current()
	if e == nil || e.kind != kSession {
		return
	}
	s := e.s
	if _, ok := a.running[s.ID]; ok {
		a.message(T("del_running"), true)
		return
	}
	a.confirm(Tf("del_q", s.DisplayTitle(), tildify(a.trashDir())), []string{T("delete"), T("cancel")}, true,
		func(i int) {
			if i != 0 {
				return
			}
			if err := trashSession(s, a.trashDir()); err != nil {
				a.message(Tf("del_fail", err.Error()), true)
				return
			}
			r, _ := a.table.GetSelection()
			a.reload()
			a.refresh("")
			if r < a.table.GetRowCount() {
				a.table.Select(r, 0)
			} else if a.table.GetRowCount() > 1 {
				a.table.Select(a.table.GetRowCount()-1, 0)
			}
		})
}

// trashSession moves the transcript, and the session's side folder
// (subagents, tool results) if there is one, into the trash.
func trashSession(s *session.Session, trash string) error {
	dst := filepath.Join(trash, filepath.Base(filepath.Dir(s.Path)))
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	if err := os.Rename(s.Path, filepath.Join(dst, filepath.Base(s.Path))); err != nil {
		return err
	}
	side := strings.TrimSuffix(s.Path, ".jsonl")
	if st, err := os.Stat(side); err == nil && st.IsDir() {
		return os.Rename(side, filepath.Join(dst, filepath.Base(side)))
	}
	return nil
}

// ---------------------------------------------------------------- helpers

func humanSize(n int64) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1fM", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%dK", n>>10)
	}
	return fmt.Sprintf("%dB", n)
}

func truncate(s string, max int) string {
	if r := []rune(s); len(r) > max {
		return string(r[:max]) + " …"
	}
	return s
}

// expandHome turns a leading ~ into the home directory.
func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return h + p[1:]
		}
	}
	return p
}

func tildify(p string) string {
	if h, err := os.UserHomeDir(); err == nil && h != "/" && session.Under(p, h) {
		return "~" + strings.TrimPrefix(p, h)
	}
	return p
}
