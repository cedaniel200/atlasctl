package setup

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/host"
	"github.com/cedaniel200/atlasctl/internal/i18n"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func emptyEnv(string) string { return "" }

func makeDir(t *testing.T, project, name string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(project, filepath.FromSlash(name)), 0o755); err != nil {
		t.Fatalf("MkdirAll(%s) error = %v", name, err)
	}
}

func writeSetupFile(t *testing.T, project, name, data string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(project, name), []byte(data), 0o644); err != nil {
		t.Fatalf("WriteFile(%s) error = %v", name, err)
	}
}

type scriptedPrompter struct {
	t         *testing.T
	answers   []string
	questions []string
	fail      bool
}

func (p *scriptedPrompter) Ask(question, defaultValue string) (string, error) {
	if p.fail {
		p.t.Errorf("unexpected prompt: %q", question)
		return "", errors.New("unexpected prompt")
	}
	p.questions = append(p.questions, question)
	if len(p.answers) == 0 {
		return defaultValue, nil
	}
	answer := p.answers[0]
	p.answers = p.answers[1:]
	return answer, nil
}

func TestResolveFailsWithoutHostNonInteractive(t *testing.T) {
	project := t.TempDir()
	_, err := Resolve(Request{Project: project, Getenv: emptyEnv, CLILanguage: "en"})
	if err == nil {
		t.Fatal("Resolve() error = nil, want a missing-host error")
	}
	for _, id := range host.IDs() {
		if !strings.Contains(err.Error(), id) {
			t.Errorf("error = %q, want supported host %q", err, id)
		}
	}
	if !strings.Contains(err.Error(), "--host") {
		t.Errorf("error = %q, want the --host action", err)
	}
}

func TestResolveDetectsHostAndDocs(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, ".opencode")
	makeDir(t, project, "docs")

	result, err := Resolve(Request{
		Project: project,
		Getenv: func(name string) string {
			if name == "OPENCODE" {
				return "1"
			}
			return ""
		},
		CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if result.State.Host.ID != "opencode" {
		t.Errorf("host = %q, want opencode", result.State.Host.ID)
	}
	if result.State.Host.Source != "env" {
		t.Errorf("host source = %q, want env", result.State.Host.Source)
	}
	if !contains(result.State.Host.Evidence, ".opencode") {
		t.Errorf("host evidence = %v, want .opencode", result.State.Host.Evidence)
	}
	if result.State.Layout.Docs != "docs" {
		t.Errorf("docs = %q, want docs", result.State.Layout.Docs)
	}
	want := []string{
		PendingStack, PendingLanguage, PendingDecisions,
		PendingDescription, PendingDomain, PendingPackage,
	}
	if !reflect.DeepEqual(result.Pending, want) {
		t.Errorf("pending = %v, want %v", result.Pending, want)
	}
}

func TestResolveFlagsAnswerAllQuestions(t *testing.T) {
	project := t.TempDir()
	prompter := &scriptedPrompter{t: t, fail: true}
	result, err := Resolve(Request{
		Project:     project,
		Answers:     Answers{Host: "opencode", Name: "demo", Description: "Demo project", Domain: "Testing", BasePackage: "N/A", Docs: "documentation", NoDecisions: true, Bundles: []string{"dev"}, Profile: "go"},
		Interactive: true,
		Prompter:    prompter,
		Catalog:     i18n.New(i18n.English),
		Getenv:      emptyEnv,
		CLILanguage: "es",
		LangSet:     true,
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if len(result.Pending) != 0 || !result.Complete {
		t.Errorf("result = %+v, want complete", result)
	}
	if result.State.Host.ID != "opencode" || result.State.Host.Source != "flag" {
		t.Errorf("host = %+v, want opencode by flag", result.State.Host)
	}
	if result.State.Language.User != "es" || result.State.Language.CLI != "es" {
		t.Errorf("language = %+v, want es", result.State.Language)
	}
	if result.State.Layout.Docs != "documentation" || result.State.Layout.Decisions != nil {
		t.Errorf("layout = %+v, want documentation and no decisions", result.State.Layout)
	}
	if result.State.Name != "demo" || result.State.Description != "Demo project" || result.State.Domain != "Testing" || result.State.BasePackage != "N/A" {
		t.Errorf("identity = %q/%q/%q/%q, want the flag answers", result.State.Name, result.State.Description, result.State.Domain, result.State.BasePackage)
	}
	if result.State.Profile != "go" {
		t.Errorf("profile = %q, want go", result.State.Profile)
	}
	if len(prompter.questions) != 0 {
		t.Errorf("questions = %v, want none", prompter.questions)
	}
}

func TestResolveTrimsIdentityAndTreatsBlankAsPending(t *testing.T) {
	project := t.TempDir()
	result, err := Resolve(Request{
		Project: project,
		Answers: Answers{
			Host: "opencode", Name: "   ", Description: "   ", Domain: "   ",
			BasePackage: "   ", Docs: "docs", NoDecisions: true, Bundles: []string{"dev"},
		},
		Getenv:      emptyEnv,
		CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if result.State.Name != filepath.Base(project) {
		t.Errorf("name = %q, want the directory default", result.State.Name)
	}
	if result.State.Description != "" || result.State.Domain != "" || result.State.BasePackage != "" {
		t.Errorf("identity = %q/%q/%q, want pending values", result.State.Description, result.State.Domain, result.State.BasePackage)
	}
	for _, id := range []string{PendingDescription, PendingDomain, PendingPackage} {
		if !contains(result.Pending, id) {
			t.Errorf("pending = %v, want %s", result.Pending, id)
		}
	}
}

func TestResolveTrimsSurroundingWhitespace(t *testing.T) {
	project := t.TempDir()
	result, err := Resolve(Request{
		Project: project,
		Answers: Answers{
			Host: "opencode", Name: "  demo  ", Description: "  Demo project  ",
			Domain: "  Testing  ", BasePackage: "  N/A  ", Docs: "docs",
			NoDecisions: true, Bundles: []string{"dev"},
		},
		Getenv:      emptyEnv,
		CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if result.State.Name != "demo" || result.State.Description != "Demo project" ||
		result.State.Domain != "Testing" || result.State.BasePackage != "N/A" {
		t.Errorf("identity = %q/%q/%q/%q, want trimmed values",
			result.State.Name, result.State.Description, result.State.Domain, result.State.BasePackage)
	}
}

func TestResolveAsksOnlyAmbiguousQuestions(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, ".opencode")
	makeDir(t, project, "docs")
	writeSetupFile(t, project, "go.mod", "module example\n")
	prompter := &scriptedPrompter{t: t, answers: []string{"es", "", "Demo project", "Testing", "N/A", "", "dev"}}

	result, err := Resolve(Request{
		Project:     project,
		Interactive: true,
		Prompter:    prompter,
		Catalog:     i18n.New(i18n.English),
		Getenv: func(name string) string {
			if name == "OPENCODE" {
				return "1"
			}
			return ""
		},
		CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if len(prompter.questions) != 7 {
		t.Errorf("asked %d questions, want 7 (language, identity, decisions, bundles)", len(prompter.questions))
	}
	if !result.Complete {
		t.Errorf("result = %+v, want complete", result)
	}
	if result.State.Host.ID != "opencode" || result.State.Layout.Docs != "docs" {
		t.Errorf("detected host/docs were not kept: %+v", result.State)
	}
	if result.State.Language.User != "es" {
		t.Errorf("language = %+v, want the interview answer", result.State.Language)
	}
	if result.State.Name != filepath.Base(project) || result.State.Description != "Demo project" || result.State.Domain != "Testing" || result.State.BasePackage != "N/A" {
		t.Errorf("identity = %q/%q/%q/%q, want the interview answers", result.State.Name, result.State.Description, result.State.Domain, result.State.BasePackage)
	}
	if result.State.Layout.Decisions != nil {
		t.Errorf("decisions = %v, want absent", result.State.Layout.Decisions)
	}
}

func TestResolveProjectEvidenceAsksBeforeWriting(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, ".claude")
	prompter := &scriptedPrompter{t: t, answers: []string{"claude"}}

	result, err := Resolve(Request{
		Project:     project,
		Interactive: true,
		Prompter:    prompter,
		Catalog:     i18n.New(i18n.English),
		Getenv:      emptyEnv,
		CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if result.State.Host.ID != "claude" || result.State.Host.Source != "question" {
		t.Errorf("host = %+v, want claude confirmed by the question", result.State.Host)
	}
	if len(prompter.questions) == 0 || !strings.Contains(prompter.questions[0], "host") {
		t.Errorf("questions = %v, want the host question first", prompter.questions)
	}
}

func TestResolveProjectEvidenceNonInteractiveFails(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, ".claude")
	_, err := Resolve(Request{Project: project, Getenv: emptyEnv, CLILanguage: "en"})
	if err == nil || !strings.Contains(err.Error(), "--host claude") {
		t.Fatalf("Resolve() error = %v, want the --host claude action", err)
	}
}

func TestResolveContradictionLeavesHostPending(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, ".claude")

	result, err := Resolve(Request{
		Project:     project,
		Interactive: true,
		Prompter:    &scriptedPrompter{t: t, answers: []string{"none"}},
		Catalog:     i18n.New(i18n.English),
		Getenv: func(name string) string {
			if name == "OPENCODE" {
				return "1"
			}
			return ""
		},
		CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if result.State.Host.ID != "" {
		t.Errorf("host = %q, want pending", result.State.Host.ID)
	}
	if !contains(result.Pending, PendingHost) {
		t.Errorf("pending = %v, want host", result.Pending)
	}
}

func TestResolveMergesExistingState(t *testing.T) {
	existing := &state.State{
		SchemaVersion: state.SchemaVersion,
		Name:          "demo",
		Description:   "Demo project",
		Domain:        "Testing",
		BasePackage:   "N/A",
		Host:          state.Host{ID: "opencode", Source: "flag"},
		Language:      state.Language{CLI: "es", User: "es", Agent: "en"},
		Layout:        state.Layout{Docs: "documentation"},
		Bundles:       []string{"dev"},
		Profile:       "go",
		Stacks:        state.Stacks{{ID: "go", Profile: "go", Paths: []string{"."}}},
		SpecEngine:    state.SpecEngine{ID: "none"},
		Setup:         state.Setup{Pending: []string{PendingBundles}},
	}

	result, err := Resolve(Request{
		Project:     t.TempDir(),
		Existing:    existing,
		Answers:     Answers{Bundles: []string{"dev"}},
		Getenv:      emptyEnv,
		CLILanguage: "es",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if !result.Complete || len(result.Pending) != 0 {
		t.Errorf("result = %+v, want complete", result)
	}
	if result.State.Host.ID != "opencode" || result.State.Language.User != "es" {
		t.Errorf("state = %+v, want the existing host and language", result.State)
	}
	if result.State.Layout.Docs != "documentation" {
		t.Errorf("docs = %q, want the existing route", result.State.Layout.Docs)
	}
}

func TestResolveRejectsConflictingOrMissingInputs(t *testing.T) {
	cases := []struct {
		name    string
		request Request
	}{
		{"docs conflict", Request{Project: t.TempDir(), Answers: Answers{Docs: "docs", NoDocs: true}}},
		{"decisions conflict", Request{Project: t.TempDir(), Answers: Answers{Decisions: "adr", NoDecisions: true}}},
		{"no project", Request{}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := Resolve(testCase.request); err == nil {
				t.Fatal("Resolve() error = nil, want an input error")
			}
		})
	}
}

func TestResolveDetectsProfile(t *testing.T) {
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte("module example\n"), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
	result, err := Resolve(Request{
		Project: project, Answers: Answers{Host: "opencode"}, Getenv: emptyEnv, CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if result.State.Profile != "go" {
		t.Errorf("profile = %q, want go", result.State.Profile)
	}
	if contains(result.Pending, PendingStack) {
		t.Errorf("pending = %v, want the detected stack resolved", result.Pending)
	}
	if len(result.State.Stacks) != 1 || result.State.Stacks[0].ID != filepath.Base(project) || result.State.Stacks[0].Profile != "go" {
		t.Errorf("stacks = %v, want the project id and the go profile", result.State.Stacks)
	}
}

func TestResolveDetectsOpenSpecRoot(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, "openspec")
	result, err := Resolve(Request{
		Project: project, Answers: Answers{Host: "opencode"}, Getenv: emptyEnv, CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if result.State.SpecEngine.ID != "openspec" || result.State.SpecEngine.Root != "openspec" {
		t.Errorf("spec engine = %+v, want openspec", result.State.SpecEngine)
	}
	if result.State.Layout.Specs == nil || *result.State.Layout.Specs != "openspec/specs" {
		t.Errorf("specs = %v, want openspec/specs", result.State.Layout.Specs)
	}
	if result.State.Layout.Changes == nil || *result.State.Layout.Changes != "openspec/changes" {
		t.Errorf("changes = %v, want openspec/changes", result.State.Layout.Changes)
	}
}

func stringPtr(value string) *string {
	return &value
}

func TestResolveDefaultsSpecLayoutWithoutEngine(t *testing.T) {
	project := t.TempDir()
	result, err := Resolve(Request{
		Project: project, Answers: Answers{Host: "opencode"}, Getenv: emptyEnv, CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if result.State.SpecEngine.ID != "none" {
		t.Fatalf("spec engine = %+v, want none", result.State.SpecEngine)
	}
	if result.State.Layout.Specs != nil {
		t.Errorf("specs = %v, want absent without a spec engine", *result.State.Layout.Specs)
	}
	if result.State.Layout.Changes == nil || *result.State.Layout.Changes != "changes" {
		t.Errorf("changes = %v, want changes", result.State.Layout.Changes)
	}
}

func TestResolveAppliesSpecLayoutOverrides(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, "openspec")
	result, err := Resolve(Request{
		Project: project,
		Answers: Answers{
			Host: "opencode", Specs: "specs/", Changes: "work/changes",
		},
		Getenv: emptyEnv, CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if result.State.Layout.Specs == nil || *result.State.Layout.Specs != "specs" {
		t.Errorf("specs = %v, want the --specs override without the trailing slash", result.State.Layout.Specs)
	}
	if result.State.Layout.Changes == nil || *result.State.Layout.Changes != "work/changes" {
		t.Errorf("changes = %v, want the --changes override", result.State.Layout.Changes)
	}
}

func TestResolvePreservesDeclaredSpecLayoutOnOpenSpec(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, "openspec")
	existing := &state.State{
		SchemaVersion: state.SchemaVersion,
		Host:          state.Host{ID: "opencode", Source: "flag"},
		Language:      state.Language{CLI: "en", User: "en", Agent: "en"},
		Bundles:       []string{"dev"},
		Profile:       "go",
		Stacks:        state.Stacks{{ID: "go", Profile: "go", Paths: []string{"."}}},
		SpecEngine:    state.SpecEngine{ID: "openspec", Root: "openspec"},
		Layout: state.Layout{
			Docs: "docs", Specs: stringPtr("specs"), Changes: stringPtr("changes"),
		},
		Setup: state.Setup{Pending: []string{}},
	}
	result, err := Resolve(Request{Project: project, Existing: existing, Getenv: emptyEnv, CLILanguage: "en"})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if result.State.Layout.Specs == nil || *result.State.Layout.Specs != "specs" {
		t.Errorf("specs = %v, want the declared specs route preserved", result.State.Layout.Specs)
	}
	if result.State.Layout.Changes == nil || *result.State.Layout.Changes != "changes" {
		t.Errorf("changes = %v, want the declared changes route preserved", result.State.Layout.Changes)
	}
}

func TestResolveClearsSpecsWhenSwitchingToNone(t *testing.T) {
	project := t.TempDir()
	existing := &state.State{
		SchemaVersion: state.SchemaVersion,
		Host:          state.Host{ID: "opencode", Source: "flag"},
		Language:      state.Language{CLI: "en", User: "en", Agent: "en"},
		Bundles:       []string{"dev"},
		Profile:       "go",
		Stacks:        state.Stacks{{ID: "go", Profile: "go", Paths: []string{"."}}},
		SpecEngine:    state.SpecEngine{ID: "none"},
		Layout: state.Layout{
			Docs: "docs", Specs: stringPtr("openspec/specs"), Changes: stringPtr("openspec/changes"),
		},
		Setup: state.Setup{Pending: []string{}},
	}
	result, err := Resolve(Request{Project: project, Existing: existing, Getenv: emptyEnv, CLILanguage: "en"})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if result.State.Layout.Specs != nil {
		t.Errorf("specs = %v, want absent after switching to none", *result.State.Layout.Specs)
	}
	if result.State.Layout.Changes == nil || *result.State.Layout.Changes != "openspec/changes" {
		t.Errorf("changes = %v, want the declared changes route preserved", result.State.Layout.Changes)
	}
}

func TestResolveRejectsInvalidSpecLayoutOverride(t *testing.T) {
	cases := []struct {
		name    string
		answers Answers
		field   string
	}{
		{"specs traversal", Answers{Specs: "../specs"}, "specs"},
		{"specs absolute", Answers{Specs: "/specs"}, "specs"},
		{"changes traversal", Answers{Changes: "../changes"}, "changes"},
		{"changes absolute", Answers{Changes: "/changes"}, "changes"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			answers := testCase.answers
			answers.Host = "opencode"
			_, err := Resolve(Request{Project: t.TempDir(), Answers: answers, Getenv: emptyEnv, CLILanguage: "en"})
			if err == nil || !strings.Contains(err.Error(), "invalid "+testCase.field+" path") {
				t.Fatalf("Resolve() error = %v, want an invalid %s path error", err, testCase.field)
			}
		})
	}
}

func TestTerminalReturnsDefaultOnEmptyOrEOF(t *testing.T) {
	var out strings.Builder
	terminal := NewTerminal(strings.NewReader("value\n\n"), &out)

	answer, err := terminal.Ask("question? ", "default")
	if err != nil || answer != "value" {
		t.Errorf("Ask() = (%q, %v), want value", answer, err)
	}
	answer, err = terminal.Ask("question? ", "default")
	if err != nil || answer != "default" {
		t.Errorf("Ask(empty) = (%q, %v), want default", answer, err)
	}
	answer, err = terminal.Ask("question? ", "default")
	if err != nil || answer != "default" {
		t.Errorf("Ask(EOF) = (%q, %v), want default", answer, err)
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func TestResolveDetectsMultipleStacks(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, "backend")
	makeDir(t, project, "web")
	makeDir(t, project, "mobile")
	writeSetupFile(t, project, "backend/go.mod", "module example\n")
	writeSetupFile(t, project, "web/package.json", "{\"name\":\"web\"}\n")
	writeSetupFile(t, project, "mobile/build.gradle.kts", "")

	result, err := Resolve(Request{
		Project:     project,
		Answers:     Answers{Host: "opencode", Stacks: []StackAnswer{{ID: "mobile", Path: "mobile"}}},
		Getenv:      emptyEnv,
		CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if len(result.State.Stacks) != 3 {
		t.Fatalf("stacks = %v, want three", result.State.Stacks)
	}
	want := map[string]string{"backend": "go", "web": "node-scripts", "mobile": FallbackProfile}
	for _, stack := range result.State.Stacks {
		if want[stack.ID] != stack.Profile {
			t.Errorf("stack %q profile = %q, want %q", stack.ID, stack.Profile, want[stack.ID])
		}
	}
	if !contains(result.Pending, PendingStack) {
		t.Errorf("pending = %v, want stack pending for the unknown mobile profile", result.Pending)
	}
}

func TestResolveDetectsRootAndSubdirectoryStacks(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, "web")
	writeSetupFile(t, project, "go.mod", "module example\n")
	writeSetupFile(t, project, "web/package.json", "{\"name\":\"web\"}\n")

	result, err := Resolve(Request{
		Project: project, Answers: Answers{Host: "opencode"}, Getenv: emptyEnv, CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if len(result.State.Stacks) != 2 {
		t.Fatalf("stacks = %v, want two", result.State.Stacks)
	}
	if result.State.Stacks[0].ID != ProjectStackID(project) || result.State.Stacks[0].PrimaryPath() != "." || result.State.Stacks[0].Profile != "go" {
		t.Errorf("root stack = %+v", result.State.Stacks[0])
	}
	if result.State.Stacks[1].ID != "web" || result.State.Stacks[1].PrimaryPath() != "web" || result.State.Stacks[1].Profile != "node-scripts" {
		t.Errorf("web stack = %+v", result.State.Stacks[1])
	}
}

func TestResolveSharedProfileKeepsTwoStacks(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, "web1")
	makeDir(t, project, "web2")
	writeSetupFile(t, project, "web1/package.json", "{\"name\":\"w1\"}\n")
	writeSetupFile(t, project, "web2/package.json", "{\"name\":\"w2\"}\n")

	result, err := Resolve(Request{
		Project: project, Answers: Answers{Host: "opencode"}, Getenv: emptyEnv, CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if len(result.State.Stacks) != 2 {
		t.Fatalf("stacks = %v, want two", result.State.Stacks)
	}
	for _, stack := range result.State.Stacks {
		if stack.Profile != "node-scripts" {
			t.Errorf("stack %q profile = %q, want node-scripts", stack.ID, stack.Profile)
		}
	}
}

func TestResolveProfileFlagRejectsMultipleStacks(t *testing.T) {
	project := t.TempDir()
	makeDir(t, project, "a")
	makeDir(t, project, "b")
	writeSetupFile(t, project, "a/go.mod", "module a\n")
	writeSetupFile(t, project, "b/go.mod", "module b\n")

	_, err := Resolve(Request{
		Project:     project,
		Answers:     Answers{Host: "opencode", Profile: "go"},
		Getenv:      emptyEnv,
		CLILanguage: "en",
	})
	if err == nil || !strings.Contains(err.Error(), "single stack") {
		t.Fatalf("Resolve() error = %v, want the single-stack profile error", err)
	}
}

func existingStateWithTools() *state.State {
	return &state.State{
		SchemaVersion: state.SchemaVersion,
		Name:          "demo",
		Description:   "Demo project",
		Domain:        "Testing",
		BasePackage:   "N/A",
		Host:          state.Host{ID: "opencode", Source: "flag"},
		Language:      state.Language{CLI: "en", User: "en", Agent: "en"},
		Layout:        state.Layout{Docs: "docs"},
		Bundles:       []string{"dev"},
		Profile:       "go",
		Stacks:        state.Stacks{{ID: "go", Profile: "go", Paths: []string{"."}}},
		SpecEngine:    state.SpecEngine{ID: "none"},
		Setup:         state.Setup{Pending: []string{}},
		Tools:         state.Tools{LibsResearch: "old", Memory: "engram"},
	}
}

func TestResolveAppliesToolSlotsAndKeepsUnmentionedOnes(t *testing.T) {
	result, err := Resolve(Request{
		Project:  t.TempDir(),
		Existing: existingStateWithTools(),
		Answers: Answers{
			Tools: map[string]string{
				state.SlotMemory:  "new",
				state.SlotBrowser: "playwright",
			},
		},
		Getenv:      emptyEnv,
		CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	tools := result.State.Tools
	if tools.LibsResearch != "old" || tools.Memory != "new" || tools.Browser != "playwright" || tools.Issues != "" {
		t.Errorf("tools = %+v, want old libs-research, new memory, playwright browser", tools)
	}
}

func TestResolveLeavesExistingToolsWhenAnswersHaveNoTools(t *testing.T) {
	result, err := Resolve(Request{
		Project:     t.TempDir(),
		Existing:    existingStateWithTools(),
		Answers:     Answers{},
		Getenv:      emptyEnv,
		CLILanguage: "en",
	})
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	want := state.Tools{LibsResearch: "old", Memory: "engram"}
	if result.State.Tools != want {
		t.Errorf("tools = %+v, want %+v", result.State.Tools, want)
	}
}

func TestResolveRejectsInvalidToolSlot(t *testing.T) {
	cases := []struct {
		name  string
		tools map[string]string
	}{
		{"unknown slot", map[string]string{"TOOL-NOPE": "x"}},
		{"invalid value", map[string]string{state.SlotMemory: "{{x}}"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := Resolve(Request{
				Project:     t.TempDir(),
				Existing:    existingStateWithTools(),
				Answers:     Answers{Tools: testCase.tools},
				Getenv:      emptyEnv,
				CLILanguage: "en",
			})
			if err == nil {
				t.Fatal("Resolve() error = nil, want a tool validation error")
			}
		})
	}
}
