package projectlock

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeLock(t *testing.T, project string, started time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(project, ".atlas"), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	data := `{"pid": 4242, "started_at": "` + started.UTC().Format(time.RFC3339Nano) + `"}`
	if err := os.WriteFile(filepath.Join(project, ".atlas", FileName), []byte(data), 0o644); err != nil {
		t.Fatalf("WriteFile(lock) error = %v", err)
	}
}

func TestAcquireAndRelease(t *testing.T) {
	project := t.TempDir()
	lock, err := Acquire(project)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	status, err := Inspect(project)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if !status.Exists || status.PID == 0 || status.Stale {
		t.Errorf("status = %+v, want an active lock with a pid", status)
	}
	if err := lock.Release(); err != nil {
		t.Fatalf("Release() error = %v", err)
	}
	status, err = Inspect(project)
	if err != nil {
		t.Fatalf("Inspect() after release error = %v", err)
	}
	if status.Exists {
		t.Errorf("status = %+v, want no lock", status)
	}
}

func TestAcquireRejectsActiveLock(t *testing.T) {
	project := t.TempDir()
	first, err := Acquire(project)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	defer func() { _ = first.Release() }()

	_, err = Acquire(project)
	if !errors.Is(err, ErrLocked) {
		t.Fatalf("second Acquire() error = %v, want ErrLocked", err)
	}
	if !strings.Contains(err.Error(), "remove it") {
		t.Errorf("error = %q, want the release hint", err)
	}
}

func TestAcquireRemovesStaleLock(t *testing.T) {
	project := t.TempDir()
	writeLock(t, project, time.Now().Add(-2*StaleAfter))
	lock, err := Acquire(project)
	if err != nil {
		t.Fatalf("Acquire() error = %v, want a stale lock to be replaced", err)
	}
	defer func() { _ = lock.Release() }()
	status, err := Inspect(project)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if !status.Exists || status.Stale || status.PID == 4242 {
		t.Errorf("status = %+v, want a fresh lock owned by this process", status)
	}
}

func TestInspectReportsStaleLock(t *testing.T) {
	project := t.TempDir()
	writeLock(t, project, time.Now().Add(-2*StaleAfter))
	status, err := Inspect(project)
	if err != nil {
		t.Fatalf("Inspect() error = %v", err)
	}
	if !status.Exists || !status.Stale || status.PID != 4242 {
		t.Errorf("status = %+v, want a stale lock with pid 4242", status)
	}
	if !strings.Contains(status.Path, ".atlas") {
		t.Errorf("path = %q, want the lock path", status.Path)
	}
}
