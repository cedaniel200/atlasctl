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
