package commands

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/content"
	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

const projectContextTemplate = "# Context\n\n{{PROJECT_NAME}}\n\nEdit me.\n"

const seededProjectContext = "# Context\n\ndemo\n\nEdit me.\n"

func ownedSnapshot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeProjectFile(t, root, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, root, "dev/AGENTS.md", "# Contract\n")
	writeProjectFile(t, root, "dev/docs/project-context.md", projectContextTemplate)
	return root
}

func readManifestFile(t *testing.T, project, path string) (state.ManifestFile, bool) {
	t.Helper()
	manifest, err := state.LoadManifest(filepath.Join(project, ".atlas", "manifest.json"))
	if err != nil {
		t.Fatalf("LoadManifest() error = %v", err)
	}
	entry, ok := manifest.Files[path]
	return entry, ok
}

func TestCreateSeedsOwnedProjectContext(t *testing.T) {
	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	req := request(t, project, setup.Answers{})
	req.Snapshot = ownedSnapshot(t)

	result, err := Create(req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result.ProjectContext != "created" {
		t.Errorf("ProjectContext = %q, want created", result.ProjectContext)
	}
	if got := readProjectFile(t, project, "docs/project-context.md"); got != seededProjectContext {
		t.Errorf("project context = %q, want the resolved template", got)
	}
	entry, ok := readManifestFile(t, project, "docs/project-context.md")
	if !ok {
		t.Fatal("the manifest does not track docs/project-context.md")
	}
	if entry.Layer != state.LayerOwned || entry.Bundle != "dev" || entry.Origin != "core" {
		t.Errorf("entry = %+v, want owned content of the dev bundle", entry)
	}
	if entry.SHA256 != content.Checksum([]byte(seededProjectContext)) {
		t.Errorf("entry hash = %q, want the seeded hash", entry.SHA256)
	}
}

func TestCreatePreservesExistingProjectContext(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "docs/project-context.md", "mi contexto\n")
	writeResolvedState(t, project, state.State{})
	req := request(t, project, setup.Answers{})
	req.Snapshot = ownedSnapshot(t)

	result, err := Create(req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result.ProjectContext != "preserved" {
		t.Errorf("ProjectContext = %q, want preserved", result.ProjectContext)
	}
	if got := readProjectFile(t, project, "docs/project-context.md"); got != "mi contexto\n" {
		t.Errorf("project context = %q, want the adopter content", got)
	}
	entry, ok := readManifestFile(t, project, "docs/project-context.md")
	if !ok || entry.Layer != state.LayerOwned {
		t.Fatalf("entry = %+v, want owned content", entry)
	}
	if entry.SHA256 != content.Checksum([]byte("mi contexto\n")) {
		t.Errorf("entry hash = %q, want the preserved content hash", entry.SHA256)
	}
}

func TestApplySeedsMissingProjectContext(t *testing.T) {
	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	snapshot := ownedSnapshot(t)
	req := request(t, project, setup.Answers{})
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := os.Remove(filepath.Join(project, "docs", "project-context.md")); err != nil {
		t.Fatalf("Remove(project-context) error = %v", err)
	}

	result, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if result.ProjectContext != "created" {
		t.Errorf("ProjectContext = %q, want created", result.ProjectContext)
	}
	if got := readProjectFile(t, project, "docs/project-context.md"); got != seededProjectContext {
		t.Errorf("project context = %q, want it seeded from the bundle", got)
	}
	entry, ok := readManifestFile(t, project, "docs/project-context.md")
	if !ok || entry.Layer != state.LayerOwned {
		t.Errorf("entry = %+v, want owned", entry)
	}
	if !slices.Contains(result.Report.Updated, "docs/project-context.md") {
		t.Errorf("updated = %v, want the seeded context", result.Report.Updated)
	}
}

func TestApplyDoesNotOverwriteOrPruneProjectContext(t *testing.T) {
	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	snapshot := ownedSnapshot(t)
	req := request(t, project, setup.Answers{})
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	writeProjectFile(t, project, "docs/project-context.md", "editado por el adoptante\n")
	if _, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot}); err != nil {
		t.Fatalf("first Apply() error = %v", err)
	}
	if _, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot}); err != nil {
		t.Fatalf("second Apply() error = %v", err)
	}
	if got := readProjectFile(t, project, "docs/project-context.md"); got != "editado por el adoptante\n" {
		t.Errorf("project context = %q, want the adopter content", got)
	}

	// Removing the template from the bundle must not prune owned content.
	if err := os.Remove(filepath.Join(snapshot, "dev", "docs", "project-context.md")); err != nil {
		t.Fatalf("Remove(project-context) error = %v", err)
	}
	if _, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot, Prune: true}); err != nil {
		t.Fatalf("pruning Apply() error = %v", err)
	}
	if got := readProjectFile(t, project, "docs/project-context.md"); got != "editado por el adoptante\n" {
		t.Errorf("project context = %q, want it kept after pruning", got)
	}
	entry, ok := readManifestFile(t, project, "docs/project-context.md")
	if !ok || entry.Layer != state.LayerOwned {
		t.Errorf("entry = %+v, want it tracked as owned", entry)
	}
}

func TestApplyDoesNotPublishProjectContextAsBase(t *testing.T) {
	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	snapshot := ownedSnapshot(t)
	req := request(t, project, setup.Answers{})
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	entry, ok := readManifestFile(t, project, "docs/project-context.md")
	if !ok {
		t.Fatal("the manifest has no entry for docs/project-context.md")
	}
	if entry.Layer == state.LayerBase {
		t.Error("docs/project-context.md is published as base, want owned")
	}
	if got := readProjectFile(t, project, "docs/project-context.md"); strings.Contains(got, "{{") || !strings.Contains(got, "demo") {
		t.Errorf("project context = %q, want the resolved owned seed", got)
	}
}
