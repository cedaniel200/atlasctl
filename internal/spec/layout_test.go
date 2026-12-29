package spec

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/state"
)

func ptr(value string) *string {
	return &value
}

func TestResolveLayoutReadsDeclaredPaths(t *testing.T) {
	resolved, err := ResolveLayout(state.Layout{
		Docs:      "documentation/",
		Decisions: ptr("decisions/"),
	})
	if err != nil {
		t.Fatalf("ResolveLayout() error = %v", err)
	}
	want := Layout{
		Docs:              "documentation",
		Decisions:         "decisions",
		DocsDeclared:      true,
		DecisionsDeclared: true,
	}
	if !reflect.DeepEqual(resolved, want) {
		t.Errorf("ResolveLayout() = %+v, want %+v", resolved, want)
	}
}

func TestResolveLayoutRecordsAbsentDecisions(t *testing.T) {
	resolved, err := ResolveLayout(state.Layout{Docs: "documentation/"})
	if err != nil {
		t.Fatalf("ResolveLayout() error = %v", err)
	}
	if !resolved.DocsDeclared || resolved.Docs != "documentation" {
		t.Errorf("docs = %+v, want the declared documentation/ route", resolved)
	}
	if resolved.DecisionsDeclared || resolved.Decisions != "" {
		t.Errorf("decisions = %+v, want an absent route", resolved)
	}

	project := t.TempDir()
	if _, err := os.Stat(filepath.Join(project, "adr")); !os.IsNotExist(err) {
		t.Errorf("a project without ADR received an adr directory: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "docs")); !os.IsNotExist(err) {
		t.Errorf("the resolver assumed a docs directory: %v", err)
	}
	entries, err := os.ReadDir(project)
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	if len(entries) != 0 {
		t.Errorf("the layout resolver created entries: %v", entries)
	}
}

func TestResolveLayoutAbsentRoutes(t *testing.T) {
	resolved, err := ResolveLayout(state.Layout{})
	if err != nil {
		t.Fatalf("ResolveLayout() error = %v", err)
	}
	if resolved.DocsDeclared || resolved.DecisionsDeclared {
		t.Errorf("resolved = %+v, want both routes absent", resolved)
	}
	if resolved.Docs != "" || resolved.Decisions != "" {
		t.Errorf("resolved = %+v, want no paths", resolved)
	}
}

func TestResolveLayoutEmptyDecisionPointerIsAbsent(t *testing.T) {
	resolved, err := ResolveLayout(state.Layout{Docs: "docs", Decisions: ptr("")})
	if err != nil {
		t.Fatalf("ResolveLayout() error = %v", err)
	}
	if !resolved.DocsDeclared || resolved.DecisionsDeclared {
		t.Errorf("resolved = %+v, want docs declared and decisions absent", resolved)
	}
}

func TestResolveLayoutReadsDeclaredSpecsAndChanges(t *testing.T) {
	resolved, err := ResolveLayout(state.Layout{
		Docs:    "docs",
		Specs:   ptr("openspec/specs/"),
		Changes: ptr("openspec/changes/"),
	})
	if err != nil {
		t.Fatalf("ResolveLayout() error = %v", err)
	}
	if !resolved.SpecsDeclared || resolved.Specs != "openspec/specs" {
		t.Errorf("specs = %+v, want the declared openspec/specs route", resolved)
	}
	if !resolved.ChangesDeclared || resolved.Changes != "openspec/changes" {
		t.Errorf("changes = %+v, want the declared openspec/changes route", resolved)
	}
}

func TestResolveLayoutRecordsAbsentSpecsAndChanges(t *testing.T) {
	resolved, err := ResolveLayout(state.Layout{Docs: "docs", Specs: ptr(""), Changes: nil})
	if err != nil {
		t.Fatalf("ResolveLayout() error = %v", err)
	}
	if resolved.SpecsDeclared || resolved.Specs != "" {
		t.Errorf("specs = %+v, want an absent route", resolved)
	}
	if resolved.ChangesDeclared || resolved.Changes != "" {
		t.Errorf("changes = %+v, want an absent route", resolved)
	}
}

func TestResolveLayoutRejectsInvalidPaths(t *testing.T) {
	cases := []struct {
		name   string
		layout state.Layout
	}{
		{"docs traversal", state.Layout{Docs: "../docs"}},
		{"docs absolute", state.Layout{Docs: "/docs"}},
		{"decisions traversal", state.Layout{Docs: "docs", Decisions: ptr("../adr")}},
		{"decisions absolute", state.Layout{Docs: "docs", Decisions: ptr("/adr")}},
		{"specs traversal", state.Layout{Docs: "docs", Specs: ptr("../specs")}},
		{"specs absolute", state.Layout{Docs: "docs", Specs: ptr("/specs")}},
		{"changes traversal", state.Layout{Docs: "docs", Changes: ptr("../changes")}},
		{"changes absolute", state.Layout{Docs: "docs", Changes: ptr("/changes")}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := ResolveLayout(testCase.layout)
			if err == nil {
				t.Fatal("ResolveLayout() error = nil, want an invalid path error")
			}
			if !strings.Contains(err.Error(), "spec: invalid ") {
				t.Errorf("error = %q, want the invalid path prefix", err)
			}
		})
	}
}
