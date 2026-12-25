// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Tihanyi Tibor

package session

import (
	"bytes"
	"syscall"

	"golang.org/x/sys/unix"
)

// alive reports whether pid is a running claude process. macOS has no /proc:
// the command line comes from the kern.procargs2 sysctl.
func alive(pid int) bool {
	if err := syscall.Kill(pid, 0); err != nil && err != syscall.EPERM {
		return false
	}
	args, err := unix.SysctlRaw("kern.procargs2", pid)
	if err != nil {
		return true // not readable: trust kill(0)
	}
	return bytes.Contains(bytes.ToLower(args), []byte("claude"))
}
