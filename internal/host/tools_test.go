package host

import (
	"reflect"
	"strings"
	"testing"
)

func TestOpenCodeFrontmatterWithDeclaredTools(t *testing.T) {
	artifacts, err := (opencode{}).Artifacts(Input{
		Snapshot: fixtureSnapshot(t),
		Bundles:  []string{"dev"},
		Tools:    map[string]string{"TOOL-LIBS-RESEARCH": "context7"},
	})
	if err != nil {
		t.Fatalf("Artifacts() error = %v", err)
	}
	byPath := artifactsByPath(t, artifacts)
	analyst, ok := byPath[".opencode/agents/analyst.md"]
	if !ok {
		t.Fatal("analyst artifact was not generated")
	}
	want := "---\ndescription: Guide analysis.\nmode: all\npermissions:\n" +
		"  - action: \"context7_*\"\n    resource: \"*\"\n    effect: allow\n" +
		"---\n\n" + analystRole
	if string(analyst.Data) != want {
		t.Errorf("analyst data = %q, want %q", analyst.Data, want)
	}
}

func TestOpenCodeFrontmatterNormalizesSortsAndDedupesTools(t *testing.T) {
	artifacts, err := (opencode{}).Artifacts(Input{
		Snapshot: fixtureSnapshot(t),
		Bundles:  []string{"dev"},
		Tools: map[string]string{
			"TOOL-LIBS-RESEARCH": "my tool!",
			"TOOL-MEMORY":        "engram",
			"TOOL-BROWSER":       "context7",
			"TOOL-ISSUES":        "context7",
		},
	})
	if err != nil {
		t.Fatalf("Artifacts() error = %v", err)
	}
	byPath := artifactsByPath(t, artifacts)
	want := "---\ndescription: Guide analysis.\nmode: all\npermissions:\n" +
		"  - action: \"context7_*\"\n    resource: \"*\"\n    effect: allow\n" +
		"  - action: \"engram_*\"\n    resource: \"*\"\n    effect: allow\n" +
		"  - action: \"my_tool__*\"\n    resource: \"*\"\n    effect: allow\n" +
		"---\n\n" + analystRole
	if got := string(byPath[".opencode/agents/analyst.md"].Data); got != want {
		t.Errorf("analyst data = %q, want %q", got, want)
	}
}

func TestOpenCodeFrontmatterWithoutDeclaredToolsIsUnchanged(t *testing.T) {
	cases := map[string]map[string]string{
		"nil tools":   nil,
		"empty tools": {},
		"blank values": {
			"TOOL-MEMORY": "",
			"TOOL-ISSUES": "   ",
		},
	}
	want := "---\ndescription: Guide analysis.\nmode: all\n---\n\n" + analystRole
	for name, tools := range cases {
		t.Run(name, func(t *testing.T) {
			artifacts, err := (opencode{}).Artifacts(Input{
				Snapshot: fixtureSnapshot(t), Bundles: []string{"dev"}, Tools: tools,
			})
			if err != nil {
				t.Fatalf("Artifacts() error = %v", err)
			}
			if got := string(artifactsByPath(t, artifacts)[".opencode/agents/analyst.md"].Data); got != want {
				t.Errorf("analyst data = %q, want %q", got, want)
			}
		})
	}
}

func TestInputToolValuesAreSortedUniqueAndNonEmpty(t *testing.T) {
	input := Input{Tools: map[string]string{
		"a": " zeta ",
		"b": "",
		"c": "alpha",
		"d": "alpha",
		"e": "   ",
	}}
	got := input.ToolValues()
	want := []string{"alpha", "zeta"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ToolValues() = %v, want %v", got, want)
	}
}

func TestOtherHostsIgnoreDeclaredTools(t *testing.T) {
	tools := map[string]string{"TOOL-LIBS-RESEARCH": "context7", "TOOL-MEMORY": "engram"}
	claudeArtifacts, err := (claude{}).Artifacts(Input{
		Snapshot: fixtureSnapshot(t), Bundles: []string{"dev"}, Tools: tools,
	})
	if err != nil {
		t.Fatalf("claude Artifacts() error = %v", err)
	}
	claudeAnalyst := string(artifactsByPath(t, claudeArtifacts)[".claude/agents/analyst.md"].Data)
	wantClaude := "---\nname: analyst\ndescription: Guide analysis.\n---\n\n" + analystRole
	if claudeAnalyst != wantClaude {
		t.Errorf("claude analyst = %q, want %q", claudeAnalyst, wantClaude)
	}
	for _, artifact := range claudeArtifacts {
		if strings.Contains(string(artifact.Data), "permissions:") {
			t.Errorf("%s contains a permissions block, want none", artifact.Path)
		}
	}

	cursorArtifacts, err := (cursor{}).Artifacts(Input{
		Snapshot: fixtureSnapshot(t), Bundles: []string{"dev"}, Tools: tools,
	})
	if err != nil {
		t.Fatalf("cursor Artifacts() error = %v", err)
	}
	cursorAnalyst := string(artifactsByPath(t, cursorArtifacts)[".cursor/agents/analyst.md"].Data)
	wantCursor := "---\nname: analyst\ndescription: Guide analysis.\nmodel: inherit\n---\n\n" + analystRole
	if cursorAnalyst != wantCursor {
		t.Errorf("cursor analyst = %q, want %q", cursorAnalyst, wantCursor)
	}
	for _, artifact := range cursorArtifacts {
		if strings.Contains(string(artifact.Data), "permissions:") {
			t.Errorf("%s contains a permissions block, want none", artifact.Path)
		}
	}
}
