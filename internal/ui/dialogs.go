// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Tihanyi Tibor

package ui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// center places p in the middle of the screen with the given size.
func center(p tview.Primitive, w, h int) tview.Primitive {
	return tview.NewFlex().
		AddItem(nil, 0, 1, false).
		AddItem(tview.NewFlex().SetDirection(tview.FlexRow).
			AddItem(nil, 0, 1, false).
			AddItem(p, h, 0, true).
			AddItem(nil, 0, 1, false), w, 0, true).
		AddItem(nil, 0, 1, false)
}

// openDialog shows p over everything; closeDialog restores the focus.
func (a *App) openDialog(p tview.Primitive, focus tview.Primitive) func() {
	prev := a.app.GetFocus()
	a.modal = true
	a.pages.AddPage("dialog", p, true, true)
	a.app.SetFocus(focus)
	return func() {
		a.pages.RemovePage("dialog")
		a.modal = false
		a.app.SetFocus(prev)
	}
}

// confirm asks a question; danger shows it white on red, as NC did.
func (a *App) confirm(text string, buttons []string, danger bool, done func(i int)) {
	th := a.th
	bg, fg := th.DlgBg, th.DlgFg
	if danger {
		bg, fg = th.ErrBg, th.ErrFg
	}
	m := tview.NewModal().SetText(text).AddButtons(buttons).
		SetBackgroundColor(bg).SetTextColor(fg).
		SetButtonStyle(style(th.FieldFg, th.FieldBg)).
		SetButtonActivatedStyle(style(th.MenuSelFg, th.MenuSelBg))
	var closeFn func()
	m.SetDoneFunc(func(i int, _ string) {
		closeFn()
		done(i)
	})
	closeFn = a.openDialog(m, m)
}

func (a *App) message(text string, danger bool) {
	a.confirm(text, []string{T("ok")}, danger, func(int) {})
}

// textDialog shows scrollable text; Esc, Enter, F1 or q closes it.
func (a *App) textDialog(title, text string, w, h int) {
	th := a.th
	tv := tview.NewTextView().SetDynamicColors(true).SetScrollable(true).SetWrap(true).SetText(text)
	tv.SetTextColor(th.DlgFg).SetBackgroundColor(th.DlgBg)
	tv.SetBorder(true).SetBorderColor(th.DlgFg)
	tv.SetDrawFunc(titleDraw(func() (string, tcell.Style) { return strings.TrimSpace(title), style(th.DlgFg, th.DlgBg) }, 1, 0))
	var closeFn func()
	tv.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		switch ev.Key() {
		case tcell.KeyEsc, tcell.KeyEnter, tcell.KeyF1, tcell.KeyF10:
			closeFn()
			return nil
		}
		if ev.Key() == tcell.KeyRune && ev.Rune() == 'q' {
			closeFn()
			return nil
		}
		return ev
	})
	closeFn = a.openDialog(center(tv, w, h), tv)
}

func (a *App) aboutText() string {
	return fmt.Sprintf(T("about.text"), Version, tildify(a.cfgPath), tildify(a.trashDir()),
		tildify(a.root)+"/projects")
}

func (a *App) showAbout() {
	a.textDialog(T("about.title"), a.aboutText(), 50, strings.Count(a.aboutText(), "\n")+3)
}

func (a *App) showHelp() {
	text := a.aboutText() + "\n\n" + T("help.text")
	_, _, _, sh := a.pages.GetRect()
	a.textDialog(T("help.title"), text, 72, min(strings.Count(text, "\n")+3, sh-2))
}

// showSettings edits a copy of the config; Save applies and stores it.
func (a *App) showSettings() {
	th := a.th
	c := *a.cfg
	f := tview.NewForm().SetItemPadding(0)
	f.SetBackgroundColor(th.DlgBg)
	f.SetLabelColor(th.DlgFg).SetFieldBackgroundColor(th.FieldBg).SetFieldTextColor(th.FieldFg).
		SetButtonBackgroundColor(th.FieldBg).SetButtonTextColor(th.FieldFg)
	f.SetBorder(true).SetBorderColor(th.DlgFg)
	f.SetDrawFunc(titleDraw(func() (string, tcell.Style) { return strings.TrimSpace(T("s.title")), style(th.DlgFg, th.DlgBg) }, 2, 1))

	choice := func(label string, keys []string, prefix string, cur *string) {
		opts := make([]string, len(keys))
		idx := 0
		for i, k := range keys {
			opts[i] = T(prefix + k)
			if k == *cur {
				idx = i
			}
		}
		f.AddDropDown(label, opts, idx, func(_ string, i int) {
			if i >= 0 {
				*cur = keys[i]
			}
		})
	}
	langs := []string{"English", "Magyar"}
	li := 0
	if c.Lang == "hu" {
		li = 1
	}
	f.AddDropDown(T("s.lang"), langs, li, func(_ string, i int) {
		c.Lang = []string{"en", "hu"}[max(i, 0)]
	})
	choice(T("s.theme"), themeNames, "theme.", &c.Theme)
	choice(T("s.view"), []string{"tree", "flat"}, "view.", &c.View)
	choice(T("s.sort"), []string{"date", "name", "turns", "size"}, "sort.", &c.Sort)
	choice(T("s.preview"), []string{"top", "bottom"}, "pv.", &c.PreviewAt)
	choice(T("s.date"), []string{"short", "iso", "relative"}, "date.", &c.DateFormat)
	choice(T("s.start"), []string{"current", "last", "home"}, "start.", &c.StartIn)
	f.AddCheckbox(T("s.tools"), c.ShowTools, func(v bool) { c.ShowTools = v })
	f.AddCheckbox(T("s.confirm"), c.ConfirmRunning, func(v bool) { c.ConfirmRunning = v })
	f.AddCheckbox(T("s.menubar"), c.MenuBar, func(v bool) { c.MenuBar = v })
	f.AddCheckbox(T("s.clock"), c.Clock, func(v bool) { c.Clock = v })
	f.AddInputField(T("s.extra"), c.ExtraArgs, 28, nil, func(v string) { c.ExtraArgs = v })

	for i := 0; i < f.GetFormItemCount(); i++ {
		if dd, ok := f.GetFormItem(i).(*tview.DropDown); ok {
			dd.SetListStyles(style(th.MenuFg, th.MenuBg), style(th.MenuSelFg, th.MenuSelBg))
		}
	}

	var closeFn func()
	f.AddButton(T("save"), func() {
		closeFn()
		*a.cfg = c
		a.applyConfig()
	})
	f.AddButton(T("cancel"), func() { closeFn() })
	f.SetCancelFunc(func() { closeFn() })
	f.SetButtonsAlign(tview.AlignCenter)
	closeFn = a.openDialog(center(f, 76, f.GetFormItemCount()+6), f)
}

// applyConfig stores the config and rebuilds the UI with it.
func (a *App) applyConfig() {
	if err := a.cfg.Save(a.cfgPath); err != nil {
		defer a.message(Tf("save_fail", err.Error()), true)
	}
	a.cache = map[string]previewCache{}
	a.build(a.currentKey())
}
