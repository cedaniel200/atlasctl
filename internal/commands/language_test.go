package commands

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func languageSnapshot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeProjectFile(t, root, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[],"roles":".atlas/agents"}`)
	writeProjectFile(t, root, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\nLanguage: {{LANGUAGE_USER}}\n")
	return root
}

func languageAnswers() setup.Answers {
	return setup.Answers{
		Host: "opencode", Name: "demo", Description: "Demo", Domain: "Testing",
		BasePackage: "N/A", Docs: "docs", NoDecisions: true, Bundles: []string{"dev"},
	}
}

func TestConfigureCLILanguageLeavesContentUntouched(t *testing.T) {
	project := t.TempDir()
	snapshot := languageSnapshot(t)
	createRequest := request(t, project, languageAnswers())
	createRequest.Snapshot = snapshot
	createRequest.LangSet = true
	createRequest.CLILanguage = "en"
	if _, err := Create(createRequest); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	configureRequest := request(t, project, setup.Answers{})
	configureRequest.Snapshot = snapshot
	configureRequest.LangSet = true
	configureRequest.CLILanguage = "es"
	if _, err := Configure(configureRequest); err != nil {
		t.Fatalf("Configure() error = %v", err)
	}
	if got := readProjectFile(t, project, "AGENTS.md"); !strings.Contains(got, "Language: en") {
		t.Errorf("AGENTS.md = %q, want the content language preserved", got)
	}
	written := readState(t, project)
	if written.Language.User != "en" || written.Language.CLI != "es" {
		t.Errorf("language = %+v, want content en and CLI es", written.Language)
	}
}

func TestConfigureContentLanguageUpdatesIntactBase(t *testing.T) {
	project := t.TempDir()
	snapshot := languageSnapshot(t)
	createRequest := request(t, project, languageAnswers())
	createRequest.Snapshot = snapshot
	createRequest.LangSet = true
	createRequest.CLILanguage = "en"
	if _, err := Create(createRequest); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	configureRequest := request(t, project, setup.Answers{ContentLanguage: "es"})
	configureRequest.Snapshot = snapshot
	configureRequest.LangSet = true
	configureRequest.CLILanguage = "en"
	if _, err := Configure(configureRequest); err != nil {
		t.Fatalf("Configure() error = %v", err)
	}
	if got := readProjectFile(t, project, "AGENTS.md"); !strings.Contains(got, "Language: es") {
		t.Errorf("AGENTS.md = %q, want the new content language", got)
	}
	written := readState(t, project)
	if written.Language.User != "es" || written.Language.CLI != "en" {
		t.Errorf("language = %+v, want content es and CLI en", written.Language)
	}
}

func TestConfigureCLILanguageKeepsPendingContentLanguage(t *testing.T) {
	project := t.TempDir()
	snapshot := languageSnapshot(t)
	createRequest := request(t, project, languageAnswers())
	createRequest.Snapshot = snapshot
	createRequest.LangSet = true
	createRequest.CLILanguage = "en"
	if _, err := Create(createRequest); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	// Simulate a migrated project whose content language was never declared.
	written := readState(t, project)
	written.Language.User = ""
	written.Setup.Pending = []string{setup.PendingLanguage}
	written.Setup.Complete = false
	if err := state.Save(filepath.Join(project, ".atlas", "state.json"), written); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}

	configureRequest := request(t, project, setup.Answers{})
	configureRequest.Snapshot = snapshot
	configureRequest.LangSet = true
	configureRequest.CLILanguage = "es"
	result, err := Configure(configureRequest)
	if err != nil {
		t.Fatalf("Configure(--lang) error = %v", err)
	}
	if got := readProjectFile(t, project, "AGENTS.md"); !strings.Contains(got, "Language: en") {
		t.Errorf("AGENTS.md = %q, want the content language untouched", got)
	}
	written = readState(t, project)
	if written.Language.User != "" || written.Language.CLI != "es" {
		t.Errorf("language = %+v, want CLI es and content unset", written.Language)
	}
	if !slices.Contains(result.Pending, setup.PendingLanguage) || !slices.Contains(written.Setup.Pending, setup.PendingLanguage) {
		t.Errorf("pending = %v, want the language question still pending", written.Setup.Pending)
	}

	contentRequest := request(t, project, setup.Answers{ContentLanguage: "es"})
	contentRequest.Snapshot = snapshot
	contentRequest.LangSet = true
	contentRequest.CLILanguage = "es"
	if _, err := Configure(contentRequest); err != nil {
		t.Fatalf("Configure(--content-lang) error = %v", err)
	}
	if got := readProjectFile(t, project, "AGENTS.md"); !strings.Contains(got, "Language: es") {
		t.Errorf("AGENTS.md = %q, want the explicit content language", got)
	}
	written = readState(t, project)
	if written.Language.User != "es" || slices.Contains(written.Setup.Pending, setup.PendingLanguage) {
		t.Errorf("state = %+v, want content es and no pending language", written)
	}
}

func TestConfigureLanguageKeepsAdopterEdit(t *testing.T) {
	project := t.TempDir()
	snapshot := languageSnapshot(t)
	createRequest := request(t, project, languageAnswers())
	createRequest.Snapshot = snapshot
	createRequest.LangSet = true
	createRequest.CLILanguage = "en"
	if _, err := Create(createRequest); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	writeProjectFile(t, project, "AGENTS.md", readProjectFile(t, project, "AGENTS.md")+"\nADOPTED EDIT\n")

	configureRequest := request(t, project, setup.Answers{})
	configureRequest.Snapshot = snapshot
	configureRequest.LangSet = true
	configureRequest.CLILanguage = "es"
	result, err := Configure(configureRequest)
	if err != nil {
		t.Fatalf("Configure() error = %v", err)
	}
	got := readProjectFile(t, project, "AGENTS.md")
	if !strings.Contains(got, "ADOPTED EDIT") {
		t.Errorf("AGENTS.md = %q, want the adopter edit preserved", got)
	}
	if result.Report == nil || !slices.Contains(result.Report.Divergent, "AGENTS.md") {
		t.Errorf("report = %+v, want AGENTS.md reported as divergent", result.Report)
	}
}
