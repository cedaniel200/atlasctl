package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func TestApplyRefusesNewerProjectVersion(t *testing.T) {
	project := t.TempDir()
	st := resolvedState()
	st.EngineVersion = "0.7.0"
	writeStateValue(t, project, st)
	statePath := filepath.Join(project, ".atlas", "state.json")
	before, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatalf("ReadFile(state) error = %v", err)
	}

	_, err = Apply(ApplyRequest{Project: project, Snapshot: testSnapshot(t)})
	if err == nil {
		t.Fatal("Apply() error = nil, want a newer-version refusal")
	}
	if !strings.Contains(err.Error(), "0.7.0") || !strings.Contains(err.Error(), EngineVersion) {
		t.Errorf("Apply() error = %q, want both versions", err)
	}
	after, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatalf("ReadFile(state) error = %v", err)
	}
	if string(before) != string(after) {
		t.Error("the refused apply changed the state")
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); !os.IsNotExist(err) {
		t.Errorf("the refused apply wrote AGENTS.md: %v", err)
	}
}

func TestApplyRefusesNewerManifestVersion(t *testing.T) {
	project := t.TempDir()
	if _, err := Create(request(t, project, setup.Answers{Host: "opencode"})); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	manifestPath := filepath.Join(project, ".atlas", "manifest.json")
	manifest, err := state.LoadManifest(manifestPath)
	if err != nil {
		t.Fatalf("LoadManifest() error = %v", err)
	}
	manifest.EngineVersion = "0.7.0"
	if err := state.SaveManifest(manifestPath, manifest); err != nil {
		t.Fatalf("SaveManifest() error = %v", err)
	}
	agentsBefore := readProjectFile(t, project, "AGENTS.md")

	_, err = Apply(ApplyRequest{Project: project, Snapshot: testSnapshot(t)})
	if err == nil {
		t.Fatal("Apply() error = nil, want a newer-manifest refusal")
	}
	if !strings.Contains(err.Error(), "manifest") || !strings.Contains(err.Error(), "0.7.0") || !strings.Contains(err.Error(), EngineVersion) {
		t.Errorf("Apply() error = %q, want the manifest version and the binary version", err)
	}
	if got := readProjectFile(t, project, "AGENTS.md"); got != agentsBefore {
		t.Error("the refused apply changed AGENTS.md")
	}
}

func TestApplyAdvancesOlderProjectVersion(t *testing.T) {
	project := t.TempDir()
	st := resolvedState()
	st.EngineVersion = "0.5.0"
	writeStateValue(t, project, st)

	if _, err := Apply(ApplyRequest{Project: project, Snapshot: testSnapshot(t)}); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	written := readState(t, project)
	if written.EngineVersion != EngineVersion {
		t.Errorf("engine version = %q, want %q", written.EngineVersion, EngineVersion)
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); err != nil {
		t.Errorf("AGENTS.md was not written: %v", err)
	}
	if written.SchemaVersion != state.SchemaVersion {
		t.Errorf("schema = %d, want %d", written.SchemaVersion, state.SchemaVersion)
	}
}
