package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/cedaniel200/atlasctl/internal/projectlock"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func writeStaleLock(t *testing.T, project string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(project, ".atlas"), 0o755); err != nil {
		t.Fatalf("MkdirAll() error = %v", err)
	}
	started := time.Now().Add(-2 * projectlock.StaleAfter).UTC().Format(time.RFC3339Nano)
	data := fmt.Sprintf(`{"pid": 999999, "started_at": %q}`, started)
	if err := os.WriteFile(filepath.Join(project, ".atlas", projectlock.FileName), []byte(data), 0o644); err != nil {
		t.Fatalf("WriteFile(lock) error = %v", err)
	}
}

func largeSnapshot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeProjectFile(t, root, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, root, "dev/AGENTS.md", "# Contract\n")
	for index := 0; index < 80; index++ {
		writeProjectFile(t, root, fmt.Sprintf("dev/.opencode/agents/file-%03d.md", index), "content\n")
	}
	return root
}

func TestApplyRefusesWhileProjectLocked(t *testing.T) {
	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	lock, err := projectlock.Acquire(project)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	defer func() { _ = lock.Release() }()

	_, err = Apply(ApplyRequest{Project: project, Snapshot: testSnapshot(t)})
	if !errors.Is(err, projectlock.ErrLocked) {
		t.Fatalf("Apply() error = %v, want ErrLocked", err)
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); !os.IsNotExist(err) {
		t.Errorf("a locked apply wrote AGENTS.md: %v", err)
	}
}

func TestConcurrentApplySerializesWrites(t *testing.T) {
	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	snapshot := largeSnapshot(t)

	var wg sync.WaitGroup
	start := make(chan struct{})
	errs := make([]error, 2)
	for index := range errs {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			<-start
			_, errs[index] = Apply(ApplyRequest{Project: project, Snapshot: snapshot})
		}(index)
	}
	close(start)
	wg.Wait()

	for _, err := range errs {
		if err != nil && !errors.Is(err, projectlock.ErrLocked) {
			t.Errorf("concurrent Apply() error = %v", err)
		}
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas", projectlock.FileName)); !os.IsNotExist(err) {
		t.Errorf("lock survived the applications: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); err != nil {
		t.Errorf("a successful application did not write AGENTS.md: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "file-079.md")); err != nil {
		t.Errorf("the application did not finish the tree: %v", err)
	}
}

func TestApplyRecoversStaleLock(t *testing.T) {
	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	writeStaleLock(t, project)

	if _, err := Apply(ApplyRequest{Project: project, Snapshot: testSnapshot(t)}); err != nil {
		t.Fatalf("Apply() with a stale lock error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas", projectlock.FileName)); !os.IsNotExist(err) {
		t.Errorf("stale lock survived the application: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); err != nil {
		t.Errorf("AGENTS.md was not written: %v", err)
	}
}

func TestCheckAndDoctorReportStaleLock(t *testing.T) {
	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	writeStaleLock(t, project)

	report, err := Check(CheckRequest{Project: project})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if !report.Lock.Exists || !report.Lock.Stale {
		t.Errorf("lock = %+v, want a stale lock", report.Lock)
	}
	if report.Recommendations == 0 {
		t.Error("check did not recommend releasing the stale lock")
	}

	doctor, err := Doctor(DoctorRequest{Project: project, Getenv: emptyEnv})
	if err != nil {
		t.Fatalf("Doctor() error = %v", err)
	}
	if !doctor.Lock.Exists || !doctor.Lock.Stale {
		t.Errorf("lock = %+v, want a stale lock", doctor.Lock)
	}
	if doctor.NextAction != "review" {
		t.Errorf("next action = %q, want review", doctor.NextAction)
	}
}
