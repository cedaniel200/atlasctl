package main

import (
	"os"
	"testing"
)

func TestIsTerminalRejectsDevNull(t *testing.T) {
	file, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatalf("Open(%s) error = %v", os.DevNull, err)
	}
	defer file.Close()
	if isTerminal(file) {
		t.Errorf("isTerminal(%s) = true, want false", os.DevNull)
	}
}

func TestIsTerminalRejectsPipe(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatalf("Pipe() error = %v", err)
	}
	defer reader.Close()
	defer writer.Close()
	if isTerminal(reader) {
		t.Error("isTerminal(pipe) = true, want false")
	}
}

// TestIsTerminalAcceptsControllingTTY covers the /dev/tty branch when the test
// runner has a controlling terminal. In CI (and here) it skips: the branch
// remains covered only in an interactive environment.
func TestIsTerminalAcceptsControllingTTY(t *testing.T) {
	tty, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
	if err != nil {
		t.Skip("no controlling tty: real-terminal coverage needs an interactive runner")
	}
	defer tty.Close()
	if !isTerminal(tty) {
		t.Error("isTerminal(controlling tty) = false, want true")
	}
}
