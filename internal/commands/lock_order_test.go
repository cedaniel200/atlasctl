package commands

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/projectlock"
	"github.com/cedaniel200/atlasctl/internal/setup"
)

// TestWritersAcquireTheLockBeforeReading corrupts the state and holds the lock:
// a writer that reads first reports the corrupt state instead of ErrLocked.
func TestWritersAcquireTheLockBeforeReading(t *testing.T) {
	cases := []struct {
		name string
		run  func(project string) error
	}{
		{"create", func(project string) error {
			_, err := Create(request(t, project, setup.Answers{Host: "opencode"}))
			return err
		}},
		{"adopt", func(project string) error {
			_, err := Adopt(request(t, project, setup.Answers{Host: "opencode"}))
			return err
		}},
		{"configure", func(project string) error {
			_, err := Configure(request(t, project, setup.Answers{}))
			return err
		}},
		{"apply", func(project string) error {
			_, err := Apply(ApplyRequest{Project: project})
			return err
		}},
		{"override", func(project string) error {
			_, err := Override(OverrideRequest{Project: project, Path: "AGENTS.md"})
			return err
		}},
		{"profile", func(project string) error {
			_, err := WriteProfile(ProfileWriteRequest{
				Project:  project,
				Proposal: setup.ProfileProposal{ID: "pending"},
			})
			return err
		}},
		{"migrate", func(project string) error {
			_, err := Migrate(MigrateRequest{Project: project})
			return err
		}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			project := t.TempDir()
			create := request(t, project, setup.Answers{Host: "opencode"})
			if _, err := Create(create); err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			statePath := filepath.Join(project, ".atlas", "state.json")
			if err := os.WriteFile(statePath, []byte("{ corrupt\n"), 0o644); err != nil {
				t.Fatalf("WriteFile(state) error = %v", err)
			}
			lock, err := projectlock.Acquire(project)
			if err != nil {
				t.Fatalf("Acquire() error = %v", err)
			}
			defer func() { _ = lock.Release() }()

			if err := testCase.run(project); !errors.Is(err, projectlock.ErrLocked) {
				t.Errorf("error = %v, want ErrLocked before reading the state", err)
			}
		})
	}
}
