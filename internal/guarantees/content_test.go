package guarantees

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/commands"
	"github.com/cedaniel200/atlasctl/internal/i18n"
	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

// TestEmbeddedBundlePublishesResolvedContent is the integration guarantee of
// 12.9: with a complete state and profile, create succeeds and the published
// content has no unresolved project marker. Documentation that illustrates the
// marker syntax and the owned project-context seed are excluded on purpose.
func TestEmbeddedBundlePublishesResolvedContent(t *testing.T) {
	project := t.TempDir()
	writeFile(t, project, ".atlas/profiles/engine.yaml", completeProfile)

	_, err := commands.Create(commands.Request{
		Project: project,
		Answers: setup.Answers{
			Host:        "opencode",
			Name:        "demo",
			Description: "Demo project",
			Domain:      "Testing",
			BasePackage: "example.com/demo",
			Docs:        "docs",
			NoDecisions: true,
			Bundles:     []string{"dev"},
			Profile:     "engine",
		},
		Getenv:      func(string) string { return "" },
		Catalog:     i18n.New(i18n.English),
		CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	manifest, err := state.LoadManifest(filepath.Join(project, ".atlas", "manifest.json"))
	if err != nil {
		t.Fatalf("LoadManifest() error = %v", err)
	}
	if len(manifest.Files) == 0 {
		t.Fatal("the manifest tracks no published files")
	}
	for path := range manifest.Files {
		if skipsMarkerCheck(path) {
			continue
		}
		data, err := os.ReadFile(filepath.Join(project, filepath.FromSlash(path)))
		if err != nil {
			t.Fatalf("ReadFile(%s) error = %v", path, err)
		}
		if bytes.Contains(data, []byte("{{")) {
			t.Errorf("published file %s still contains an unresolved marker", path)
		}
	}

	if got, err := os.Stat(filepath.Join(project, "AGENTS.md")); err != nil || got.Size() == 0 {
		t.Errorf("AGENTS.md was not published: %v", err)
	}
	if _, tracked := manifest.Files[".atlas/profiles/engine.yaml"]; tracked {
		t.Error("the project profile is tracked by apply, want project data")
	}
	if got := readProjectFile(t, project, ".atlas/profiles/engine.yaml"); got != completeProfile {
		t.Error("create changed the project profile")
	}
	if !strings.Contains(readProjectFile(t, project, "AGENTS.md"), "demo") {
		t.Error("AGENTS.md does not contain the project name")
	}
	agents := readProjectFile(t, project, "AGENTS.md")
	if !strings.Contains(agents, "| `engine` |") {
		t.Error("AGENTS.md does not list the active stack and profile")
	}
}

// skipsMarkerCheck lists published content that carries marker syntax as
// documentation or as an editable owned seed.
func skipsMarkerCheck(path string) bool {
	switch {
	case path == ".atlas/PLACEHOLDERS.md":
		return true
	case strings.HasPrefix(path, ".atlas/profiles/"):
		return true
	case strings.HasPrefix(path, ".atlas/packs/"):
		return true
	case path == "docs/harness/en/GLOSSARY.md", path == "docs/harness/es/GLOSSARY.md":
		// The glossary illustrates the marker syntax with a literal example.
		return true
	default:
		return false
	}
}

func readProjectFile(t *testing.T, project, relative string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(project, filepath.FromSlash(relative)))
	if err != nil {
		t.Fatalf("ReadFile(%s) error = %v", relative, err)
	}
	return string(data)
}

const completeProfile = `name: engine
description: "Engine test profile"
stack:
  language: "Go"
  runtime: "TBD"
  package_manager: "Go modules"
structure:
  source: "."
  tests: "."
commands:
  install: "N/A"
  build: "go build ./..."
  run: "N/A"
  test: "go test ./..."
  test_unit: "go test ./..."
  lint: "go vet ./..."
  lint_tests: "go vet ./..."
  typecheck: "N/A"
  static_analysis: "go vet ./..."
  quality: "go vet ./... && go test ./..."
  coverage: "go test ./... -cover"
  mutation: "N/A"
  crap: "TBD"
quality:
  crap_threshold: "6"
qa:
  service_name: "N/A"
  app_port: "N/A"
  health_path: "N/A"
  metrics_path: "N/A"
`
