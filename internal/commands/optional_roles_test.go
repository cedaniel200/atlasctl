package commands

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func optionalRolesSnapshot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeProjectFile(t, root, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[],"roles":".atlas/agents","optional_roles":["mentor","business-strategist"]}`)
	writeProjectFile(t, root, "dev/AGENTS.md", "# Contract\n")
	writeProjectFile(t, root, "dev/.atlas/agents/analyst.md", "# analyst\n\n> Guide.\n")
	writeProjectFile(t, root, "dev/.atlas/agents/mentor.md", "# mentor\n\n> Teach.\n")
	writeProjectFile(t, root, "dev/.atlas/agents/business-strategist.md", "# business-strategist\n\n> Business.\n")
	return root
}

func TestCreateRendersOnlyActivatedOptionalRoles(t *testing.T) {
	cases := map[string]struct {
		agents []string
		want   map[string]bool
	}{
		"empty": {
			agents: nil,
			want:   map[string]bool{"analyst": true, "mentor": false, "business-strategist": false},
		},
		"mentor": {
			agents: []string{"mentor"},
			want:   map[string]bool{"analyst": true, "mentor": true, "business-strategist": false},
		},
	}
	for name, testCase := range cases {
		t.Run(name, func(t *testing.T) {
			project := t.TempDir()
			st := resolvedState()
			st.OptionalAgents = testCase.agents
			writeStateValue(t, project, st)
			req := request(t, project, setup.Answers{Host: "opencode"})
			req.Snapshot = optionalRolesSnapshot(t)

			if _, err := Create(req); err != nil {
				t.Fatalf("Create() error = %v", err)
			}
			for role, present := range testCase.want {
				path := filepath.Join(project, ".opencode", "agents", role+".md")
				_, err := os.Stat(path)
				if present && err != nil {
					t.Errorf("adapter %s was not rendered: %v", role, err)
				}
				if !present && !os.IsNotExist(err) {
					t.Errorf("adapter %s was rendered without activation: %v", role, err)
				}
			}
		})
	}
}

func TestDeactivatingOptionalRoleRemovesAdapter(t *testing.T) {
	project := t.TempDir()
	st := resolvedState()
	st.OptionalAgents = []string{"mentor"}
	writeStateValue(t, project, st)
	snapshot := optionalRolesSnapshot(t)
	req := request(t, project, setup.Answers{Host: "opencode"})
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "mentor.md")); err != nil {
		t.Fatalf("mentor adapter was not rendered: %v", err)
	}

	current, err := state.Load(filepath.Join(project, ".atlas", "state.json"))
	if err != nil {
		t.Fatalf("state.Load() error = %v", err)
	}
	current.OptionalAgents = []string{}
	if err := state.Save(filepath.Join(project, ".atlas", "state.json"), current); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}
	if _, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot}); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "mentor.md")); !os.IsNotExist(err) {
		t.Errorf("mentor adapter survived deactivation: %v", err)
	}
	report, err := Check(CheckRequest{Project: project})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	for _, file := range report.Files {
		if file.Path == ".opencode/agents/mentor.md" {
			t.Errorf("check reported the deactivated adapter as drift: %+v", file)
		}
	}
}
