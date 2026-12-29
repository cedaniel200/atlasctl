package commands

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/content"
	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func stacksSnapshot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeProjectFile(t, root, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[],"roles":".atlas/agents"}`)
	writeProjectFile(t, root, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\n- **Stack:** {{STACK_SUMMARY}}\n\n{{STACKS_TABLE}}\n\n{{STACK_CONTEXT}}\n")
	writeProjectFile(t, root, "dev/.atlas/agents/engineer.md", "# engineer\n\n{{STACK_CONTEXT}}\n")
	writeProjectFile(t, root, "dev/.atlas/agents/analyst.md", "# analyst\n\n> Guide.\n")
	return root
}

func stackAnswers() setup.Answers {
	return setup.Answers{
		Host: "opencode", Name: "mono", Description: "Monorepo", Domain: "Testing",
		BasePackage: "N/A", Docs: "docs", NoDecisions: true, Bundles: []string{"dev"},
	}
}

func monorepo(t *testing.T) string {
	t.Helper()
	project := t.TempDir()
	writeProjectFile(t, project, "backend/go.mod", "module example/backend\n")
	writeProjectFile(t, project, "web/package.json", "{\"name\":\"web\"}\n")
	writeProjectFile(t, project, "mobile/build.gradle.kts", "")
	return project
}

func TestCreateMonorepoDeclaresThreeStacksAndAdapters(t *testing.T) {
	project := monorepo(t)
	answers := stackAnswers()
	answers.Stacks = []setup.StackAnswer{{ID: "mobile", Path: "mobile"}}
	req := request(t, project, answers)
	req.Snapshot = stacksSnapshot(t)

	result, err := Create(req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if len(result.State.Stacks) != 3 {
		t.Fatalf("stacks = %v, want three", result.State.Stacks)
	}
	want := map[string]struct{ profile, path string }{
		"backend": {"go", "backend"},
		"web":     {"node-scripts", "web"},
		"mobile":  {"unknown", "mobile"},
	}
	for _, stack := range result.State.Stacks {
		value, ok := want[stack.ID]
		if !ok || stack.Profile != value.profile || stack.PrimaryPath() != value.path {
			t.Errorf("stack = %+v, want %+v", stack, value)
		}
	}
	for _, profile := range []string{"go", "node-scripts", "unknown"} {
		if _, err := os.Stat(filepath.Join(project, ".atlas", "profiles", profile+".yaml")); err != nil {
			t.Errorf("profile %s was not seeded: %v", profile, err)
		}
	}
	for _, name := range []string{"engineer-backend.md", "engineer-web.md", "engineer-mobile.md"} {
		if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", name)); err != nil {
			t.Errorf("adapter %s was not generated: %v", name, err)
		}
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "engineer.md")); !os.IsNotExist(err) {
		t.Errorf("generic engineer was generated alongside the per-stack adapters: %v", err)
	}
	agents := readProjectFile(t, project, "AGENTS.md")
	for _, marker := range []string{
		"backend: Go", "web: JavaScript/TypeScript", "mobile: TBD",
		"| `backend` | `go` |", "### Stack `mobile`",
	} {
		if !strings.Contains(agents, marker) {
			t.Errorf("AGENTS.md = %q, want %q", agents, marker)
		}
	}
	if strings.Contains(agents, "{{") {
		t.Errorf("AGENTS.md has unresolved markers: %q", agents)
	}
	mobile := readProjectFile(t, project, ".opencode/agents/engineer-mobile.md")
	if !strings.Contains(mobile, "## Stack `mobile`") || !strings.Contains(mobile, "Profile: `unknown`") {
		t.Errorf("engineer-mobile = %q, want its stack block", mobile)
	}
	if !slices.Contains(result.State.Setup.Pending, setup.PendingStack) {
		t.Errorf("pending = %v, want stack pending for mobile", result.State.Setup.Pending)
	}
}

func TestCreateSharedProfileSeedsOneProfile(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "web1/package.json", "{\"name\":\"w1\"}\n")
	writeProjectFile(t, project, "web2/package.json", "{\"name\":\"w2\"}\n")
	req := request(t, project, stackAnswers())
	req.Snapshot = stacksSnapshot(t)

	result, err := Create(req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if len(result.State.Stacks) != 2 {
		t.Fatalf("stacks = %v, want two", result.State.Stacks)
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas", "profiles", "node-scripts.yaml")); err != nil {
		t.Errorf("shared profile was not seeded: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas", "profiles", "go.yaml")); !os.IsNotExist(err) {
		t.Errorf("unexpected go profile: %v", err)
	}
	for _, name := range []string{"engineer-web1.md", "engineer-web2.md"} {
		if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", name)); err != nil {
			t.Errorf("adapter %s was not generated: %v", name, err)
		}
	}
}

func TestCreateRootStackUsesProjectName(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	writeProjectFile(t, project, "web/package.json", "{\"name\":\"web\"}\n")
	req := request(t, project, stackAnswers())
	req.Snapshot = stacksSnapshot(t)

	result, err := Create(req)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if len(result.State.Stacks) != 2 {
		t.Fatalf("stacks = %v, want two", result.State.Stacks)
	}
	if result.State.Stacks[0].ID != setup.ProjectStackID(project) || result.State.Stacks[0].PrimaryPath() != "." {
		t.Errorf("root stack = %+v", result.State.Stacks[0])
	}
	for _, name := range []string{"engineer-" + setup.ProjectStackID(project) + ".md", "engineer-web.md"} {
		if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", name)); err != nil {
			t.Errorf("adapter %s was not generated: %v", name, err)
		}
	}
}

func TestApplyRemovesAdapterOfDeletedStack(t *testing.T) {
	project := monorepo(t)
	answers := stackAnswers()
	answers.Stacks = []setup.StackAnswer{{ID: "mobile", Path: "mobile"}}
	snapshot := stacksSnapshot(t)
	req := request(t, project, answers)
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	current, err := state.Load(filepath.Join(project, ".atlas", "state.json"))
	if err != nil {
		t.Fatalf("state.Load() error = %v", err)
	}
	current.Stacks = slices.DeleteFunc(current.Stacks, func(stack state.Stack) bool { return stack.ID == "mobile" })
	if err := state.Save(filepath.Join(project, ".atlas", "state.json"), current); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}
	result, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "engineer-mobile.md")); !os.IsNotExist(err) {
		t.Errorf("engineer-mobile survived the stack removal: %v", err)
	}
	if result.Report == nil || !slices.Contains(result.Report.Pruned, ".opencode/agents/engineer-mobile.md") {
		t.Errorf("report = %+v, want the adapter pruned", result.Report)
	}
}

func TestCheckReportsStacksAndMissingProfile(t *testing.T) {
	project := monorepo(t)
	answers := stackAnswers()
	answers.Stacks = []setup.StackAnswer{{ID: "mobile", Path: "mobile"}}
	req := request(t, project, answers)
	req.Snapshot = stacksSnapshot(t)
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if err := os.Remove(filepath.Join(project, ".atlas", "profiles", "go.yaml")); err != nil {
		t.Fatalf("Remove(go profile) error = %v", err)
	}

	report, err := Check(CheckRequest{Project: project})
	if err != nil {
		t.Fatalf("Check() error = %v", err)
	}
	if len(report.Stacks) != 3 {
		t.Fatalf("stacks = %+v, want three", report.Stacks)
	}
	var backend *StackStatus
	for index := range report.Stacks {
		if report.Stacks[index].ID == "backend" {
			backend = &report.Stacks[index]
		}
	}
	if backend == nil || backend.ProfileFound {
		t.Errorf("backend stack = %+v, want a missing profile", backend)
	}
	if report.Recommendations == 0 {
		t.Error("check found no recommendations for the missing profile")
	}
	doctor, err := Doctor(DoctorRequest{Project: project, Getenv: emptyEnv})
	if err != nil {
		t.Fatalf("Doctor() error = %v", err)
	}
	if doctor.NextAction != "configure" {
		t.Errorf("next action = %q, want configure", doctor.NextAction)
	}
}

func TestCreateSingleStackUsesGenericEngineer(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	req := request(t, project, stackAnswers())
	req.Snapshot = stacksSnapshot(t)
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	engineer := readProjectFile(t, project, ".opencode/agents/engineer.md")
	for _, marker := range []string{"## Stack `" + setup.ProjectStackID(project) + "`", "**Profile:** `go`"} {
		if !strings.Contains(engineer, marker) {
			t.Errorf("engineer = %q, want %q", engineer, marker)
		}
	}
	matches, err := filepath.Glob(filepath.Join(project, ".opencode", "agents", "engineer-*.md"))
	if err != nil || len(matches) != 0 {
		t.Errorf("single-stack project generated suffixed engineers: %v (%v)", matches, err)
	}
}

func TestCreateSingleUnknownStackUsesGenericEngineer(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "mobile/build.gradle.kts", "")
	answers := stackAnswers()
	answers.Stacks = []setup.StackAnswer{{ID: "mobile", Path: "mobile"}}
	req := request(t, project, answers)
	req.Snapshot = stacksSnapshot(t)
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	engineer := readProjectFile(t, project, ".opencode/agents/engineer.md")
	for _, marker := range []string{"## Stack `mobile`", "**Profile:** `unknown`", "TBD"} {
		if !strings.Contains(engineer, marker) {
			t.Errorf("engineer = %q, want %q", engineer, marker)
		}
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "engineer-mobile.md")); !os.IsNotExist(err) {
		t.Errorf("single unknown stack generated a suffixed engineer: %v", err)
	}
}

func TestConfigureOneToThreeStacksRewritesAdapters(t *testing.T) {
	project := t.TempDir()
	writeProjectFile(t, project, "go.mod", "module example\n")
	snapshot := stacksSnapshot(t)
	req := request(t, project, stackAnswers())
	req.Snapshot = snapshot
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "engineer.md")); err != nil {
		t.Fatalf("single-stack engineer was not created: %v", err)
	}

	writeProjectFile(t, project, "web/package.json", "{\"name\":\"web\"}\n")
	writeProjectFile(t, project, "mobile/build.gradle.kts", "")
	configureRequest := request(t, project, setup.Answers{
		Stacks: []setup.StackAnswer{{ID: "mobile", Path: "mobile"}},
	})
	configureRequest.Snapshot = snapshot
	result, err := Configure(configureRequest)
	if err != nil {
		t.Fatalf("Configure() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "engineer.md")); !os.IsNotExist(err) {
		t.Errorf("generic engineer survived the change to three stacks: %v", err)
	}
	for _, name := range []string{"engineer-web.md", "engineer-mobile.md"} {
		if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", name)); err != nil {
			t.Errorf("adapter %s was not created: %v", name, err)
		}
	}
	rootName := "engineer-" + setup.ProjectStackID(project) + ".md"
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", rootName)); err != nil {
		t.Errorf("adapter %s was not created: %v", rootName, err)
	}
	if result.Report == nil || !slices.Contains(result.Report.Pruned, ".opencode/agents/engineer.md") {
		t.Errorf("report = %+v, want the generic engineer pruned", result.Report)
	}

	rootID := setup.ProjectStackID(project)
	three, err := state.Load(filepath.Join(project, ".atlas", "state.json"))
	if err != nil {
		t.Fatalf("state.Load() error = %v", err)
	}
	three.Stacks = slices.DeleteFunc(three.Stacks, func(stack state.Stack) bool { return stack.ID != rootID })
	if err := state.Save(filepath.Join(project, ".atlas", "state.json"), three); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}
	back, err := Apply(ApplyRequest{Project: project, Snapshot: snapshot})
	if err != nil {
		t.Fatalf("Apply() back to one stack error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agents", "engineer.md")); err != nil {
		t.Errorf("generic engineer was not restored: %v", err)
	}
	suffixed, err := filepath.Glob(filepath.Join(project, ".opencode", "agents", "engineer-*.md"))
	if err != nil || len(suffixed) != 0 {
		t.Errorf("suffixed engineers survived the return to one stack: %v (%v)", suffixed, err)
	}
	for _, path := range []string{
		".opencode/agents/engineer-web.md",
		".opencode/agents/engineer-mobile.md",
		".opencode/agents/engineer-" + rootID + ".md",
	} {
		if back.Report == nil || !slices.Contains(back.Report.Pruned, path) {
			t.Errorf("report = %+v, want %s pruned", back.Report, path)
		}
	}
}

func TestApplyPreservesUndeclaredAgentInLegacyDir(t *testing.T) {
	project := t.TempDir()
	req := request(t, project, setup.Answers{Host: "opencode"})
	req.Snapshot = testSnapshot(t)
	if _, err := Create(req); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	writeProjectFile(t, project, ".opencode/agent/analyst.md", "generated\n")
	writeProjectFile(t, project, ".opencode/agent/custom.md", "adopter work\n")
	manifestPath := filepath.Join(project, ".atlas", "manifest.json")
	manifest, err := state.LoadManifest(manifestPath)
	if err != nil {
		t.Fatalf("LoadManifest() error = %v", err)
	}
	manifest.Files[".opencode/agent/analyst.md"] = state.ManifestFile{
		Bundle: "dev", Origin: "host:opencode", Layer: state.LayerGenerated,
		SHA256: content.Checksum([]byte("generated\n")),
	}
	if err := state.SaveManifest(manifestPath, manifest); err != nil {
		t.Fatalf("SaveManifest() error = %v", err)
	}

	result, err := Apply(ApplyRequest{Project: project, Snapshot: testSnapshot(t)})
	if err != nil {
		t.Fatalf("Apply() error = %v", err)
	}
	if got := readProjectFile(t, project, ".opencode/agent/custom.md"); got != "adopter work\n" {
		t.Errorf("custom agent = %q, want it preserved", got)
	}
	if _, err := os.Stat(filepath.Join(project, ".opencode", "agent", "analyst.md")); !os.IsNotExist(err) {
		t.Errorf("declared generated agent survived: %v", err)
	}
	if result.Report == nil || !slices.Contains(result.Report.Preserved, ".opencode/agent/custom.md") {
		t.Errorf("report = %+v, want the custom agent reported as preserved", result.Report)
	}
}
