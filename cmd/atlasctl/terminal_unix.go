//go:build !windows

package main

import "os"

func isTerminal(file *os.File) bool {
	if file == nil {
		return false
	}
	info, err := file.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	// /dev/null is a character device but not a terminal. Reject it by identity,
	// even when stdin is opened through /dev/fd/0.
	nullFile, err := os.Open(os.DevNull)
	if err != nil {
		return false
	}
	nullInfo, statErr := nullFile.Stat()
	_ = nullFile.Close()
	if statErr == nil && os.SameFile(info, nullInfo) {
		return false
	}
	// A real terminal has a controlling tty; CI and redirection usually do not.
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		return false
	}
	_ = tty.Close()
	return true
}
