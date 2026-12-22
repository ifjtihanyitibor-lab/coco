package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

type menuItem struct {
	label, key string
	action     func()
}

type menu struct {
	title string
	items []menuItem
}

func (a *App) menus() []menu {
	radio := func(on bool, s string) string {
		if on {
			return "√ " + s
		}
		return "  " + s
	}
	plain := func(s string) string { return "  " + s }
	flat := a.cfg.View == "flat"
	sortIs := func(s string) bool { return a.cfg.Sort == s || (s == "date" && a.cfg.Sort == "") }
	return []menu{
		{T("menu.panel"), []menuItem{
			{radio(!flat, T("mi.tree")), "F2", func() {
				if flat {
					a.toggleView()
				}
			}},
			{radio(flat, T("mi.flat")), "F2", func() {
				if !flat {
					a.toggleView()
				}
			}},
			{radio(sortIs("date"), T("mi.sort.date")), "F6", func() { a.setSort("date") }},
			{radio(sortIs("name"), T("mi.sort.name")), "F6", func() { a.setSort("name") }},
			{radio(sortIs("turns"), T("mi.sort.turns")), "F6", func() { a.setSort("turns") }},
			{radio(sortIs("size"), T("mi.sort.size")), "F6", func() { a.setSort("size") }},
			{plain(T("mi.rescan")), "r", a.rescan},
			{plain(T("mi.home")), "", func() {
				h, _ := os.UserHomeDir()
				a.chdir(h)
			}},
			{plain(T("mi.root")), "", func() { a.chdir("/") }},
		}},
		{T("menu.session"), []menuItem{
			{plain(T("mi.resume")), "Enter", func() { a.openCurrent(false) }},
			{plain(T("mi.fork")), "F5", func() { a.openCurrent(true) }},
			{plain(T("mi.zoom")), "F3", a.toggleZoom},
			{plain(T("mi.search")), "F7", a.startSearch},
			{plain(T("mi.delete")), "F8", a.deleteCurrent},
			{plain(T("mi.quit")), "F10", a.app.Stop},
		}},
		{T("menu.options"), []menuItem{
			{plain(T("mi.settings")), "", a.showSettings},
			{plain(T("mi.lang")), "", func() {
				if a.cfg.Lang == "hu" {
					a.cfg.Lang = "en"
				} else {
					a.cfg.Lang = "hu"
				}
				a.applyConfig()
			}},
			{plain(T("mi.theme")), "", func() {
				next := themeNames[0]
				for i, n := range themeNames {
					if n == a.cfg.Theme {
						next = themeNames[(i+1)%len(themeNames)]
					}
				}
				a.cfg.Theme = next
				a.applyConfig()
			}},
		}},
		{T("menu.help"), []menuItem{
			{plain(T("mi.help")), "F1", a.showHelp},
			{plain(T("mi.about")), "", a.showAbout},
		}},
	}
}

// openMenu drops down menu i under its title in the menu bar.
func (a *App) openMenu(i int) {
	ms := a.menus()
	i = (i + len(ms)) % len(ms)
	a.pages.RemovePage("menu")
	a.menuOpen = i
	a.layout()
	th := a.th
	m := ms[i]

	lw, kw := 0, 0
	for _, it := range m.items {
		lw = max(lw, len([]rune(it.label)))
		kw = max(kw, len([]rune(it.key)))
	}
	list := tview.NewList().ShowSecondaryText(false).SetHighlightFullLine(true).SetWrapAround(true)
	// Full styles: setting only the text colors would keep tview's default
	// (panel) background behind the items.
	list.SetMainTextStyle(style(th.MenuFg, th.MenuBg)).SetSelectedStyle(style(th.MenuSelFg, th.MenuSelBg))
	list.SetBackgroundColor(th.MenuBg)
	list.SetBorder(true).SetBorderColor(th.MenuFg)
	for _, it := range m.items {
		text := it.label + strings.Repeat(" ", lw-len([]rune(it.label))+3) +
			fmt.Sprintf("%*s", kw, it.key) + " "
		action := it.action
		list.AddItem(tview.Escape(text), "", 0, func() {
			a.closeMenu()
			action()
		})
	}
	list.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		switch ev.Key() {
		case tcell.KeyLeft:
			a.openMenu(i - 1)
		case tcell.KeyRight:
			a.openMenu(i + 1)
		case tcell.KeyEsc, tcell.KeyF9:
			a.closeMenu()
		case tcell.KeyF10:
			a.app.Stop()
		default:
			return ev
		}
		return nil
	})

	w := lw + kw + 6
	h := len(m.items) + 2
	x := a.menuX(i)
	overlay := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(nil, 1, 0, false).
		AddItem(tview.NewFlex().
			AddItem(nil, x, 0, false).
			AddItem(list, w, 0, true).
			AddItem(nil, 0, 1, false), h, 0, true).
		AddItem(nil, 0, 1, false)
	a.pages.AddPage("menu", overlay, true, true)
	a.app.SetFocus(list)
}

func (a *App) closeMenu() {
	a.pages.RemovePage("menu")
	a.menuOpen = -1
	a.layout()
	if a.zoomed {
		a.app.SetFocus(a.preview)
	} else {
		a.app.SetFocus(a.table)
	}
}
