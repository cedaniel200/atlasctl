//go:build windows

package main

import "os"

// isTerminal uses the stdin stat on Windows: the console is a character device
// and the NUL device is rejected by identity. There is no /dev/tty.
func isTerminal(file *os.File) bool {
	if file == nil {
		return false
	}
	info, err := file.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	nullFile, err := os.Open(os.DevNull)
	if err != nil {
		return false
	}
	nullInfo, statErr := nullFile.Stat()
	_ = nullFile.Close()
	return statErr != nil || !os.SameFile(info, nullInfo)
}
