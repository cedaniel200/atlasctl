// Command atlasctl materializa el contenido del arnés ATLAS en un proyecto.
package main

import (
	"os"

	"github.com/cedaniel200/atlasctl/internal/cli"
)

func main() {
	project, _ := os.Getwd()
	os.Exit(cli.Run(os.Args[1:], cli.Env{
		Getenv:      os.Getenv,
		Stdout:      os.Stdout,
		Stderr:      os.Stderr,
		Stdin:       os.Stdin,
		Interactive: isTerminal(os.Stdin),
		Project:     project,
	}))
}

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
