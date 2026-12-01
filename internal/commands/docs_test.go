package commands

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func docsSnapshot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeProjectFile(t, root, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[],"roles":".atlas/agents"}`)
	writeProjectFile(t, root, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\nSee `docs/project-context.md`, `docs/harness/en/QUICKSTART.md` and `.atlas/docs/en/README.md`.\n")
	writeProjectFile(t, root, "dev/docs/harness/en/QUICKSTART.md", "# Quickstart\n\nSee `docs/project-context.md` and `.atlas/docs/en/README.md`.\n")
	writeProjectFile(t, root, "dev/docs/project-context.md", "# Context\n\n{{PROJECT_NAME}}\n")
	return root
}

func TestCreateWithDocumentationLayoutRelocatesDocs(t *testing.T) {
	project := t.TempDir()
	req := request(t, project, setup.Answers{
		Host: "opencode", Name: "doc-app", Description: "Doc app", Domain: "Testing",
		BasePackage: "N/A", Docs: "documentation", NoDecisions: true, Bundles: []string{"dev"},
	})
	req.Snapshot = docsSnapshot(t)

	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	for _, path := range []string{"documentation/harness/en/QUICKSTART.md", "documentation/project-context.md"} {
		if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(path))); err != nil {
			t.Errorf("%s was not relocated: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(project, "docs")); !os.IsNotExist(err) {
		t.Errorf("docs/ was created despite the documentation layout: %v", err)
	}
	agents := readProjectFile(t, project, "AGENTS.md")
	for _, marker := range []string{"documentation/project-context.md", "documentation/harness/en/QUICKSTART.md", ".atlas/docs/en/README.md"} {
		if !strings.Contains(agents, marker) {
			t.Errorf("AGENTS.md = %q, want %q", agents, marker)
		}
	}
	if strings.Contains(agents, "`docs/project-context.md`") || strings.Contains(agents, "`docs/harness") {
		t.Errorf("AGENTS.md still points to docs/: %q", agents)
	}
	guide := readProjectFile(t, project, "documentation/harness/en/QUICKSTART.md")
	if !strings.Contains(guide, "documentation/project-context.md") || !strings.Contains(guide, ".atlas/docs/en/README.md") {
		t.Errorf("guide = %q, want relocated project paths and preserved engine docs", guide)
	}
	contextEntry, ok := readManifestFile(t, project, "documentation/project-context.md")
	if !ok || contextEntry.Layer != state.LayerOwned {
		t.Errorf("project context entry = %+v, want owned", contextEntry)
	}
	if got := readProjectFile(t, project, "documentation/project-context.md"); !strings.Contains(got, "doc-app") {
		t.Errorf("project context = %q, want the resolved project name", got)
	}
}

func TestConfigureMovesOwnedProjectContextWhenDocsChange(t *testing.T) {
	project := t.TempDir()
	snapshot := docsSnapshot(t)
	createRequest := request(t, project, setup.Answers{
		Host: "opencode", Name: "doc-app", Description: "Doc app", Domain: "Testing",
		BasePackage: "N/A", Docs: "docs", NoDecisions: true, Bundles: []string{"dev"},
	})
	createRequest.Snapshot = snapshot
	if _, err := Create(createRequest); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	const adopted = "# Context\n\nAdopter-specific rules.\n"
	writeProjectFile(t, project, "docs/project-context.md", adopted)

	configureRequest := request(t, project, setup.Answers{Docs: "documentation"})
	configureRequest.Snapshot = snapshot
	if _, err := Configure(configureRequest); err != nil {
		t.Fatalf("Configure() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "docs", "project-context.md")); !os.IsNotExist(err) {
		t.Errorf("old project context still exists: %v", err)
	}
	if got := readProjectFile(t, project, "documentation/project-context.md"); got != adopted {
		t.Errorf("new project context = %q, want the adopter content", got)
	}
	agents := readProjectFile(t, project, "AGENTS.md")
	if !strings.Contains(agents, "documentation/project-context.md") {
		t.Errorf("AGENTS.md = %q, want the relocated reference", agents)
	}
	entry, ok := readManifestFile(t, project, "documentation/project-context.md")
	if !ok || entry.Layer != state.LayerOwned {
		t.Errorf("new context entry = %+v, want owned", entry)
	}
	if _, ok := readManifestFile(t, project, "docs/project-context.md"); ok {
		t.Error("old project context entry was not dropped")
	}
	report, err := Check(CheckRequest{Project: project, Snapshot: snapshot})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if report.ContextMissing != "" {
		t.Errorf("context missing = %q, want none after the move", report.ContextMissing)
	}
}

func TestConfigureSeedsProjectContextWhenDocsAreEnabled(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	snapshot := docsSnapshot(t)
	createRequest := request(t, project, setup.Answers{
		Host: "opencode", Name: "doc-app", Description: "Doc app", Domain: "Testing",
		BasePackage: "N/A", NoDocs: true, NoDecisions: true, Bundles: []string{"dev"},
		ContentLanguage: "en",
	})
	createRequest.Snapshot = snapshot
	if _, err := Create(createRequest); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "docs", "project-context.md")); !os.IsNotExist(err) {
		t.Fatalf("project context exists before docs are enabled: %v", err)
	}

	configureRequest := request(t, project, setup.Answers{Docs: "docs", Decisions: "adr"})
	configureRequest.Snapshot = snapshot
	if _, err := Configure(configureRequest); err != nil {
		t.Fatalf("Configure() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "docs", "project-context.md")); err != nil {
		t.Errorf("project context was not seeded: %v", err)
	}
	entry, ok := readManifestFile(t, project, "docs/project-context.md")
	if !ok || entry.Layer != state.LayerOwned {
		t.Errorf("entry = %+v, want owned", entry)
	}
	report, err := Check(CheckRequest{Project: project, Snapshot: snapshot})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if report.ContextMissing != "" || report.Recommendations != 0 {
		t.Errorf("check = %+v, want a green project", report)
	}
}

func TestConfigureValidatesBeforeMovingContext(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	snapshot := docsSnapshot(t)
	createRequest := request(t, project, setup.Answers{
		Host: "opencode", Name: "doc-app", Description: "Doc app", Domain: "Testing",
		BasePackage: "N/A", Docs: "docs", NoDecisions: true, Bundles: []string{"dev"},
	})
	createRequest.Snapshot = snapshot
	if _, err := Create(createRequest); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	const adopted = "# Context\n\nAdopter content.\n"
	writeProjectFile(t, project, "docs/project-context.md", adopted)

	configureRequest := request(t, project, setup.Answers{
		Docs: "documentation", Profile: "missing-profile",
	})
	configureRequest.Snapshot = snapshot
	configureRequest.Answers.Stacks = []setup.StackAnswer{{ID: "go", Path: "."}}
	if _, err := Configure(configureRequest); err == nil {
		t.Fatal("Configure() error = nil, want the missing profile")
	}
	if got := readProjectFile(t, project, "docs/project-context.md"); got != adopted {
		t.Errorf("old context = %q, want it untouched", got)
	}
	if _, err := os.Stat(filepath.Join(project, "documentation", "project-context.md")); !os.IsNotExist(err) {
		t.Errorf("context moved despite the validation error: %v", err)
	}
	written := readState(t, project)
	if written.Layout.Docs != "docs" {
		t.Errorf("docs = %q, want the original route", written.Layout.Docs)
	}
	report, err := Check(CheckRequest{Project: project, Snapshot: snapshot})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if report.ContextMissing != "" {
		t.Errorf("context missing = %q, want none", report.ContextMissing)
	}
}

func TestConfigureRestoresContextWhenLaterStepFails(t *testing.T) {
	project := t.TempDir()
	snapshot := docsSnapshot(t)
	createRequest := request(t, project, setup.Answers{
		Host: "opencode", Name: "doc-app", Description: "Doc app", Domain: "Testing",
		BasePackage: "N/A", Docs: "docs", NoDecisions: true, Bundles: []string{"dev"},
	})
	createRequest.Snapshot = snapshot
	if _, err := Create(createRequest); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	const adopted = "# Context\n\nAdopter content.\n"
	writeProjectFile(t, project, "docs/project-context.md", adopted)
	writeProjectFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\n{{NOPE}}\n")

	configureRequest := request(t, project, setup.Answers{Docs: "documentation"})
	configureRequest.Snapshot = snapshot
	if _, err := Configure(configureRequest); err == nil {
		t.Fatal("Configure() error = nil, want the unknown placeholder")
	}
	if got := readProjectFile(t, project, "docs/project-context.md"); got != adopted {
		t.Errorf("old context = %q, want it restored", got)
	}
	if _, err := os.Stat(filepath.Join(project, "documentation", "project-context.md")); !os.IsNotExist(err) {
		t.Errorf("moved context survived the failed configure: %v", err)
	}
	if written := readState(t, project); written.Layout.Docs != "docs" {
		t.Errorf("docs = %q, want the original route", written.Layout.Docs)
	}
}

func TestDryRunDoesNotMoveProjectContext(t *testing.T) {
	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	writeProjectFile(t, project, "docs/project-context.md", "# Context\n\nAdopter content.\n")
	existing := readState(t, project)
	st := *existing
	st.Layout.Docs = "documentation"

	if _, err := deploy(project, ownedSnapshot(t), existing, nil, st, nil, []string{"dev"}, "", false, true, seedOptions{ProjectContext: true}, false); err != nil {
		t.Fatalf("deploy() dry-run error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "docs", "project-context.md")); err != nil {
		t.Errorf("dry-run moved the old context: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "documentation", "project-context.md")); !os.IsNotExist(err) {
		t.Errorf("dry-run wrote the new context: %v", err)
	}
}

func TestConfigureNoDocsReportsStrandedContext(t *testing.T) {
	project := t.TempDir()
	snapshot := docsSnapshot(t)
	createRequest := request(t, project, setup.Answers{
		Host: "opencode", Name: "doc-app", Description: "Doc app", Domain: "Testing",
		BasePackage: "N/A", Docs: "docs", NoDecisions: true, Bundles: []string{"dev"},
	})
	createRequest.Snapshot = snapshot
	if _, err := Create(createRequest); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	configureRequest := request(t, project, setup.Answers{NoDocs: true})
	configureRequest.Snapshot = snapshot
	result, err := Configure(configureRequest)
	if err != nil {
		t.Fatalf("Configure() error = %v", err)
	}
	if result.StrandedContext != "docs/project-context.md" {
		t.Errorf("stranded = %q, want the old project context", result.StrandedContext)
	}
	if _, err := os.Stat(filepath.Join(project, "docs", "project-context.md")); err != nil {
		t.Errorf("project context was removed: %v", err)
	}
	report, err := Check(CheckRequest{Project: project, Snapshot: snapshot})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if report.StrandedContext != "docs/project-context.md" || report.Recommendations == 0 {
		t.Errorf("check = %+v, want the stranded context finding", report)
	}
}

func TestCheckAndDoctorReportMissingProjectContext(t *testing.T) {
	project := t.TempDir()
	snapshot := docsSnapshot(t)
	req := request(t, project, setup.Answers{
		Host: "opencode", Name: "doc-app", Description: "Doc app", Domain: "Testing",
		BasePackage: "N/A", Docs: "docs", NoDecisions: true, Bundles: []string{"dev"},
	})
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := os.Remove(filepath.Join(project, "docs", "project-context.md")); err != nil {
		t.Fatalf("Remove(project-context) error = %v", err)
	}

	check, err := Check(CheckRequest{Project: project, Snapshot: snapshot})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if check.ContextMissing != "docs/project-context.md" || check.Recommendations == 0 {
		t.Errorf("check = %+v, want the missing project context", check)
	}
	doctor, err := Doctor(DoctorRequest{Project: project, Snapshot: snapshot, Getenv: emptyEnv})
	if err != nil {
		t.Fatalf("Doctor() error = %v", err)
	}
	if doctor.ContextMissing != "docs/project-context.md" || doctor.NextAction != "apply" {
		t.Errorf("doctor = %+v, want the missing context and next apply", doctor)
	}
}

func TestCreateWithoutDocsRouteOmitsHarnessDocs(t *testing.T) {
	project := t.TempDir()
	req := request(t, project, setup.Answers{
		Host: "opencode", Name: "no-docs", Description: "No docs", Domain: "Testing",
		BasePackage: "N/A", NoDocs: true, NoDecisions: true, Bundles: []string{"dev"},
	})
	req.Snapshot = docsSnapshot(t)

	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	for _, path := range []string{"docs/harness/en/QUICKSTART.md", "docs/project-context.md", "documentation/harness/en/QUICKSTART.md", "documentation/project-context.md"} {
		if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(path))); !os.IsNotExist(err) {
			t.Errorf("%s was published without a docs route: %v", path, err)
		}
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); err != nil {
		t.Errorf("AGENTS.md was not published: %v", err)
	}
}
