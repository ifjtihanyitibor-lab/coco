// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Tihanyi Tibor

//go:build !darwin

package session

import (
	"bytes"
	"os"
	"strconv"
	"syscall"
)

// alive reports whether pid is a running claude process.
func alive(pid int) bool {
	if err := syscall.Kill(pid, 0); err != nil && err != syscall.EPERM {
		return false
	}
	// Guard against a reused pid: the process must look like claude.
	cmd, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/cmdline")
	if err != nil {
		return true // no /proc: trust kill(0)
	}
	return bytes.Contains(bytes.ToLower(cmd), []byte("claude"))
}
