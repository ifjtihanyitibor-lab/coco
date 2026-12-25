// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Tihanyi Tibor

// Package i18n holds the English and Hungarian UI texts.
package i18n

import "fmt"

var lang = "en"

// SetLang selects the language of T: "en" or "hu".
func SetLang(l string) { lang = l }

// T returns the text for key in the current language (English as fallback).
func T(key string) string {
	if m, ok := texts[key]; ok {
		if lang == "hu" && m[1] != "" {
			return m[1]
		}
		return m[0]
	}
	return key
}

func Tf(key string, args ...any) string { return fmt.Sprintf(T(key), args...) }

var texts = map[string][2]string{
	// menu bar
	"menu.panel":   {"Panel", "Panel"},
	"menu.session": {"Session", "Session"},
	"menu.options": {"Options", "Beállítások"},
	"menu.help":    {"Help", "Súgó"},

	// menu items
	"mi.tree":       {"Tree view", "Fa nézet"},
	"mi.flat":       {"Flat list", "Lapos lista"},
	"mi.sort.date":  {"Sort by date", "Rendezés: dátum"},
	"mi.sort.name":  {"Sort by name", "Rendezés: név"},
	"mi.sort.turns": {"Sort by turns", "Rendezés: körök"},
	"mi.sort.size":  {"Sort by size", "Rendezés: méret"},
	"mi.rescan":     {"Rescan", "Újraolvasás"},
	"mi.home":       {"Home directory", "Saját könyvtár"},
	"mi.root":       {"Root directory", "Gyökérkönyvtár"},
	"mi.resume":     {"Resume", "Folytatás"},
	"mi.fork":       {"Fork", "Elágaztatás"},
	"mi.new":        {"New session...", "Új session..."},
	"mi.preview":    {"View", "Nézet"},
	"mi.rename":     {"Rename", "Átnevezés"},
	"mi.search":     {"Search", "Keresés"},
	"mi.delete":     {"Delete", "Törlés"},
	"mi.quit":       {"Quit", "Kilépés"},
	"mi.settings":   {"Settings...", "Beállítások..."},
	"mi.theme":      {"Next theme", "Következő téma"},
	"mi.help":       {"Help", "Súgó"},
	"mi.about":      {"About", "Névjegy"},

	// key bar
	"k.help":    {"Help", "Súgó"},
	"k.flat":    {"Flat", "Lista"},
	"k.tree":    {"Tree", "Fa"},
	"k.preview": {"View", "Nézet"},
	"k.fork":    {"Fork", "Elágaz"},
	"k.sort":    {"Sort", "Rendez"},
	"k.rename":  {"Rename", "Átnevez"},
	"k.search":  {"Search", "Keres"},
	"k.delete":  {"Delete", "Töröl"},
	"k.menu":    {"Menu", "Menü"},
	"k.quit":    {"Quit", "Kilép"},

	// panel
	"col.name":   {"Name", "Név"},
	"col.dir":    {"Dir", "Mappa"},
	"col.turns":  {"Turns", "Kör"},
	"col.size":   {"Size", "Méret"},
	"col.date":   {"Modified", "Módosítva"},
	"updir":      {"►UP◄", "►FEL◄"},
	"subdir":     {"►DIR◄", "►MAPPA◄"},
	"no_title":   {"(no title)", "(nincs cím)"},
	"n_sessions": {"%d sessions", "%d session"},
	"empty":      {"No sessions here.", "Itt nincs session."},
	"found":      {"%d found", "%d találat"},

	// preview
	"preview":     {"Preview", "Előnézet"},
	"running_now": {"running now (pid %d)", "most fut (pid %d)"},
	"dir_missing": {"directory does not exist", "a könyvtár nem létezik"},

	// relative dates
	"rel.now": {"now", "most"},
	"rel.m":   {"%dm ago", "%d perce"},
	"rel.h":   {"%dh ago", "%d órája"},
	"rel.d":   {"%dd ago", "%d napja"},

	// dialogs
	"ok":          {"OK", "OK"},
	"cancel":      {"Cancel", "Mégse"},
	"save":        {"Save", "Mentés"},
	"delete":      {"Delete", "Törlés"},
	"btn.fork":    {"Fork", "Elágaztatás"},
	"btn.resume":  {"Resume", "Folytatás"},
	"running_q":   {"This session is already open (pid %d).\nResume it here too?", "Ez a session már nyitva van (pid %d).\nItt is folytatod?"},
	"dir_gone":    {"The session's directory is missing:\n%s", "A session könyvtára nem létezik:\n%s"},
	"claude_fail": {"Could not start claude:\n%s", "A claude nem indult el:\n%s"},
	"del_q":       {"Delete this session?\n\n%s\n\nIt is moved to\n%s", "Törlöd ezt a sessiont?\n\n%s\n\nÁtkerül ide:\n%s"},
	"del_running": {"A running session cannot be deleted.", "Futó session nem törölhető."},
	"del_fail":    {"Delete failed:\n%s", "A törlés nem sikerült:\n%s"},
	"ren_running": {"A running session cannot be renamed:\nuse /rename in its claude.", "Futó session nem nevezhető át:\nhasználd a /rename parancsot a claude-ban."},
	"ren_fail":    {"Rename failed:\n%s", "Az átnevezés nem sikerült:\n%s"},
	"new_nodir":   {"No such directory:\n%s", "Nincs ilyen könyvtár:\n%s"},
	"save_fail":   {"Could not save the settings:\n%s", "A beállítások mentése nem sikerült:\n%s"},

	// settings
	"ren.title":      {" Rename session ", " Session átnevezése "},
	"ren.label":      {"Title ", "Cím "},
	"new.title":      {" New session ", " Új session "},
	"new.label":      {"Directory ", "Könyvtár "},
	"new.start":      {"Start", "Indítás"},
	"s.title":        {" Settings ", " Beállítások "},
	"s.lang":         {"Language", "Nyelv"},
	"s.theme":        {"Theme", "Téma"},
	"s.view":         {"Default view", "Alapnézet"},
	"s.sort":         {"Sort sessions by", "Session-ök rendezése"},
	"s.preview":      {"Preview opens at", "Előnézet kezdete"},
	"s.date":         {"Date format", "Dátumformátum"},
	"s.start":        {"Start in", "Indulási könyvtár"},
	"s.tools":        {"Tool calls in the preview", "Tool-hívások az előnézetben"},
	"s.confirm":      {"Ask before resuming a running session", "Kérdezzen futó session folytatása előtt"},
	"s.menubar":      {"Always show the menu bar", "Menüsor mindig látszik"},
	"s.clock":        {"Clock in the menu bar", "Óra a menüsorban"},
	"s.extra":        {"Extra claude arguments", "Extra claude kapcsolók"},
	"theme.midnight": {"Midnight (blue)", "Midnight (kék)"},
	"theme.dark":     {"Dark", "Sötét"},
	"theme.mono":     {"Black & white", "Fekete-fehér"},
	"theme.hgreen":   {"Hercules green", "Hercules zöld"},
	"theme.hamber":   {"Hercules amber", "Hercules barna (borostyán)"},
	"theme.terminal": {"Terminal colors", "Terminál színei"},
	"view.tree":      {"Tree", "Fa"},
	"view.flat":      {"Flat list", "Lapos lista"},
	"sort.date":      {"Date", "Dátum"},
	"sort.name":      {"Name", "Név"},
	"sort.turns":     {"Turns", "Körök"},
	"sort.size":      {"Size", "Méret"},
	"pv.top":         {"Top (beginning)", "Eleje"},
	"pv.bottom":      {"Bottom (end)", "Vége"},
	"date.short":     {"12-31 23:59", "12-31 23:59"},
	"date.iso":       {"2026-12-31 23:59", "2026-12-31 23:59"},
	"date.relative":  {"Relative (3h ago)", "Relatív (3 órája)"},
	"start.current":  {"Current directory", "Aktuális könyvtár"},
	"start.last":     {"Last used", "Legutóbbi"},
	"start.home":     {"Home directory", "Saját könyvtár"},
	"help.title":     {" Help ", " Súgó "},
	"about.title":    {" About ", " Névjegy "},
	"help.text":      {helpEN, helpHU},
	"about.text":     {aboutEN, aboutHU},
}

const aboutEN = `[::b]Conversation Commander %s[::-]

A Midnight Commander style browser
for Claude Code sessions.

Walk the directories: the panel lists the
Claude sessions started in each. Enter
resumes one in its own directory and
brings you back here when claude exits.

Settings  %s
Trash     %s
Sessions  %s`

const aboutHU = `[::b]Conversation Commander %s[::-]

Midnight Commander stílusú böngésző
Claude Code session-ökhöz.

Járd be a könyvtárakat: a panel mutatja,
melyikben milyen Claude session indult.
Enterre a session a saját könyvtárában
folytatódik, a claude kilépése után
ide jössz vissza.

Beállítások  %s
Lomtár       %s
Session-ök   %s`

const helpEN = `[::b]Panel[::-]
  ↑ ↓ PgUp PgDn Home End   move
  Enter →                  open directory / resume session
  ← Backspace              parent directory
  Tab                      switch panel ⇄ preview
  Shift+PgUp/PgDn/Home/End scroll the preview from the panel
  *                        open in another claude process

[::b]Preview[::-] (Tab)
  ↑ ↓ PgUp PgDn Home End   scroll
  Enter                    resume, Tab/Esc back to the panel

[::b]Function keys[::-]
  F1  help and about       F6  rename the session
  F2  tree / flat list     F7  search (also /), Esc clears
  F3  view (full screen)   F8  delete (to the trash)
  F4  sort: date, name,    F9  menu
      turns, size
  F5  fork (new id)        F10 quit (also q)
  r   rescan               n, Ins  new session in a directory
  Esc then 1..9, 0         F1..F10 (when the terminal keeps the F keys)

[::b]Tree / flat[::-]
  Tree shows the directories that have sessions and the sessions
  started right here. Flat lists every session below the current
  directory with its directory.`

const helpHU = `[::b]Panel[::-]
  ↑ ↓ PgUp PgDn Home End   mozgás
  Enter →                  könyvtár megnyitása / session folytatása
  ← Backspace              szülőkönyvtár
  Tab                      váltás panel ⇄ előnézet
  Shift+PgUp/PgDn/Home/End az előnézet görgetése a panelből
  *                        egy másik claude-ban nyitva van

[::b]Előnézet[::-] (Tab)
  ↑ ↓ PgUp PgDn Home End   görgetés
  Enter                    folytatás, Tab/Esc vissza a panelre

[::b]Funkcióbillentyűk[::-]
  F1  súgó és névjegy      F6  session átnevezése
  F2  fa / lapos lista     F7  keresés (/ is), Esc törli
  F3  nézet (teljes kép)   F8  törlés (lomtárba)
  F4  rendezés: dátum,     F9  menü
      név, kör, méret
  F5  elágaztatás (új id)  F10 kilépés (q is)
  r   újraolvasás          n, Ins  új session egy könyvtárban
  Esc, utána 1..9, 0       F1..F10 (ha a terminál elveszi az F-billentyűket)

[::b]Fa / lapos lista[::-]
  A fa a session-öket tartalmazó könyvtárakat és az itt indított
  session-öket mutatja. A lapos lista a mostani könyvtár alatti
  összes session-t mutatja, a könyvtárukkal együtt.`
