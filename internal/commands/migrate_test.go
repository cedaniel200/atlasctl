package commands

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/content"
	"github.com/cedaniel200/atlasctl/internal/hooks"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func confirmMigration(MigratePlan) (bool, error) { return true, nil }

func TestMigrateWorkshopV1(t *testing.T) {
	project := t.TempDir()
	stateBytes := copyFixture(t, project, "state.json")
	manifestBytes := copyFixture(t, project, "manifest.json")

	result, err := Migrate(MigrateRequest{Project: project, Confirm: confirmMigration})
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if result.Already || result.BackupDir == "" {
		t.Fatalf("result = %+v, want a completed migration with backup", result)
	}
	assertBackup(t, result.BackupDir, stateBytes, manifestBytes)

	written := readState(t, project)
	if written.SchemaVersion != state.SchemaVersion || written.EngineVersion != EngineVersion {
		t.Errorf("versions = %d/%q, want %d/%q", written.SchemaVersion, written.EngineVersion, state.SchemaVersion, EngineVersion)
	}
	if written.Host.ID != "opencode" || written.Language.User != "es" || written.Language.CLI != "es" {
		t.Errorf("host/language = %+v/%+v", written.Host, written.Language)
	}
	if written.Layout.Docs != "docs" || written.Layout.Decisions != nil {
		t.Errorf("layout = %+v, want docs and no decisions", written.Layout)
	}
	if len(written.Bundles) != 1 || written.Bundles[0] != "dev" {
		t.Errorf("bundles = %v, want dev", written.Bundles)
	}
	if written.Content.BundleVersion != "0.4.0" {
		t.Errorf("content bundle version = %q, want the v1 version", written.Content.BundleVersion)
	}
	if !written.Setup.Complete || len(written.Setup.Pending) != 0 {
		t.Errorf("setup = %+v, want complete", written.Setup)
	}
	if len(written.Stacks) != 1 || written.Stacks[0].ID != "node-scripts" || written.Stacks[0].Profile != "node-scripts" {
		t.Errorf("stacks = %v, want the stack objects", written.Stacks)
	}

	manifest, err := state.LoadManifest(filepath.Join(project, ".atlas", "manifest.json"))
	if err != nil {
		t.Fatalf("LoadManifest() error = %v", err)
	}
	if manifest.SchemaVersion != state.SchemaVersion || manifest.EngineVersion != EngineVersion {
		t.Errorf("manifest versions = %d/%q", manifest.SchemaVersion, manifest.EngineVersion)
	}
	if len(manifest.Bundles) != 1 || manifest.Bundles[0] != "dev" {
		t.Errorf("manifest bundles = %v, want dev", manifest.Bundles)
	}
	if _, ok := manifest.Files[hooks.DispatcherPath]; !ok {
		t.Errorf("manifest has no dispatcher entry")
	}
	if entry := manifest.Files[".atlas/scripts/actualizar-arnes.mjs"]; entry.Layer != state.LayerOwned {
		t.Errorf("script layer = %q, want owned", entry.Layer)
	}
	if result.Plan.Scripts != 29 {
		t.Errorf("scripts = %d, want the 29 v1 script entries", result.Plan.Scripts)
	}
	if entry := manifest.Files[".agents/skills/README.md"]; entry.Layer != state.LayerBase || entry.Bundle != "dev" {
		t.Errorf("managed skill = %+v, want base in dev", entry)
	}
	if entry := manifest.Files["AGENTS.md"]; entry.Layer != state.LayerOwned || entry.Origin != "core" {
		t.Errorf("AGENTS.md = %+v, want owned with the preserved origin", entry)
	}
	if entry := manifest.Files[".opencode/agent/analyst.md"]; entry.Layer != state.LayerGenerated || entry.Origin != "host:opencode" {
		t.Errorf("host adapter = %+v, want generated with the preserved origin", entry)
	}

	beforeState := readProjectFile(t, project, ".atlas/state.json")
	beforeManifest := readProjectFile(t, project, ".atlas/manifest.json")
	again, err := Migrate(MigrateRequest{Project: project, Confirm: confirmMigration})
	if err != nil {
		t.Fatalf("second Migrate() error = %v", err)
	}
	if !again.Already {
		t.Errorf("second result = %+v, want Already", again)
	}
	if got := readProjectFile(t, project, ".atlas/state.json"); got != beforeState {
		t.Error("second migration changed the state")
	}
	if got := readProjectFile(t, project, ".atlas/manifest.json"); got != beforeManifest {
		t.Error("second migration changed the manifest")
	}
	backups, err := filepath.Glob(filepath.Join(project, ".atlas", "backups", "*"))
	if err != nil {
		t.Fatalf("Glob(backups) error = %v", err)
	}
	if len(backups) != 1 {
		t.Errorf("backups = %v, want exactly one", backups)
	}
}

func TestMigrateProducesGreenCheck(t *testing.T) {
	project := t.TempDir()
	writeV1State(t, project, "configured", "docs")
	writeV1Manifest(t, project, "0.4.0", map[string]v1File{
		"AGENTS.md": {Origin: "core", SHA256: content.Checksum([]byte("base\n")), Ownership: "managed"},
	})
	writeProjectFile(t, project, "AGENTS.md", "base\n")

	if _, err := Migrate(MigrateRequest{Project: project, Confirm: confirmMigration}); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	writeProjectFile(t, project, ".atlas/profiles/node-scripts.yaml", "name: node-scripts\nstack:\n  language: \"TypeScript\"\n")
	report, err := Check(CheckRequest{Project: project})
	if err != nil {
		t.Fatalf("Check() after migration error = %v", err)
	}
	if report.Recommendations != 0 {
		t.Errorf("check recommendations = %d, want a green check: %+v", report.Recommendations, report)
	}
}

func TestMigrateReportsPartialNewCleanup(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory write permissions")
	}
	project := t.TempDir()
	writeV1State(t, project, "configured", "docs")
	writeV1Manifest(t, project, "0.4.0", map[string]v1File{
		"AGENTS.md": {Origin: "core", SHA256: content.Checksum([]byte("base\n")), Ownership: "managed"},
	})
	writeProjectFile(t, project, "AGENTS.md", "base\n")
	writeProjectFile(t, project, ".atlas/tmp/ok.md.new", "ok\n")
	writeProjectFile(t, project, "zz-fail.md.new", "fail\n")

	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, snapshot, "dev/.atlas/tmp/ok.md", "ok\n")
	writeProjectFile(t, snapshot, "dev/zz-fail.md", "fail\n")

	if err := os.Chmod(project, 0o555); err != nil {
		t.Fatalf("Chmod(project) error = %v", err)
	}
	defer func() { _ = os.Chmod(project, 0o755) }()

	result, err := Migrate(MigrateRequest{Project: project, Snapshot: snapshot, Confirm: confirmMigration})
	if err == nil {
		t.Fatal("Migrate() error = nil, want a .new cleanup failure")
	}
	_ = os.Chmod(project, 0o755)
	message := err.Error()
	for _, want := range []string{
		"state, manifest and dispatcher were restored",
		"1 .new file(s) were already removed",
		".atlas/tmp/ok.md.new",
	} {
		if !strings.Contains(message, want) {
			t.Errorf("error = %q, want %q", message, want)
		}
	}
	if strings.Contains(message, "migration rolled back") {
		t.Errorf("error = %q, must not promise a full rollback", message)
	}
	if _, statErr := os.Stat(filepath.Join(project, filepath.FromSlash(".atlas/tmp/ok.md.new"))); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("removed .new still exists: %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(project, "zz-fail.md.new")); statErr != nil {
		t.Errorf("failed .new was removed: %v", statErr)
	}
	if len(result.Plan.RemoveNew) != 1 || result.Plan.RemoveNew[0] != ".atlas/tmp/ok.md.new" {
		t.Errorf("removed .new = %v, want the one already removed", result.Plan.RemoveNew)
	}
	restored, loadErr := state.Load(filepath.Join(project, ".atlas", "state.json"))
	if loadErr != nil {
		t.Fatalf("state.Load() error = %v", loadErr)
	}
	if restored.SchemaVersion != 1 {
		t.Errorf("state schema = %d, want the v1 rollback", restored.SchemaVersion)
	}
}

func TestMigrateCleansMatchingNewAndKeepsDivergent(t *testing.T) {
	project := t.TempDir()
	writeV1State(t, project, "configured", "docs")
	writeV1Manifest(t, project, "0.4.0", map[string]v1File{
		"AGENTS.md":               {Origin: "core", SHA256: content.Checksum([]byte("base\n")), Ownership: "managed"},
		"docs/note.md":            {Origin: "core", SHA256: content.Checksum([]byte("base note\n")), Ownership: "managed"},
		".atlas/scripts/tool.mjs": {Origin: "core", SHA256: content.Checksum([]byte("tool\n")), Ownership: "managed"},
	})
	writeProjectFile(t, project, "AGENTS.md", "base\n")
	writeProjectFile(t, project, "docs/note.md", "base note\n")
	writeProjectFile(t, project, ".atlas/scripts/tool.mjs", "tool\n")
	writeProjectFile(t, project, "AGENTS.md.new", "incoming\r\n")
	writeProjectFile(t, project, "docs/note.md.new", "different\n")
	writeProjectFile(t, project, ".atlas/scripts/tool.mjs.new", "tool v2\n")
	writeProjectFile(t, project, "orphan.md.new", "orphan\n")

	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, snapshot, "dev/AGENTS.md", "incoming\n")
	writeProjectFile(t, snapshot, "dev/docs/note.md", "incoming note\n")
	writeProjectFile(t, snapshot, "dev/orphan.md", "orphan\n")

	result, err := Migrate(MigrateRequest{Project: project, Snapshot: snapshot, Confirm: confirmMigration})
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	if len(result.Plan.RemoveNew) != 2 ||
		result.Plan.RemoveNew[0] != "AGENTS.md.new" ||
		result.Plan.RemoveNew[1] != "orphan.md.new" {
		t.Errorf("removed .new = %v, want the two matching files", result.Plan.RemoveNew)
	}
	if len(result.Plan.KeepNew) != 2 ||
		result.Plan.KeepNew[0] != ".atlas/scripts/tool.mjs.new" ||
		result.Plan.KeepNew[1] != "docs/note.md.new" {
		t.Errorf("kept .new = %v, want the two divergent files", result.Plan.KeepNew)
	}
	for _, rel := range result.Plan.RemoveNew {
		if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(rel))); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s still exists: %v", rel, err)
		}
	}
	for _, rel := range result.Plan.KeepNew {
		if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(rel))); err != nil {
			t.Errorf("%s was removed: %v", rel, err)
		}
	}

	manifest, err := state.LoadManifest(filepath.Join(project, ".atlas", "manifest.json"))
	if err != nil {
		t.Fatalf("LoadManifest() error = %v", err)
	}
	if entry := manifest.Files[".atlas/scripts/tool.mjs"]; entry.Layer != state.LayerOwned {
		t.Errorf("script layer = %q, want owned", entry.Layer)
	}
	if result.Plan.Scripts != 1 {
		t.Errorf("scripts = %d, want 1", result.Plan.Scripts)
	}

	writeProjectFile(t, project, ".atlas/profiles/node-scripts.yaml", "name: node-scripts\nstack:\n  language: \"TypeScript\"\n")
	report, err := Check(CheckRequest{Project: project})
	if err != nil {
		t.Fatalf("Check() after migration error = %v", err)
	}
	if report.Recommendations != 0 {
		t.Errorf("check recommendations = %d, want a green check: %+v", report.Recommendations, report)
	}
}

func TestMigrateActivatesHooks(t *testing.T) {
	project := initDiagnosticsRepo(t)
	writeV1State(t, project, "configured", "docs")
	writeV1Manifest(t, project, "0.4.0", map[string]v1File{
		"AGENTS.md": {Origin: "core", SHA256: content.Checksum([]byte("base\n")), Ownership: "managed"},
	})
	writeProjectFile(t, project, "AGENTS.md", "base\n")

	result, err := Migrate(MigrateRequest{Project: project, Confirm: confirmMigration})
	if err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}
	status, err := hooks.Status(project)
	if err != nil {
		t.Fatalf("hooks.Status() error = %v", err)
	}
	if !status.Active || !status.GuardsDir || status.PathState != hooks.PathHarness {
		t.Errorf("hooks = %+v, want active with guards and core.hooksPath", status)
	}
	if !result.State.Hooks.Installed {
		t.Error("migration state did not record the active hooks")
	}
	if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(hooks.GuardsDir))); err != nil {
		t.Errorf("guards.d was not created: %v", err)
	}
}

func TestMigrateStopsOnIncompleteManifest(t *testing.T) {
	project := t.TempDir()
	writeV1State(t, project, "configured", "docs")
	writeV1Manifest(t, project, "0.4.0", map[string]v1File{
		"AGENTS.md": {Origin: "core", Ownership: "managed"},
	})
	stateBefore := readProjectFile(t, project, ".atlas/state.json")
	manifestBefore := readProjectFile(t, project, ".atlas/manifest.json")

	_, err := Migrate(MigrateRequest{Project: project, Confirm: confirmMigration})
	if err == nil {
		t.Fatal("Migrate() error = nil, want an incomplete manifest error")
	}
	if !strings.Contains(err.Error(), "reinstall") {
		t.Errorf("error = %q, want reinstall guidance", err)
	}
	assertNoMigrationWrites(t, project, stateBefore, manifestBefore)
}

func TestMigrateStopsOnContradictorySchemas(t *testing.T) {
	project := t.TempDir()
	writeV1Manifest(t, project, "0.4.0", map[string]v1File{
		"AGENTS.md": {Origin: "core", SHA256: content.Checksum([]byte("base\n")), Ownership: "owned"},
	})
	value := &state.State{SchemaVersion: state.SchemaVersion, EngineVersion: EngineVersion}
	if err := state.Save(filepath.Join(project, ".atlas", "state.json"), value); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}
	stateBefore := readProjectFile(t, project, ".atlas/state.json")
	manifestBefore := readProjectFile(t, project, ".atlas/manifest.json")

	_, err := Migrate(MigrateRequest{Project: project, Confirm: confirmMigration})
	if err == nil {
		t.Fatal("Migrate() error = nil, want a contradictory schema error")
	}
	assertNoMigrationWrites(t, project, stateBefore, manifestBefore)
}

func TestMigrateCancelledWritesNothing(t *testing.T) {
	project := t.TempDir()
	writeV1State(t, project, "configured", "docs")
	writeV1Manifest(t, project, "0.4.0", map[string]v1File{
		"AGENTS.md": {Origin: "core", SHA256: content.Checksum([]byte("base\n")), Ownership: "owned"},
	})
	writeProjectFile(t, project, "AGENTS.md", "base\n")
	stateBefore := readProjectFile(t, project, ".atlas/state.json")
	manifestBefore := readProjectFile(t, project, ".atlas/manifest.json")

	_, err := Migrate(MigrateRequest{
		Project: project,
		Confirm: func(MigratePlan) (bool, error) { return false, nil },
	})
	if !errors.Is(err, ErrMigrationCancelled) {
		t.Fatalf("Migrate() error = %v, want ErrMigrationCancelled", err)
	}
	assertNoMigrationWrites(t, project, stateBefore, manifestBefore)
}

type v1File struct {
	Origin    string
	SHA256    string
	Ownership string
}

func copyFixture(t *testing.T, project, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "workshop-v1", name))
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", name, err)
	}
	writeProjectFile(t, project, ".atlas/"+name, string(data))
	return data
}

func writeV1State(t *testing.T, project, status, docs string) {
	t.Helper()
	value := map[string]any{
		"bootstrap_version": 1,
		"template_version":  "0.4.0",
		"status":            status,
		"host":              "opencode",
		"host_source":       "env",
		"language":          map[string]string{"user": "es", "agent": "en"},
		"architecture":      map[string]string{"stance": "custom", "notes": ""},
		"profile":           "node-scripts",
		"stacks":            []map[string]string{{"id": "node-scripts"}},
		"packs":             []string{},
		"optional_agents":   []string{},
		"preferences":       map[string]string{},
		"docs":              map[string]any{"root": docs},
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent(state) error = %v", err)
	}
	writeProjectFile(t, project, ".atlas/state.json", string(data)+"\n")
}

func writeV1Manifest(t *testing.T, project, templateVersion string, files map[string]v1File) {
	t.Helper()
	raw := make(map[string]any, len(files))
	for path, file := range files {
		raw[path] = map[string]string{
			"origin": file.Origin, "sha256": file.SHA256, "ownership": file.Ownership,
		}
	}
	value := map[string]any{
		"template_version": templateVersion,
		"generated_at":     "2026-11-22T01:45:29Z",
		"files":            raw,
	}
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatalf("MarshalIndent(manifest) error = %v", err)
	}
	writeProjectFile(t, project, ".atlas/manifest.json", string(data)+"\n")
}

func assertBackup(t *testing.T, directory string, stateBytes, manifestBytes []byte) {
	t.Helper()
	for name, want := range map[string][]byte{"state.json": stateBytes, "manifest.json": manifestBytes} {
		got, err := os.ReadFile(filepath.Join(directory, name))
		if err != nil {
			t.Errorf("ReadFile(%s) error = %v", name, err)
			continue
		}
		if string(got) != string(want) {
			t.Errorf("backup %s differs from the original", name)
		}
	}
}

func assertNoMigrationWrites(t *testing.T, project, stateBefore, manifestBefore string) {
	t.Helper()
	if got := readProjectFile(t, project, ".atlas/state.json"); got != stateBefore {
		t.Error("state was written")
	}
	if got := readProjectFile(t, project, ".atlas/manifest.json"); got != manifestBefore {
		t.Error("manifest was written")
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas", "backups")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("backups were created: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(hooks.DispatcherPath))); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("dispatcher was written: %v", err)
	}
}
