package commands

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func overrideSnapshot(t *testing.T, agents string) string {
	t.Helper()
	root := t.TempDir()
	writeProjectFile(t, root, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, root, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\nLanguage: {{LANGUAGE_USER}}\n\n"+agents)
	writeProjectFile(t, root, "dev/docs/project-context.md", "# Context\n")
	return root
}

func createForOverride(t *testing.T, project, snapshot string) {
	t.Helper()
	req := request(t, project, setup.Answers{Host: "opencode", Docs: "docs", NoDecisions: true, Bundles: []string{"dev"}})
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
}

func TestOverrideMarksBaseAndApplyKeepsIt(t *testing.T) {
	project := t.TempDir()
	snapshot := overrideSnapshot(t, "base v1\n")
	createForOverride(t, project, snapshot)
	before, ok := readManifestFile(t, project, "AGENTS.md")
	if !ok || before.Layer != state.LayerBase {
		t.Fatalf("AGENTS.md entry = %+v, want base", before)
	}
	writeProjectFile(t, project, "AGENTS.md", "adopted v1\n")

	result, err := Override(OverrideRequest{Project: project, Path: "AGENTS.md"})
	if err != nil {
		t.Fatalf("Override() error = %v", err)
	}
	if result.BaseSHA != before.SHA256 {
		t.Errorf("base sha = %q, want the old base %q", result.BaseSHA, before.SHA256)
	}
	entry, ok := readManifestFile(t, project, "AGENTS.md")
	if !ok || entry.Layer != state.LayerOverrides || entry.SHA256 != before.SHA256 {
		t.Errorf("entry = %+v, want overrides with the base sha", entry)
	}

	applied, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if got := readProjectFile(t, project, "AGENTS.md"); got != "adopted v1\n" {
		t.Errorf("AGENTS.md = %q, want the override preserved", got)
	}
	if len(applied.Report.Divergent) != 0 {
		t.Errorf("divergent = %v, want none", applied.Report.Divergent)
	}
	if _, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot, Prune: true}); err != nil {
		t.Fatalf("pruning Apply() error = %v", err)
	}
	if got := readProjectFile(t, project, "AGENTS.md"); got != "adopted v1\n" {
		t.Errorf("AGENTS.md after prune = %q, want the override preserved", got)
	}

	report, err := Check(CheckRequest{Project: project, Snapshot: snapshot})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if len(report.Overrides) != 1 || report.Overrides[0].Stale {
		t.Errorf("overrides = %+v, want one fresh override", report.Overrides)
	}
	for _, file := range report.Files {
		if file.Path == "AGENTS.md" {
			t.Errorf("check reported the override as drift: %+v", file)
		}
	}
}

func TestCheckWarnsStaleOverride(t *testing.T) {
	project := t.TempDir()
	snapshotV1 := overrideSnapshot(t, "base v1\n")
	createForOverride(t, project, snapshotV1)
	writeProjectFile(t, project, "AGENTS.md", "adopted v1\n")
	first, err := Override(OverrideRequest{Project: project, Path: "AGENTS.md"})
	if err != nil {
		t.Fatalf("Override() error = %v", err)
	}

	snapshotV2 := overrideSnapshot(t, "base v2\n")
	report, err := Check(CheckRequest{Project: project, Snapshot: snapshotV2})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if len(report.Overrides) != 1 {
		t.Fatalf("overrides = %+v, want one", report.Overrides)
	}
	override := report.Overrides[0]
	if !override.Stale || override.BaseSHA != first.BaseSHA || override.CurrentBaseSHA == first.BaseSHA {
		t.Errorf("override = %+v, want a stale base change", override)
	}
	if report.Recommendations == 0 {
		t.Error("check did not recommend reviewing the stale override")
	}
}

func TestApplyRestoresBaseWhenOverrideDeleted(t *testing.T) {
	project := t.TempDir()
	snapshot := overrideSnapshot(t, "base v1\n")
	createForOverride(t, project, snapshot)
	writeProjectFile(t, project, "AGENTS.md", "adopted v1\n")
	if _, err := Override(OverrideRequest{Project: project, Path: "AGENTS.md"}); err != nil {
		t.Fatalf("Override() error = %v", err)
	}
	if err := os.Remove(filepath.Join(project, "AGENTS.md")); err != nil {
		t.Fatalf("Remove(AGENTS.md) error = %v", err)
	}

	result, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if !slices.Contains(result.Report.Dropped, "AGENTS.md") {
		t.Errorf("dropped = %v, want AGENTS.md", result.Report.Dropped)
	}
	if !slices.Contains(result.Report.Updated, "AGENTS.md") {
		t.Errorf("updated = %v, want the restored base", result.Report.Updated)
	}
	if got := readProjectFile(t, project, "AGENTS.md"); !strings.Contains(got, "base v1") {
		t.Errorf("AGENTS.md = %q, want the base restored", got)
	}
	if entry, ok := readManifestFile(t, project, "AGENTS.md"); !ok || entry.Layer != state.LayerBase {
		t.Errorf("manifest entry = %+v, want base", entry)
	}
}

func TestOverrideErrors(t *testing.T) {
	if _, err := Override(OverrideRequest{Project: t.TempDir(), Path: "AGENTS.md"}); !errors.Is(err, ErrNotConfigured) {
		t.Errorf("Override() without state error = %v, want ErrNotConfigured", err)
	}

	project := t.TempDir()
	snapshot := overrideSnapshot(t, "base v1\n")
	createForOverride(t, project, snapshot)
	if _, err := Override(OverrideRequest{Project: project, Path: "missing.md"}); !errors.Is(err, ErrNotPublished) {
		t.Errorf("Override(missing) error = %v, want ErrNotPublished", err)
	}
	if _, err := Override(OverrideRequest{Project: project, Path: "docs/project-context.md"}); err == nil || !strings.Contains(err.Error(), "owned") {
		t.Errorf("Override(owned) error = %v, want an owned error", err)
	}
	if _, err := Override(OverrideRequest{Project: project, Path: ".atlas/hooks/pre-commit"}); err == nil || !strings.Contains(err.Error(), "generated") {
		t.Errorf("Override(generated) error = %v, want a generated error", err)
	}
}
