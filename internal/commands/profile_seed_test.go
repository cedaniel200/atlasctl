package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/content"
	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

const stackSnapshotAgents = "# {{PROJECT_NAME}}\n\n{{STACK_SUMMARY}}\n\n{{STACKS_TABLE}}\n\n{{TEST_COMMAND}}\n"

func stackSnapshot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeProjectFile(t, root, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, root, "dev/AGENTS.md", stackSnapshotAgents)
	return root
}

func fullStackAnswers() setup.Answers {
	return setup.Answers{
		Host:        "opencode",
		Name:        "demo",
		Description: "Demo project",
		Domain:      "Testing",
		BasePackage: "N/A",
		Docs:        "docs",
		NoDecisions: true,
		Bundles:     []string{"dev"},
	}
}

func validProfile(name, language string) string {
	return "name: " + name + "\n" +
		"stack:\n" +
		"  language: \"" + language + "\"\n" +
		"  runtime: \"TBD\"\n" +
		"  package_manager: \"TBD\"\n" +
		"structure:\n" +
		"  source: \".\"\n" +
		"  tests: \".\"\n" +
		"commands:\n" +
		"  test: \"custom test\"\n"
}

func TestCreateSeedsDetectedProfileAsOwned(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	req := request(t, project, fullStackAnswers())
	req.Snapshot = stackSnapshot(t)

	result, err := Create(req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result.SeededProfile != "created" {
		t.Errorf("SeededProfile = %q, want created", result.SeededProfile)
	}

	data := readProjectFile(t, project, ".atlas/profiles/go.yaml")
	for _, want := range []string{"name: go", `language: "Go"`, `test: "TBD"`} {
		if !strings.Contains(data, want) {
			t.Errorf("profile = %q, want %q", data, want)
		}
	}
	agents := readProjectFile(t, project, "AGENTS.md")
	for _, want := range []string{"# demo", "| `go` |", "TBD"} {
		if !strings.Contains(agents, want) {
			t.Errorf("AGENTS.md = %q, want %q", agents, want)
		}
	}

	entry, ok := readManifestFile(t, project, ".atlas/profiles/go.yaml")
	if !ok {
		t.Fatal("the manifest does not track the seeded profile")
	}
	if entry.Layer != state.LayerOwned || entry.Origin != "profile" || entry.Bundle != "dev" {
		t.Errorf("entry = %+v, want owned project data", entry)
	}
	if entry.SHA256 != content.Checksum([]byte(data)) {
		t.Errorf("entry hash = %q, want the profile hash", entry.SHA256)
	}
}

func TestCreatePreservesExistingDetectedProfile(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	existing := validProfile("go", "Go") + "# edited by the adopter\n"
	writeProjectFile(t, project, ".atlas/profiles/go.yaml", existing)
	req := request(t, project, fullStackAnswers())
	req.Snapshot = stackSnapshot(t)

	result, err := Create(req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result.SeededProfile != "preserved" {
		t.Errorf("SeededProfile = %q, want preserved", result.SeededProfile)
	}
	if got := readProjectFile(t, project, ".atlas/profiles/go.yaml"); got != existing {
		t.Errorf("profile = %q, want it untouched", got)
	}
	if _, ok := readManifestFile(t, project, ".atlas/profiles/go.yaml"); ok {
		t.Error("a preserved profile was claimed in the manifest")
	}
}

func TestCreateDoesNotSeedWithExplicitProfile(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	writeProjectFile(t, project, ".atlas/profiles/custom.yaml", validProfile("custom", "Rust"))
	answers := fullStackAnswers()
	answers.Profile = "custom"
	req := request(t, project, answers)
	req.Snapshot = stackSnapshot(t)

	result, err := Create(req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if result.SeededProfile != "" {
		t.Errorf("SeededProfile = %q, want empty with an explicit profile", result.SeededProfile)
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas", "profiles", "go.yaml")); !os.IsNotExist(err) {
		t.Errorf("the detected profile was seeded despite --profile: %v", err)
	}
	if got := readProjectFile(t, project, "AGENTS.md"); !strings.Contains(got, "Rust") {
		t.Errorf("AGENTS.md = %q, want the explicit profile", got)
	}
}

func TestCreateWithoutDetectedProfileKeepsFailingOnStackMarker(t *testing.T) {
	project := t.TempDir()
	req := request(t, project, fullStackAnswers())
	req.Snapshot = stackSnapshot(t)

	_, err := Create(req)
	if err == nil || !strings.Contains(err.Error(), "STACK_SUMMARY") {
		t.Fatalf("Create() error = %v, want the missing stack marker", err)
	}
	if _, statErr := os.Stat(filepath.Join(project, ".atlas", "profiles")); !os.IsNotExist(statErr) {
		t.Errorf("a profile was invented without a detected stack: %v", statErr)
	}
}

func TestApplyKeepsSeededProfileAsOwned(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	snapshot := stackSnapshot(t)
	req := request(t, project, fullStackAnswers())
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	seeded := readProjectFile(t, project, ".atlas/profiles/go.yaml")
	writeProjectFile(t, project, ".atlas/profiles/go.yaml", seeded+"# edited by the adopter\n")

	for attempt := 0; attempt < 2; attempt++ {
		if _, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot, Prune: true}); err != nil {
			t.Fatalf("Apply() attempt %d error = %v", attempt+1, err)
		}
	}
	if got := readProjectFile(t, project, ".atlas/profiles/go.yaml"); got != seeded+"# edited by the adopter\n" {
		t.Errorf("profile = %q, want it untouched", got)
	}
	entry, ok := readManifestFile(t, project, ".atlas/profiles/go.yaml")
	if !ok || entry.Layer != state.LayerOwned {
		t.Errorf("entry = %+v, want it tracked as owned", entry)
	}
}

func TestCheckDoesNotReportSeededProfileAsDrift(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	req := request(t, project, fullStackAnswers())
	req.Snapshot = stackSnapshot(t)
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	writeProjectFile(t, project, ".atlas/profiles/go.yaml", "name: go\nstack:\n  language: \"Go\"\n# edited\n")

	report, err := Check(CheckRequest{Project: project})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	for _, file := range report.Files {
		if file.Path == ".atlas/profiles/go.yaml" {
			t.Errorf("check reported the owned profile as drift: %+v", file)
		}
	}
}

func TestCreateRemovesSeededProfileWhenPlaceholdersFail(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\n{{ONE_LINE_DESCRIPTION}}\n\n{{STACK_SUMMARY}}\n")

	answers := fullStackAnswers()
	answers.Description = ""
	req := request(t, project, answers)
	req.Snapshot = snapshot
	if _, err := Create(req); err == nil || !strings.Contains(err.Error(), "ONE_LINE_DESCRIPTION") {
		t.Fatalf("Create() error = %v, want the missing description", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas", "profiles", "go.yaml")); !os.IsNotExist(err) {
		t.Errorf("the seeded profile survived a failed create: %v", err)
	}
}

func TestAdoptSeedsDetectedProfile(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	writeProjectFile(t, project, "src/app.go", "package app\n")
	req := request(t, project, fullStackAnswers())
	req.Snapshot = stackSnapshot(t)

	result, err := Adopt(req)
	if err != nil {
		t.Fatalf("Adopt() error = %v", err)
	}
	if result.SeededProfile != "created" {
		t.Errorf("SeededProfile = %q, want created", result.SeededProfile)
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas", "profiles", "go.yaml")); err != nil {
		t.Errorf("the detected profile was not seeded: %v", err)
	}
	if got := readProjectFile(t, project, "src/app.go"); got != "package app\n" {
		t.Errorf("adopter content = %q, want it untouched", got)
	}
}
