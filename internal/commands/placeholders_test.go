package commands

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/content"
	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func TestCreateResolvesBundlePlaceholders(t *testing.T) {
	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\n{{ONE_LINE_DESCRIPTION}}\n\n{{STACK_SUMMARY}}\n{{TEST_COMMAND}}\n{{PACKAGE_BASE}}\n")
	writeProjectFile(t, snapshot, "dev/.atlas/profiles/go.yaml", `name: go
description: "Go project"
stack:
  language: "Go"
  runtime: "TBD"
  package_manager: "Go modules"
structure:
  source: "cmd/"
  tests: "."
commands:
  install: "N/A"
  build: "go build ./..."
  test: "go test ./..."
quality:
  crap_threshold: 6
qa:
  service_name: "N/A"
  app_port: ""
  health_path: ""
  metrics_path: ""
`)

	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	req := request(t, project, setup.Answers{})
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	data := readProjectFile(t, project, "AGENTS.md")
	for _, want := range []string{"# demo", "Demo project", "Go", "go test ./...", "example.com/demo"} {
		if !strings.Contains(data, want) {
			t.Errorf("AGENTS.md = %q, want %q", data, want)
		}
	}
	if strings.Contains(data, "{{") {
		t.Errorf("AGENTS.md has unresolved markers: %q", data)
	}
	manifest, err := state.LoadManifest(filepath.Join(project, ".atlas", "manifest.json"))
	if err != nil {
		t.Fatalf("LoadManifest() error = %v", err)
	}
	if entry := manifest.Files["AGENTS.md"]; entry.SHA256 != content.Checksum([]byte(data)) {
		t.Errorf("manifest hash = %q, want the resolved content hash", entry.SHA256)
	}
}

func TestCreateResolvesRoleSourceBeforeHostGeneration(t *testing.T) {
	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[],"roles":".atlas/agents"}`)
	writeProjectFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n")
	writeProjectFile(t, snapshot, "dev/.atlas/agents/engineer.md", "# engineer\n\nRun {{TEST_COMMAND}}.\n")
	writeProjectFile(t, snapshot, "dev/.atlas/profiles/go.yaml", `name: go
stack:
  language: "Go"
  runtime: "TBD"
  package_manager: "Go modules"
structure:
  source: "cmd/"
  tests: "."
commands:
  test: "go test ./..."
`)

	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	req := request(t, project, setup.Answers{})
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	data := readProjectFile(t, project, ".opencode/agents/engineer.md")
	if !strings.Contains(data, "go test ./...") || strings.Contains(data, "{{") {
		t.Errorf("generated role = %q, want the resolved command", data)
	}
	matches, err := filepath.Glob(filepath.Join(project, ".opencode", "agents", "engineer-*.md"))
	if err != nil {
		t.Fatalf("Glob(engineer) error = %v", err)
	}
	if len(matches) != 0 {
		t.Errorf("single-stack project generated suffixed engineers: %v", matches)
	}
}

func TestCreateStopsOnUnknownPlaceholderWithoutWriting(t *testing.T) {
	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, snapshot, "dev/AGENTS.md", "# {{NOPE}}\n")
	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	req := request(t, project, setup.Answers{})
	req.Snapshot = snapshot
	_, err := Create(req)
	if err == nil || !strings.Contains(err.Error(), "NOPE") || !strings.Contains(err.Error(), "AGENTS.md") {
		t.Fatalf("Create() error = %v, want file and marker", err)
	}
	if _, statErr := os.Stat(filepath.Join(project, "AGENTS.md")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("AGENTS.md was written: %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(project, ".atlas", "manifest.json")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("manifest was written: %v", statErr)
	}
}

func TestCreateRendersPendingDescriptionAsTBD(t *testing.T) {
	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\n{{ONE_LINE_DESCRIPTION}}\n")
	project := t.TempDir()
	st := resolvedState()
	st.Description = ""
	writeStateValue(t, project, st)
	req := request(t, project, setup.Answers{})
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	agents := readProjectFile(t, project, "AGENTS.md")
	if !strings.Contains(agents, "TBD") {
		t.Errorf("AGENTS.md = %q, want TBD for the pending description", agents)
	}
	written := readState(t, project)
	if written.Description != "" || !hasPending(written.Setup.Pending, setup.PendingDescription) {
		t.Errorf("state = %+v, want the description pending", written)
	}
}

func resolvedState() state.State {
	return state.State{
		SchemaVersion: state.SchemaVersion,
		EngineVersion: EngineVersion,
		Name:          "demo",
		Description:   "Demo project",
		Domain:        "Testing",
		BasePackage:   "example.com/demo",
		Bundles:       []string{"dev"},
		Setup:         state.Setup{Complete: true, Pending: []string{}},
		Host:          state.Host{ID: "opencode", Source: "flag", Evidence: []string{}},
		SpecEngine:    state.SpecEngine{ID: "none"},
		Language:      state.Language{CLI: "en", User: "en", Agent: "en"},
		Layout:        state.Layout{Docs: "docs"},
		Profile:       "go",
		Architecture:  state.Architecture{Stance: "custom"},
		Preferences:   map[string]string{"openspec_commands": "ask", "orchestration": "orchestrated"},
	}
}

func writeResolvedState(t *testing.T, project string, override state.State) {
	t.Helper()
	st := resolvedState()
	if override.Name != "" {
		st.Name = override.Name
	}
	if override.Description != "" {
		st.Description = override.Description
	}
	if override.Domain != "" {
		st.Domain = override.Domain
	}
	if override.BasePackage != "" {
		st.BasePackage = override.BasePackage
	}
	if override.Profile != "" {
		st.Profile = override.Profile
	}
	writeStateValue(t, project, st)
}

func writeStateValue(t *testing.T, project string, st state.State) {
	t.Helper()
	if err := state.Save(filepath.Join(project, ".atlas", "state.json"), &st); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}
}

func TestApplyDoesNotProcessOwnedContent(t *testing.T) {
	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n")
	writeProjectFile(t, snapshot, "dev/.atlas/profiles/go.yaml", `name: go
stack:
  language: "Go"
  runtime: "TBD"
  package_manager: "Go modules"
structure:
  source: "cmd/"
  tests: "."
commands:
  test: "go test ./..."
`)
	project := t.TempDir()
	writeResolvedState(t, project, state.State{})
	req := request(t, project, setup.Answers{})
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	writeProjectFile(t, project, "docs/note.md", "{{KEEP_ME}}\n")
	if _, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot}); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if got := readProjectFile(t, project, "docs/note.md"); got != "{{KEEP_ME}}\n" {
		t.Errorf("owned content = %q, want it untouched", got)
	}
}

func TestPlaceholderContextFillsToolSlots(t *testing.T) {
	st := state.State{Tools: state.Tools{LibsResearch: "context7"}}
	context, err := placeholderContext(t.TempDir(), nil, st)
	if err != nil {
		t.Fatalf("placeholderContext() error = %v", err)
	}
	want := map[string]string{
		state.SlotLibsResearch: "context7",
		state.SlotMemory:       "",
		state.SlotBrowser:      "",
		state.SlotIssues:       "",
	}
	if !reflect.DeepEqual(context.Tools, want) {
		t.Errorf("Tools = %v, want %v", context.Tools, want)
	}
}

func TestApplyRendersDeclaredToolsInPermissionsAndPlaceholders(t *testing.T) {
	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[],"roles":"roles"}`)
	writeProjectFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\nResearch with {{TOOL-LIBS-RESEARCH}}.\nMemory: {{TOOL-MEMORY}}.\n")
	writeProjectFile(t, snapshot, "dev/roles/analyst.md", "# analyst\n\n> Guide analysis.\n\nBody.\n")

	project := t.TempDir()
	st := resolvedState()
	st.Tools = state.Tools{LibsResearch: "context7"}
	writeStateValue(t, project, st)
	if _, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot}); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}

	agents := readProjectFile(t, project, "AGENTS.md")
	for _, want := range []string{"Research with context7.", "Memory: none configured."} {
		if !strings.Contains(agents, want) {
			t.Errorf("AGENTS.md = %q, want %q", agents, want)
		}
	}
	if strings.Contains(agents, "{{") {
		t.Errorf("AGENTS.md has unresolved placeholders: %q", agents)
	}

	adapter := readProjectFile(t, project, ".opencode/agents/analyst.md")
	wantFrontmatter := "---\ndescription: Guide analysis.\nmode: all\npermissions:\n" +
		"  - action: \"context7_*\"\n    resource: \"*\"\n    effect: allow\n" +
		"---\n\n# analyst\n"
	if !strings.HasPrefix(adapter, wantFrontmatter) {
		t.Errorf("analyst adapter = %q, want prefix %q", adapter, wantFrontmatter)
	}
}

func TestCreateWithIncompleteIdentityRendersTBD(t *testing.T) {
	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\n{{ONE_LINE_DESCRIPTION}}\n\n{{DOMAIN_SUMMARY}}\n")
	project := t.TempDir()
	req := request(t, project, setup.Answers{Host: "opencode"})
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	agents := readProjectFile(t, project, "AGENTS.md")
	if strings.Count(agents, "TBD") < 2 {
		t.Errorf("AGENTS.md = %q, want TBD for description and domain", agents)
	}
	written := readState(t, project)
	if !hasPending(written.Setup.Pending, setup.PendingDescription) || !hasPending(written.Setup.Pending, setup.PendingDomain) {
		t.Errorf("pending = %v, want description and domain", written.Setup.Pending)
	}
}

func TestApplyResolvesLayoutPlaceholders(t *testing.T) {
	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, snapshot, "dev/AGENTS.md",
		"docs={{DOCS_PATH}}\ncontext={{CONTEXT_PATH}}\ndecisions={{DECISIONS_PATH}}\nspecs={{SPECS_PATH}}\nchanges={{CHANGES_PATH}}\n{{DOCUMENT_MAP_TABLE}}\n")

	project := t.TempDir()
	st := resolvedState()
	st.SpecEngine = state.SpecEngine{ID: "openspec", Root: "openspec"}
	st.Layout = state.Layout{
		Docs:      "docs",
		Decisions: stringPointer("adr"),
		Specs:     stringPointer("openspec/specs"),
		Changes:   stringPointer("openspec/changes"),
	}
	writeStateValue(t, project, st)
	if _, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot}); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}

	agents := readProjectFile(t, project, "AGENTS.md")
	for _, want := range []string{
		"docs=docs",
		"context=docs/project-context.md",
		"decisions=adr",
		"specs=openspec/specs",
		"changes=openspec/changes",
		"| Behavior specifications | `openspec/specs` | N/A — no specs directory |",
		"| Change and evidence (`proposal`, `design`, `adr`, `tasks`, reports) | `openspec/changes/<change>/` | `openspec/changes/<change>/` (evidence only; no proposal, specs or tasks) |",
	} {
		if !strings.Contains(agents, want) {
			t.Errorf("AGENTS.md = %q, want %q", agents, want)
		}
	}
	if strings.Contains(agents, "{{") {
		t.Errorf("AGENTS.md has unresolved placeholders: %q", agents)
	}
}

func TestApplyNormalizesLegacyLayoutDefaults(t *testing.T) {
	snapshot := t.TempDir()
	writeProjectFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n")

	t.Run("openspec state without specs and changes", func(t *testing.T) {
		project := t.TempDir()
		st := resolvedState()
		st.SpecEngine = state.SpecEngine{ID: "openspec", Root: "openspec"}
		st.Layout = state.Layout{Docs: "docs"}
		writeStateValue(t, project, st)
		if _, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot}); err != nil {
			t.Fatalf("Apply() error = %v", err)
		}
		written := readState(t, project)
		if written.Layout.Specs == nil || *written.Layout.Specs != "openspec/specs" {
			t.Errorf("specs = %v, want openspec/specs", written.Layout.Specs)
		}
		if written.Layout.Changes == nil || *written.Layout.Changes != "openspec/changes" {
			t.Errorf("changes = %v, want openspec/changes", written.Layout.Changes)
		}
	})

	t.Run("none state without changes", func(t *testing.T) {
		project := t.TempDir()
		st := resolvedState()
		st.SpecEngine = state.SpecEngine{ID: "none"}
		st.Layout = state.Layout{Docs: "docs", Specs: stringPointer("openspec/specs")}
		writeStateValue(t, project, st)
		if _, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot}); err != nil {
			t.Fatalf("Apply() error = %v", err)
		}
		written := readState(t, project)
		if written.Layout.Specs != nil {
			t.Errorf("specs = %v, want absent without a spec engine", *written.Layout.Specs)
		}
		if written.Layout.Changes == nil || *written.Layout.Changes != "changes" {
			t.Errorf("changes = %v, want changes", written.Layout.Changes)
		}
	})
}

func stringPointer(value string) *string {
	return &value
}
