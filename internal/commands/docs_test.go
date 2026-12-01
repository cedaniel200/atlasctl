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
