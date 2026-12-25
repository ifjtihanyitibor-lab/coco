// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Tihanyi Tibor

package ui

import "github.com/ifjtihanyitibor-lab/coco/internal/i18n"

// Version is shown in the About box; main sets it from the build.
var Version = "dev"

// Short names for the translations, used all over the UI.
var (
	T  = i18n.T
	Tf = i18n.Tf
)
