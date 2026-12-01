package commands

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

const openCodeTemplate = `{"$schema":"https://opencode.ai/config.json","instructions":["./AGENTS.md"],"default_agent":"analyst","mcp":{"context7":{"type":"remote","url":"https://mcp.context7.com/mcp","enabled":true}}}`

func configSnapshot(t *testing.T, templatePath, template string) string {
	t.Helper()
	root := t.TempDir()
	writeProjectFile(t, root, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeProjectFile(t, root, "dev/AGENTS.md", "# Contract\n")
	if templatePath != "" {
		writeProjectFile(t, root, "dev/"+templatePath, template)
	}
	return root
}

func TestCreateCreatesHostConfigAsOwned(t *testing.T) {
	project := t.TempDir()
	req := request(t, project, setup.Answers{Host: "opencode"})
	req.Snapshot = configSnapshot(t, ".atlas/hosts/opencode/opencode.json", openCodeTemplate)

	result, err := Create(req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got := readProjectFile(t, project, "opencode.json"); got != openCodeTemplate {
		t.Errorf("opencode.json = %q, want the template", got)
	}
	entry, ok := readManifestFile(t, project, "opencode.json")
	if !ok || entry.Layer != state.LayerOwned || entry.Origin != "host:opencode" {
		t.Errorf("entry = %+v, want owned host config", entry)
	}
	if !hasConfigNote(result.ConfigNotes, "opencode.json", "created") {
		t.Errorf("config notes = %+v, want created", result.ConfigNotes)
	}
}

func TestCreatePreservesHostConfigAndReportsMissingKeys(t *testing.T) {
	project := t.TempDir()
	existing := `{"instructions":["./AGENTS.md"]}` + "\n"
	writeProjectFile(t, project, "opencode.json", existing)
	req := request(t, project, setup.Answers{Host: "opencode"})
	req.Snapshot = configSnapshot(t, ".atlas/hosts/opencode/opencode.json", openCodeTemplate)

	result, err := Create(req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got := readProjectFile(t, project, "opencode.json"); got != existing {
		t.Errorf("opencode.json = %q, want the adopter bytes preserved", got)
	}
	note := findConfigNote(result.ConfigNotes, "opencode.json")
	if note == nil || note.Status != "preserved" {
		t.Fatalf("config notes = %+v, want preserved", result.ConfigNotes)
	}
	for _, key := range []string{"$schema", "default_agent", "mcp"} {
		if !slices.Contains(note.Missing, key) {
			t.Errorf("missing keys = %v, want %q", note.Missing, key)
		}
	}
	entry, ok := readManifestFile(t, project, "opencode.json")
	if !ok || entry.Layer != state.LayerOwned {
		t.Errorf("entry = %+v, want owned", entry)
	}

	if _, err := Apply(ApplyRequest{Project: project, Snapshot: req.Snapshot, Prune: true}); err != nil {
		t.Fatalf("pruning Apply() error = %v", err)
	}
	if got := readProjectFile(t, project, "opencode.json"); got != existing {
		t.Errorf("opencode.json after prune = %q, want it untouched", got)
	}
}

func TestCreateCreatesCursorConfigFromTemplate(t *testing.T) {
	project := t.TempDir()
	template := `{"mcpServers":{"context7":{"url":"https://mcp.context7.com/mcp"}}}`
	req := request(t, project, setup.Answers{Host: "cursor"})
	req.Snapshot = configSnapshot(t, ".atlas/hosts/cursor/mcp.json", template)

	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if got := readProjectFile(t, project, ".cursor/mcp.json"); got != template {
		t.Errorf(".cursor/mcp.json = %q, want the template", got)
	}
}

func TestCreateReportsMissingHostConfigTemplate(t *testing.T) {
	project := t.TempDir()
	req := request(t, project, setup.Answers{Host: "claude"})
	req.Snapshot = configSnapshot(t, "", "")

	result, err := Create(req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".mcp.json")); !os.IsNotExist(err) {
		t.Errorf(".mcp.json was created without a template: %v", err)
	}
	if !hasConfigNote(result.ConfigNotes, ".mcp.json", "missing_template") {
		t.Errorf("config notes = %+v, want missing_template", result.ConfigNotes)
	}
}

func hasConfigNote(notes []ConfigNote, path, status string) bool {
	note := findConfigNote(notes, path)
	return note != nil && note.Status == status
}

func findConfigNote(notes []ConfigNote, path string) *ConfigNote {
	for index := range notes {
		if notes[index].Path == path {
			return &notes[index]
		}
	}
	return nil
}

func TestConfigNoteMissingKeysAreStable(t *testing.T) {
	missing, err := missingJSONKeys([]byte(openCodeTemplate), []byte(`{"mcp":{"context7":{}}}`))
	if err != nil {
		t.Fatalf("missingJSONKeys() error = %v", err)
	}
	joined := strings.Join(missing, ",")
	for _, key := range []string{"$schema", "instructions", "default_agent", "mcp.context7.type", "mcp.context7.url", "mcp.context7.enabled"} {
		if !strings.Contains(joined, key) {
			t.Errorf("missing = %v, want %q", missing, key)
		}
	}
}
