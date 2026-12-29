package state

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func sampleState(t *testing.T) *State {
	t.Helper()
	decisions := "adr/"
	return &State{
		SchemaVersion: SchemaVersion,
		EngineVersion: "0.6.0",
		Name:          "demo",
		Description:   "Demo project",
		Domain:        "Testing",
		BasePackage:   "example.com/demo",
		Bundles:       []string{"dev"},
		Setup:         Setup{Complete: false, Pending: []string{"docs", "decisions"}},
		Host: Host{
			ID:       "opencode",
			Source:   "env",
			Evidence: []string{"OPENCODE_SESSION_ID"},
		},
		SpecEngine:     SpecEngine{ID: "openspec", Root: "openspec"},
		Language:       Language{CLI: "es", User: "es", Agent: "en"},
		Layout:         Layout{Docs: "documentation/", Decisions: &decisions},
		Hooks:          Hooks{Installed: true},
		MaxParallel:    MaxParallelAuto,
		Content:        Content{BundleVersion: "0.6.0"},
		Profile:        "node-scripts",
		Stacks:         Stacks{{ID: "node-scripts", Profile: "node-scripts", Paths: []string{"."}}},
		Packs:          []string{},
		OptionalAgents: []string{},
		Architecture:   Architecture{Stance: "custom", Notes: "meta-workspace"},
		Tools:          Tools{LibsResearch: "context7", Memory: "engram"},
		Preferences:    map[string]string{"openspec": "ask"},
	}
}

func TestStateBundleVersionsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".atlas", "state.json")
	original := sampleState(t)
	original.Content.BundleVersions = map[string]string{"core": "0.6.1", "dev": "0.6.2"}
	if err := Save(path, original); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if loaded.Content.BundleVersion != "0.6.0" {
		t.Errorf("primary bundle version = %q, want 0.6.0", loaded.Content.BundleVersion)
	}
	if got, want := loaded.Content.BundleVersions, original.Content.BundleVersions; !reflect.DeepEqual(got, want) {
		t.Errorf("bundle versions = %v, want %v", got, want)
	}
}

func TestLoadV2WithoutBundleVersionsKeepsLegacyVersion(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	data := `{"schema_version":2,"engine_version":"0.6.0","content":{"bundle_version":"0.6.0"}}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if loaded.Content.BundleVersion != "0.6.0" {
		t.Errorf("bundle version = %q, want 0.6.0", loaded.Content.BundleVersion)
	}
	if loaded.Content.BundleVersions != nil {
		t.Errorf("bundle versions = %v, want nil for an old state", loaded.Content.BundleVersions)
	}
}

func TestManifestBundleVersionsRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".atlas", "manifest.json")
	original := sampleManifest(t)
	original.BundleVersions = map[string]string{"core": "0.6.1", "dev": "0.6.2"}
	if err := SaveManifest(path, original); err != nil {
		t.Fatalf("SaveManifest() error = %v", err)
	}
	loaded, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("LoadManifest() error = %v", err)
	}
	if !reflect.DeepEqual(loaded.BundleVersions, original.BundleVersions) {
		t.Errorf("manifest bundle versions = %v, want %v", loaded.BundleVersions, original.BundleVersions)
	}
}

func TestStateRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".atlas", "state.json")
	original := sampleState(t)

	if err := Save(path, original); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	got, err := json.Marshal(loaded)
	if err != nil {
		t.Fatalf("json.Marshal(loaded) error = %v", err)
	}
	want, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("json.Marshal(original) error = %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("round trip mismatch:\n got = %s\nwant = %s", got, want)
	}
}

func TestManifestRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".atlas", "manifest.json")
	original := sampleManifest(t)

	if err := SaveManifest(path, original); err != nil {
		t.Fatalf("SaveManifest() error = %v", err)
	}
	loaded, err := LoadManifest(path)
	if err != nil {
		t.Fatalf("LoadManifest() error = %v", err)
	}

	got, err := json.Marshal(loaded)
	if err != nil {
		t.Fatalf("json.Marshal(loaded) error = %v", err)
	}
	want, err := json.Marshal(original)
	if err != nil {
		t.Fatalf("json.Marshal(original) error = %v", err)
	}
	if string(got) != string(want) {
		t.Errorf("round trip mismatch:\n got = %s\nwant = %s", got, want)
	}
}

func TestSaveWritesSchemaV2WithCanonicalEmptyCollections(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".atlas", "state.json")
	if err := Save(path, &State{SchemaVersion: SchemaVersion}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if got := doc["schema_version"]; got != float64(SchemaVersion) {
		t.Errorf("schema_version = %v, want %d", got, SchemaVersion)
	}
	for _, key := range []string{"bundles", "stacks", "packs", "optional_agents"} {
		if _, ok := doc[key].([]any); !ok {
			t.Errorf("%s = %v, want an empty array", key, doc[key])
		}
	}
	if _, ok := doc["preferences"].(map[string]any); !ok {
		t.Errorf("preferences = %v, want an object", doc["preferences"])
	}
	tools, ok := doc["tools"].(map[string]any)
	if !ok {
		t.Fatalf("tools = %v, want an object", doc["tools"])
	}
	for _, key := range []string{"libs-research", "memory", "browser", "issues"} {
		if value, present := tools[key]; !present || value != "" {
			t.Errorf("tools.%s = %v (present %t), want an empty string", key, value, present)
		}
	}
	layout, ok := doc["layout"].(map[string]any)
	if !ok {
		t.Fatalf("layout = %v, want an object", doc["layout"])
	}
	if value, present := layout["decisions"]; !present || value != nil {
		t.Errorf("layout.decisions = %v (present %t), want an explicit null", value, present)
	}
	host, ok := doc["host"].(map[string]any)
	if !ok {
		t.Fatalf("host = %v, want an object", doc["host"])
	}
	if _, ok := host["evidence"].([]any); !ok {
		t.Errorf("host.evidence = %v, want an empty array", host["evidence"])
	}
	if strings.Contains(string(raw), `"bundles": null`) {
		t.Error("state contains a null collection")
	}
}

func TestLoadV2WithoutToolsLeavesThemEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	data := `{"schema_version":2,"engine_version":"0.6.0","name":"legacy"}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if loaded.Tools != (Tools{}) {
		t.Errorf("Tools = %+v, want all slots empty", loaded.Tools)
	}
}

func TestToolsRejectUnknownSlotWithClosedList(t *testing.T) {
	cases := []string{`{"search":"x"}`, `{"TOOL-SEARCH":"x"}`, `{"libs_research":"x"}`}
	for _, raw := range cases {
		t.Run(raw, func(t *testing.T) {
			var tools Tools
			err := json.Unmarshal([]byte(raw), &tools)
			if err == nil {
				t.Fatalf("UnmarshalJSON(%s) error = nil, want unknown slot", raw)
			}
			for _, slot := range ToolSlots {
				if !strings.Contains(err.Error(), slot) {
					t.Errorf("error = %q, want closed-list slot %q", err, slot)
				}
			}
		})
	}
}

func TestToolsRejectInvalidValues(t *testing.T) {
	cases := map[string]string{
		"newline":           `{"memory":"engram\nnext"}`,
		"tab":               `{"memory":"engram\tnext"}`,
		"placeholder open":  `{"memory":"{{TOOL}}"}`,
		"placeholder close": `{"memory":"tool}}"}`,
		"too long":          `{"memory":"` + strings.Repeat("a", 65) + `"}`,
		"null":              `{"memory":null}`,
		"number":            `{"memory":7}`,
	}
	for name, raw := range cases {
		t.Run(name, func(t *testing.T) {
			var tools Tools
			if err := json.Unmarshal([]byte(raw), &tools); err == nil {
				t.Errorf("UnmarshalJSON(%s) error = nil, want a validation error", raw)
			}
		})
	}
}

func TestToolsTrimValuesAndAcceptStateAndCanonicalKeys(t *testing.T) {
	var tools Tools
	if err := json.Unmarshal([]byte(`{"memory":"  engram  ","TOOL-BROWSER":"playwright"}`), &tools); err != nil {
		t.Fatalf("UnmarshalJSON() error = %v", err)
	}
	if tools.Memory != "engram" || tools.Browser != "playwright" {
		t.Errorf("Tools = %+v, want trimmed memory and browser", tools)
	}
}

func TestParseToolSlotAcceptsCanonicalAndStateKeys(t *testing.T) {
	cases := map[string]string{
		"TOOL-LIBS-RESEARCH": SlotLibsResearch,
		"tool-memory":        SlotMemory,
		"memory":             SlotMemory,
		"Browser":            SlotBrowser,
		"libs-research":      SlotLibsResearch,
		"issues":             SlotIssues,
	}
	for input, want := range cases {
		got, err := ParseToolSlot(input)
		if err != nil {
			t.Errorf("ParseToolSlot(%q) error = %v", input, err)
			continue
		}
		if got != want {
			t.Errorf("ParseToolSlot(%q) = %q, want %q", input, got, want)
		}
	}
	_, err := ParseToolSlot("nope")
	if err == nil {
		t.Fatal("ParseToolSlot(nope) error = nil, want an error")
	}
	for _, slot := range ToolSlots {
		if !strings.Contains(err.Error(), slot) {
			t.Errorf("ParseToolSlot error = %q, want closed-list slot %q", err, slot)
		}
	}
}

func TestToolsSetToolValidatesAndClears(t *testing.T) {
	var tools Tools
	if err := tools.SetTool(SlotMemory, "  engram  "); err != nil {
		t.Fatalf("SetTool() error = %v", err)
	}
	if tools.Memory != "engram" {
		t.Errorf("Memory = %q, want engram", tools.Memory)
	}
	if err := tools.SetTool("memory", ""); err != nil {
		t.Fatalf("SetTool(clear) error = %v", err)
	}
	if tools.Memory != "" {
		t.Errorf("Memory = %q, want cleared", tools.Memory)
	}
	if err := tools.SetTool("nope", "x"); err == nil {
		t.Error("SetTool(unknown) error = nil, want an error")
	}
	if err := tools.SetTool(SlotBrowser, "{{x}}"); err == nil {
		t.Error("SetTool(placeholder) error = nil, want an error")
	}
}

func TestLoadV2AcceptsLegacyStackStrings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	data := `{"schema_version":2,"engine_version":"0.6.0","stacks":["go","web"]}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(loaded.Stacks) != 2 {
		t.Fatalf("stacks = %v, want two objects", loaded.Stacks)
	}
	for index, want := range []string{"go", "web"} {
		if loaded.Stacks[index].ID != want || loaded.Stacks[index].Profile != want || loaded.Stacks[index].PrimaryPath() != "." {
			t.Errorf("stack[%d] = %+v, want id/profile %q at root", index, loaded.Stacks[index], want)
		}
	}
}

func TestLayoutSpecsAndChangesRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".atlas", "state.json")
	specs, changes := "openspec/specs", "openspec/changes"
	original := sampleState(t)
	original.Layout.Specs = &specs
	original.Layout.Changes = &changes
	if err := Save(path, original); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if loaded.Layout.Specs == nil || *loaded.Layout.Specs != specs {
		t.Errorf("specs = %v, want %q", loaded.Layout.Specs, specs)
	}
	if loaded.Layout.Changes == nil || *loaded.Layout.Changes != changes {
		t.Errorf("changes = %v, want %q", loaded.Layout.Changes, changes)
	}
}

func TestLayoutAbsentSpecsAndChangesSerializeAsNull(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".atlas", "state.json")
	if err := Save(path, &State{SchemaVersion: SchemaVersion}); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	layout, ok := doc["layout"].(map[string]any)
	if !ok {
		t.Fatalf("layout = %v, want an object", doc["layout"])
	}
	for _, key := range []string{"decisions", "specs", "changes"} {
		if value, present := layout[key]; !present || value != nil {
			t.Errorf("layout.%s = %v (present %t), want an explicit null", key, value, present)
		}
	}
}
