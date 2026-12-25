// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Tihanyi Tibor

package ui

import (
	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

// Theme colors use the 16 basic terminal colors so they work everywhere.
type Theme struct {
	Bg, Fg, Dir, Header, Border, Dim, Running, User, Title tcell.Color
	CurBg, CurFg                                           tcell.Color // cursor bar
	MenuBg, MenuFg, MenuSelBg, MenuSelFg, MenuKey          tcell.Color
	KeyNumBg, KeyNumFg, KeyLblBg, KeyLblFg                 tcell.Color
	DlgBg, DlgFg, FieldBg, FieldFg, ErrBg, ErrFg           tcell.Color
}

var themeNames = []string{"midnight", "dark", "mono", "hgreen", "hamber", "terminal"}

// phosphor builds a Hercules style monochrome theme from three shades of one
// phosphor color: bright, normal and dim on black, reverse video for bars.
func phosphor(bright, normal, dim tcell.Color) Theme {
	k := tcell.ColorBlack
	return Theme{
		Bg: k, Fg: normal, Dir: bright, Header: bright, Border: normal, Dim: dim, Running: bright,
		User: bright, Title: bright,
		CurBg: bright, CurFg: k,
		MenuBg: normal, MenuFg: k, MenuSelBg: k, MenuSelFg: bright, MenuKey: k,
		KeyNumBg: k, KeyNumFg: bright, KeyLblBg: normal, KeyLblFg: k,
		DlgBg: normal, DlgFg: k, FieldBg: dim, FieldFg: bright,
		ErrBg: bright, ErrFg: k,
	}
}

var themes = map[string]Theme{
	"midnight": {
		// mc's default skin: light gray on blue, white directories, yellow
		// column headers, gray for the less important.
		Bg: tcell.ColorNavy, Fg: tcell.ColorSilver, Dir: tcell.ColorWhite, Header: tcell.ColorYellow,
		Border: tcell.ColorSilver, Dim: tcell.ColorGray, Running: tcell.ColorYellow, User: tcell.ColorYellow,
		Title: tcell.ColorWhite,
		CurBg: tcell.ColorTeal, CurFg: tcell.ColorBlack,
		MenuBg: tcell.ColorTeal, MenuFg: tcell.ColorBlack, MenuSelBg: tcell.ColorBlack, MenuSelFg: tcell.ColorWhite,
		MenuKey:  tcell.ColorYellow,
		KeyNumBg: tcell.ColorBlack, KeyNumFg: tcell.ColorWhite, KeyLblBg: tcell.ColorTeal, KeyLblFg: tcell.ColorBlack,
		DlgBg: tcell.ColorSilver, DlgFg: tcell.ColorBlack, FieldBg: tcell.ColorTeal, FieldFg: tcell.ColorBlack,
		ErrBg: tcell.ColorMaroon, ErrFg: tcell.ColorWhite,
	},
	"dark": {
		Bg: tcell.ColorBlack, Fg: tcell.ColorSilver, Dir: tcell.ColorWhite, Header: tcell.ColorYellow,
		Border: tcell.ColorGray, Dim: tcell.ColorGray, Running: tcell.ColorLime, User: tcell.ColorLime,
		Title: tcell.ColorWhite,
		CurBg: tcell.ColorTeal, CurFg: tcell.ColorBlack,
		MenuBg: tcell.ColorSilver, MenuFg: tcell.ColorBlack, MenuSelBg: tcell.ColorBlack, MenuSelFg: tcell.ColorWhite,
		MenuKey:  tcell.ColorMaroon,
		KeyNumBg: tcell.ColorBlack, KeyNumFg: tcell.ColorWhite, KeyLblBg: tcell.ColorTeal, KeyLblFg: tcell.ColorBlack,
		DlgBg: tcell.ColorSilver, DlgFg: tcell.ColorBlack, FieldBg: tcell.ColorTeal, FieldFg: tcell.ColorBlack,
		ErrBg: tcell.ColorMaroon, ErrFg: tcell.ColorWhite,
	},
	"mono": {
		Bg: tcell.ColorBlack, Fg: tcell.ColorSilver, Dir: tcell.ColorWhite, Header: tcell.ColorWhite,
		Border: tcell.ColorSilver, Dim: tcell.ColorGray, Running: tcell.ColorWhite, User: tcell.ColorWhite,
		Title: tcell.ColorWhite,
		CurBg: tcell.ColorSilver, CurFg: tcell.ColorBlack,
		MenuBg: tcell.ColorSilver, MenuFg: tcell.ColorBlack, MenuSelBg: tcell.ColorBlack, MenuSelFg: tcell.ColorWhite,
		MenuKey:  tcell.ColorBlack,
		KeyNumBg: tcell.ColorBlack, KeyNumFg: tcell.ColorWhite, KeyLblBg: tcell.ColorSilver, KeyLblFg: tcell.ColorBlack,
		DlgBg: tcell.ColorSilver, DlgFg: tcell.ColorBlack, FieldBg: tcell.ColorGray, FieldFg: tcell.ColorWhite,
		ErrBg: tcell.ColorWhite, ErrFg: tcell.ColorBlack,
	},
	// RGB phosphor colors; tcell falls back to the nearest basic color on
	// terminals without 256/true color.
	"hgreen": phosphor(tcell.NewRGBColor(0x66, 0xFF, 0x66), tcell.NewRGBColor(0x33, 0xCC, 0x33),
		tcell.NewRGBColor(0x1A, 0x73, 0x1A)),
	"hamber": phosphor(tcell.NewRGBColor(0xFF, 0xC8, 0x3C), tcell.NewRGBColor(0xE0, 0x9A, 0x00),
		tcell.NewRGBColor(0x80, 0x55, 0x00)),
	"terminal": {
		Bg: tcell.ColorDefault, Fg: tcell.ColorDefault, Dir: tcell.ColorBlue, Header: tcell.ColorOlive,
		Border: tcell.ColorDefault, Dim: tcell.ColorGray, Running: tcell.ColorGreen, User: tcell.ColorGreen,
		Title: tcell.ColorDefault,
		CurBg: tcell.ColorTeal, CurFg: tcell.ColorBlack,
		MenuBg: tcell.ColorTeal, MenuFg: tcell.ColorBlack, MenuSelBg: tcell.ColorBlack, MenuSelFg: tcell.ColorWhite,
		MenuKey:  tcell.ColorMaroon,
		KeyNumBg: tcell.ColorDefault, KeyNumFg: tcell.ColorDefault, KeyLblBg: tcell.ColorTeal, KeyLblFg: tcell.ColorBlack,
		DlgBg: tcell.ColorSilver, DlgFg: tcell.ColorBlack, FieldBg: tcell.ColorTeal, FieldFg: tcell.ColorBlack,
		ErrBg: tcell.ColorMaroon, ErrFg: tcell.ColorWhite,
	},
}

func themeByName(n string) Theme {
	if t, ok := themes[n]; ok {
		return t
	}
	return themes["midnight"]
}

// applyGlobal sets tview's defaults, used by widgets created afterwards.
// Borders are always double lined, as in the classic commanders.
func (t Theme) applyGlobal() {
	tview.Styles.PrimitiveBackgroundColor = t.Bg
	tview.Styles.ContrastBackgroundColor = t.FieldBg
	tview.Styles.MoreContrastBackgroundColor = t.CurBg
	tview.Styles.BorderColor = t.Border
	tview.Styles.TitleColor = t.Title
	tview.Styles.GraphicsColor = t.Border
	tview.Styles.PrimaryTextColor = t.Fg
	tview.Styles.SecondaryTextColor = t.Header
	tview.Styles.TertiaryTextColor = t.Dim
	tview.Styles.InverseTextColor = t.CurFg
	tview.Styles.ContrastSecondaryTextColor = t.FieldFg

	b := &tview.Borders
	b.Horizontal, b.Vertical = b.HorizontalFocus, b.VerticalFocus
	b.TopLeft, b.TopRight = b.TopLeftFocus, b.TopRightFocus
	b.BottomLeft, b.BottomRight = b.BottomLeftFocus, b.BottomRightFocus
}

func style(fg, bg tcell.Color) tcell.Style {
	return tcell.StyleDefault.Foreground(fg).Background(bg)
}
