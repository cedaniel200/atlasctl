package commands

import (
	"slices"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/setup"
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

func TestConfigureLanguageUpdatesIntactBase(t *testing.T) {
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
	if got := readProjectFile(t, project, "AGENTS.md"); !strings.Contains(got, "Language: es") {
		t.Errorf("AGENTS.md = %q, want the new language", got)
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
