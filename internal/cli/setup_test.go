package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/i18n"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func runProject(t *testing.T, project string, args ...string) (string, string, int) {
	t.Helper()
	args = withTestSnapshot(t, args)
	var out, errOut bytes.Buffer
	code := Run(args, Env{
		Getenv:  func(string) string { return "" },
		Stdout:  &out,
		Stderr:  &errOut,
		Project: project,
	})
	return out.String(), errOut.String(), code
}

func runProjectInteractive(t *testing.T, project, input string, args ...string) (string, string, int) {
	t.Helper()
	args = withTestSnapshot(t, args)
	var out, errOut bytes.Buffer
	code := Run(args, Env{
		Getenv:      func(string) string { return "" },
		Stdout:      &out,
		Stderr:      &errOut,
		Stdin:       strings.NewReader(input),
		Interactive: true,
		Project:     project,
	})
	return out.String(), errOut.String(), code
}

func runProjectEnv(t *testing.T, project string, environment map[string]string, args ...string) (string, string, int) {
	t.Helper()
	args = withTestSnapshot(t, args)
	var out, errOut bytes.Buffer
	code := Run(args, Env{
		Getenv:  func(key string) string { return environment[key] },
		Stdout:  &out,
		Stderr:  &errOut,
		Project: project,
	})
	return out.String(), errOut.String(), code
}

// testCLISnapshot writes the placeholder-free bundle used by the facade tests.
// The real bundle has its own integration guarantee; these tests cover the CLI.
func testCLISnapshot(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeCLIFile(t, root, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeCLIFile(t, root, "dev/AGENTS.md", "# AGENTS.md\n\nContrato base mínimo del bundle `dev`. El contenido definitivo se publica con el bundle.\n")
	return root
}

// withTestSnapshot points setup and apply commands at the test bundle when the
// test does not provide its own snapshot.
func withTestSnapshot(t *testing.T, args []string) []string {
	t.Helper()
	for _, arg := range args {
		if arg == "--snapshot" || strings.HasPrefix(arg, "--snapshot=") {
			return args
		}
	}
	for index, arg := range args {
		switch arg {
		case "create", "adopt", "configure", "apply":
			inserted := make([]string, 0, len(args)+2)
			inserted = append(inserted, args[:index+1]...)
			inserted = append(inserted, "--snapshot", testCLISnapshot(t))
			return append(inserted, args[index+1:]...)
		}
	}
	return args
}

func cliState(t *testing.T, project string) *state.State {
	t.Helper()
	loaded, err := state.Load(filepath.Join(project, ".atlas", "state.json"))
	if err != nil {
		t.Fatalf("state.Load() error = %v", err)
	}
	return loaded
}

func TestCreateWithAllFlagsViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	_, _, code := runProject(t, project,
		"--lang", "es", "create",
		"--host", "opencode", "--name", "demo", "--description", "Demo project",
		"--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d", code, ExitOK)
	}

	written := cliState(t, project)
	if !written.Setup.Complete || len(written.Setup.Pending) != 0 {
		t.Errorf("setup = %+v, want complete", written.Setup)
	}
	if written.Name != "demo" || written.Description != "Demo project" || written.Domain != "Testing" || written.BasePackage != "N/A" {
		t.Errorf("identity = %q/%q/%q/%q, want the flag answers", written.Name, written.Description, written.Domain, written.BasePackage)
	}
	if written.Host.ID != "opencode" || written.Host.Source != "flag" {
		t.Errorf("host = %+v, want opencode by flag", written.Host)
	}
	if written.Language.CLI != "es" || written.Language.User != "es" {
		t.Errorf("language = %+v, want es", written.Language)
	}
	if written.Layout.Docs != "docs" || written.Layout.Decisions != nil {
		t.Errorf("layout = %+v, want docs and no decisions", written.Layout)
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); err != nil {
		t.Errorf("AGENTS.md was not written: %v", err)
	}
}

func TestCreateLeavesPendingAndSucceedsViaCLI(t *testing.T) {
	project := t.TempDir()
	_, _, code := runProject(t, project, "create", "--host", "opencode")
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d", code, ExitOK)
	}

	written := cliState(t, project)
	if written.Setup.Complete {
		t.Error("setup complete, want pending")
	}
	want := []string{"stack", "language", "docs", "decisions", "description", "domain", "package"}
	if got := written.Setup.Pending; len(got) != len(want) {
		t.Errorf("pending = %v, want %v", got, want)
	}
	if written.Host.ID != "opencode" {
		t.Errorf("host = %q, want the answered host", written.Host.ID)
	}
	if written.Name == "" {
		t.Error("name is empty, want the directory default")
	}
}

func TestCreateUnknownFlagIsUsageViaCLI(t *testing.T) {
	project := t.TempDir()
	_, _, code := runProject(t, project, "create", "--nope")
	if code != ExitUsage {
		t.Errorf("exit code = %d, want %d", code, ExitUsage)
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas")); !os.IsNotExist(err) {
		t.Errorf(".atlas was created on a usage error: %v", err)
	}
}

func TestCreateConflictingFlagsIsUsageViaCLI(t *testing.T) {
	project := t.TempDir()
	_, _, code := runProject(t, project, "create", "--docs", "docs", "--no-docs")
	if code != ExitUsage {
		t.Errorf("exit code = %d, want %d", code, ExitUsage)
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas")); !os.IsNotExist(err) {
		t.Errorf(".atlas was created on a usage error: %v", err)
	}
}

func TestCreateInteractiveViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	input := "opencode\nes\n\nDemo project\nTesting\nN/A\ndocs\n\ndev\n"
	_, _, code := runProjectInteractive(t, project, input, "create")
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d", code, ExitOK)
	}

	written := cliState(t, project)
	if !written.Setup.Complete {
		t.Errorf("setup = %+v, want complete", written.Setup)
	}
	if written.Host.ID != "opencode" || written.Host.Source != "question" {
		t.Errorf("host = %+v, want opencode from the interview", written.Host)
	}
	if written.Language.User != "es" {
		t.Errorf("language = %+v, want the interview answer", written.Language)
	}
	if written.Layout.Docs != "docs" || written.Layout.Decisions != nil {
		t.Errorf("layout = %+v, want docs and no decisions", written.Layout)
	}
}

func TestCreateInvalidLayoutViaCLI(t *testing.T) {
	project := t.TempDir()
	_, stderr, code := runProject(t, project,
		"create", "--host", "opencode", "--docs", "../docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitError {
		t.Errorf("exit code = %d, want %d", code, ExitError)
	}
	if strings.TrimSpace(stderr) == "" {
		t.Error("stderr is empty, want the failure message")
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas")); !os.IsNotExist(err) {
		t.Errorf(".atlas was created on an invalid layout: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); !os.IsNotExist(err) {
		t.Errorf("AGENTS.md was created on an invalid layout: %v", err)
	}
}

func writeCLIFile(t *testing.T, project, rel, data string) {
	t.Helper()
	path := filepath.Join(project, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("MkdirAll(%s) error = %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatalf("WriteFile(%s) error = %v", rel, err)
	}
}

func TestAdoptWithDocsViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "docs/guide.md", "# Guide\n")
	writeCLIFile(t, project, "README.md", "# Project\n")

	_, _, code := runProject(t, project,
		"--lang", "es", "adopt",
		"--host", "opencode", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d", code, ExitOK)
	}

	written := cliState(t, project)
	if written.Layout.Docs != "docs" {
		t.Errorf("docs = %q, want the existing route", written.Layout.Docs)
	}
	if data, err := os.ReadFile(filepath.Join(project, "docs", "guide.md")); err != nil || string(data) != "# Guide\n" {
		t.Errorf("docs/guide.md = (%q, %v), want it untouched", data, err)
	}
	if data, err := os.ReadFile(filepath.Join(project, "README.md")); err != nil || string(data) != "# Project\n" {
		t.Errorf("README.md = (%q, %v), want it untouched", data, err)
	}
}

func TestAdoptAlreadyAdoptedViaCLI(t *testing.T) {
	project := t.TempDir()
	_, _, code := runProject(t, project, "--lang", "es", "create", "--host", "opencode")
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	statePath := filepath.Join(project, ".atlas", "state.json")
	before, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatalf("ReadFile(state) error = %v", err)
	}

	_, _, code = runProject(t, project, "--lang", "es", "adopt")
	if code != ExitOK {
		t.Errorf("adopt exit code = %d, want %d", code, ExitOK)
	}
	after, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatalf("ReadFile(state) error = %v", err)
	}
	if string(before) != string(after) {
		t.Error("adopt changed the state of an already adopted project")
	}
}

func TestConfigureViaCLI(t *testing.T) {
	project := t.TempDir()
	_, _, code := runProject(t, project,
		"--lang", "es", "create",
		"--host", "opencode", "--name", "demo", "--description", "Demo project",
		"--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	agents, err := os.ReadFile(filepath.Join(project, "AGENTS.md"))
	if err != nil {
		t.Fatalf("ReadFile(AGENTS.md) error = %v", err)
	}

	_, _, code = runProject(t, project, "--lang", "en", "configure", "--docs", "documentation")
	if code != ExitOK {
		t.Fatalf("configure exit code = %d, want %d", code, ExitOK)
	}

	written := cliState(t, project)
	if written.Language.User != "es" || written.Language.CLI != "en" || written.Layout.Docs != "documentation" {
		t.Errorf("state = %+v, want content es, CLI en and documentation", written)
	}
	if written.Host.ID != "opencode" {
		t.Errorf("host = %q, want the preserved host", written.Host.ID)
	}
	after, err := os.ReadFile(filepath.Join(project, "AGENTS.md"))
	if err != nil {
		t.Fatalf("ReadFile(AGENTS.md) error = %v", err)
	}
	if string(agents) != string(after) {
		t.Error("configure rewrote AGENTS.md")
	}
}

func TestConfigureContentLanguageViaCLI(t *testing.T) {
	snapshot := t.TempDir()
	writeCLIFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeCLIFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\n- **Documentation language:** {{LANGUAGE_USER}}\n")
	project := t.TempDir()
	_, _, code := runProject(t, project,
		"--lang", "en", "create", "--snapshot", snapshot,
		"--host", "opencode", "--name", "demo", "--description", "Demo project",
		"--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	agents, err := os.ReadFile(filepath.Join(project, "AGENTS.md"))
	if err != nil {
		t.Fatalf("ReadFile(AGENTS.md) error = %v", err)
	}
	if !strings.Contains(string(agents), "Documentation language:** en") {
		t.Fatalf("AGENTS.md = %q, want the initial content language", agents)
	}

	_, _, code = runProject(t, project, "--lang", "es", "configure", "--snapshot", snapshot, "--content-lang", "es")
	if code != ExitOK {
		t.Fatalf("configure exit code = %d, want %d", code, ExitOK)
	}

	written := cliState(t, project)
	if written.Language.CLI != "es" || written.Language.User != "es" {
		t.Errorf("language = %+v, want CLI es and content es", written.Language)
	}
	after, err := os.ReadFile(filepath.Join(project, "AGENTS.md"))
	if err != nil {
		t.Fatalf("ReadFile(AGENTS.md) error = %v", err)
	}
	if !strings.Contains(string(after), "Documentation language:** es") {
		t.Errorf("AGENTS.md = %q, want the new content language", after)
	}
}

func TestConfigureWithoutStateViaCLI(t *testing.T) {
	project := t.TempDir()
	_, _, code := runProject(t, project, "configure", "--host", "opencode")
	if code != ExitError {
		t.Errorf("exit code = %d, want %d", code, ExitError)
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas")); !os.IsNotExist(err) {
		t.Errorf(".atlas was created: %v", err)
	}
}

func TestCreateReportsPreservedProjectContextViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "docs/project-context.md", "mi contexto\n")
	snapshot := testCLISnapshot(t)
	writeCLIFile(t, snapshot, "dev/docs/project-context.md", "# {{PROJECT_NAME}}\n")

	out, errOut, code := runProject(t, project,
		"create", "--host", "opencode", "--snapshot", snapshot,
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	want := i18n.New(i18n.English).T(MsgSetupProjectContextPreserved, map[string]string{"path": "docs/project-context.md"})
	if !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if got := readCLIFile(t, project, "docs/project-context.md"); got != "mi contexto\n" {
		t.Errorf("project context = %q, want it preserved", got)
	}
}

func TestProjectContextMessagesUseDeclaredDocsPath(t *testing.T) {
	t.Run("create", func(t *testing.T) {
		project := t.TempDir()
		snapshot := testCLISnapshot(t)
		writeCLIFile(t, snapshot, "dev/docs/project-context.md", "# {{PROJECT_NAME}}\n")
		out, errOut, code := runProject(t, project,
			"create", "--host", "opencode", "--snapshot", snapshot,
			"--name", "demo", "--description", "Demo", "--domain", "Testing",
			"--package", "N/A", "--docs", "documentation", "--no-decisions", "--bundle", "dev",
			"--content-lang", "en",
		)
		if code != ExitOK {
			t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
		}
		want := i18n.New(i18n.English).T(MsgSetupProjectContextCreated, map[string]string{"path": "documentation/project-context.md"})
		if !strings.Contains(out, want) {
			t.Errorf("stdout = %q, want %q", out, want)
		}
	})

	t.Run("configure", func(t *testing.T) {
		project := t.TempDir()
		snapshot := testCLISnapshot(t)
		writeCLIFile(t, snapshot, "dev/docs/project-context.md", "# {{PROJECT_NAME}}\n")
		if _, errOut, code := runProject(t, project,
			"create", "--host", "opencode", "--snapshot", snapshot,
			"--name", "demo", "--description", "Demo", "--domain", "Testing",
			"--package", "N/A", "--docs", "docs", "--no-decisions", "--bundle", "dev",
			"--content-lang", "en",
		); code != ExitOK {
			t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
		}
		out, errOut, code := runProject(t, project, "--lang", "en", "configure", "--snapshot", snapshot, "--docs", "documentation")
		if code != ExitOK {
			t.Fatalf("configure exit code = %d, want %d: %s", code, ExitOK, errOut)
		}
		want := i18n.New(i18n.English).T(MsgSetupProjectContextPreserved, map[string]string{"path": "documentation/project-context.md"})
		if !strings.Contains(out, want) {
			t.Errorf("stdout = %q, want %q", out, want)
		}
	})
}

func TestConfigureNoDocsReportsStrandedContextViaCLI(t *testing.T) {
	project := t.TempDir()
	snapshot := testCLISnapshot(t)
	writeCLIFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\nSee `docs/project-context.md`.\n")
	writeCLIFile(t, snapshot, "dev/docs/project-context.md", "# {{PROJECT_NAME}}\n")
	if _, errOut, code := runProject(t, project,
		"create", "--host", "opencode", "--snapshot", snapshot,
		"--name", "demo", "--description", "Demo", "--domain", "Testing",
		"--package", "N/A", "--docs", "docs", "--no-decisions", "--bundle", "dev",
		"--content-lang", "en",
	); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	out, errOut, code := runProject(t, project, "--lang", "en", "configure", "--snapshot", snapshot, "--no-docs")
	if code != ExitOK {
		t.Fatalf("configure exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	catalog := i18n.New(i18n.English)
	if want := catalog.T(MsgSetupContextStranded, map[string]string{"path": "docs/project-context.md"}); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	out, _, code = runProject(t, project, "--lang", "en", "check")
	if code != ExitFindings {
		t.Fatalf("check exit code = %d, want %d", code, ExitFindings)
	}
	if want := catalog.T(MsgCheckContextStranded, map[string]string{"path": "docs/project-context.md"}); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func TestCreateSeedsDetectedProfileViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	snapshot := testCLISnapshot(t)
	writeCLIFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\n{{STACK_SUMMARY}}\n\n{{STACKS_TABLE}}\n\n{{TEST_COMMAND}}\n")

	out, errOut, code := runProject(t, project,
		"create", "--host", "opencode", "--name", "demo",
		"--description", "Demo project", "--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev", "--snapshot", snapshot,
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas", "profiles", "go.yaml")); err != nil {
		t.Fatalf("the detected profile was not seeded: %v", err)
	}
	want := i18n.New(i18n.English).T(MsgSetupProfileCreated, map[string]string{"path": ".atlas/profiles/go.yaml"})
	if !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	agents := readCLIFile(t, project, "AGENTS.md")
	for _, marker := range []string{"# demo", "| `go` |", "TBD"} {
		if !strings.Contains(agents, marker) {
			t.Errorf("AGENTS.md = %q, want %q", agents, marker)
		}
	}
}

func TestCreateReportsPreservedProfileViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	existing := "name: go\nstack:\n  language: \"Go\"\ncommands:\n  test: \"custom test\"\n"
	writeCLIFile(t, project, ".atlas/profiles/go.yaml", existing)
	snapshot := testCLISnapshot(t)
	writeCLIFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\n{{STACK_SUMMARY}}\n\n{{TEST_COMMAND}}\n")

	out, errOut, code := runProject(t, project,
		"create", "--host", "opencode", "--name", "demo",
		"--description", "Demo project", "--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev", "--snapshot", snapshot,
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	want := i18n.New(i18n.English).T(MsgSetupProfilePreserved, map[string]string{"path": ".atlas/profiles/go.yaml"})
	if !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if got := readCLIFile(t, project, ".atlas/profiles/go.yaml"); got != existing {
		t.Errorf("profile = %q, want it untouched", got)
	}
}

func TestCreateWithStackFlagViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "backend/go.mod", "module example/backend\n")
	writeCLIFile(t, project, "web/package.json", "{\"name\":\"web\"}\n")
	writeCLIFile(t, project, "mobile/build.gradle.kts", "")

	_, errOut, code := runProject(t, project,
		"create", "--host", "opencode", "--name", "mono",
		"--description", "Monorepo", "--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev", "--stack", "mobile=mobile",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	written := cliState(t, project)
	if len(written.Stacks) != 3 {
		t.Fatalf("stacks = %v, want three", written.Stacks)
	}
	want := map[string]string{"backend": "go", "web": "node-scripts", "mobile": "unknown"}
	for _, stack := range written.Stacks {
		if want[stack.ID] != stack.Profile {
			t.Errorf("stack %q profile = %q, want %q", stack.ID, stack.Profile, want[stack.ID])
		}
	}
}

func TestCreateInvalidStackFlagViaCLI(t *testing.T) {
	project := t.TempDir()
	_, _, code := runProject(t, project, "create", "--host", "opencode", "--stack", "mobile")
	if code != ExitUsage {
		t.Errorf("exit code = %d, want %d", code, ExitUsage)
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas")); !os.IsNotExist(err) {
		t.Errorf(".atlas was created on an invalid stack flag: %v", err)
	}
}

func TestCreateProfileFlagWithMultipleStacksViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "a/go.mod", "module a\n")
	writeCLIFile(t, project, "b/go.mod", "module b\n")
	_, _, code := runProject(t, project,
		"create", "--host", "opencode", "--name", "multi",
		"--description", "Multi", "--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev", "--profile", "go",
	)
	if code != ExitError {
		t.Errorf("exit code = %d, want %d", code, ExitError)
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); !os.IsNotExist(err) {
		t.Errorf("AGENTS.md was written with an invalid profile override: %v", err)
	}
}

func TestCreateWithoutHostNonInteractiveFails(t *testing.T) {
	project := t.TempDir()
	_, errOut, code := runProject(t, project, "create")
	if code != ExitError {
		t.Fatalf("exit code = %d, want %d", code, ExitError)
	}
	for _, marker := range []string{"--host", "opencode", "claude", "cursor", "codex"} {
		if !strings.Contains(errOut, marker) {
			t.Errorf("stderr = %q, want %q", errOut, marker)
		}
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); !os.IsNotExist(err) {
		t.Errorf("AGENTS.md was written without a host: %v", err)
	}
}

func TestCreateWithProjectEvidenceNonInteractiveFails(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".claude"), 0o755); err != nil {
		t.Fatalf("MkdirAll(.claude) error = %v", err)
	}
	_, errOut, code := runProject(t, project, "create")
	if code != ExitError {
		t.Fatalf("exit code = %d, want %d", code, ExitError)
	}
	if !strings.Contains(errOut, "--host claude") {
		t.Errorf("stderr = %q, want the claude confirmation", errOut)
	}
	if _, err := os.Stat(filepath.Join(project, "AGENTS.md")); !os.IsNotExist(err) {
		t.Errorf("AGENTS.md was written without confirming the host: %v", err)
	}
}

func TestConfigureReportsDivergentPathsViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	if _, _, code := runProject(t, project,
		"--lang", "en", "create", "--host", "opencode", "--name", "demo",
		"--description", "Demo", "--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	writeCLIFile(t, project, "AGENTS.md", "edited by the adopter\n")

	out, _, code := runProject(t, project, "--lang", "es", "configure")
	if code != ExitOK {
		t.Fatalf("configure exit code = %d, want %d", code, ExitOK)
	}
	catalog := i18n.New(i18n.Spanish)
	for _, id := range []string{MsgApplyDivergentPaths, MsgApplyBaseAdvice} {
		if want := catalog.T(id, map[string]string{"paths": "AGENTS.md"}); !strings.Contains(out, want) {
			t.Errorf("stdout = %q, want %q", out, want)
		}
	}
}

func TestCreateInteractiveAcceptsPendingIdentity(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	input := "opencode\nes\n\n\n\nN/A\ndocs\n\ndev\n"
	_, _, code := runProjectInteractive(t, project, input, "create")
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	written := cliState(t, project)
	if written.Description != "" || written.Domain != "" {
		t.Errorf("identity = %q/%q, want pending values", written.Description, written.Domain)
	}
	for _, id := range []string{"description", "domain"} {
		if !containsPending(written.Setup.Pending, id) {
			t.Errorf("pending = %v, want %s", written.Setup.Pending, id)
		}
	}
}

func containsPending(pending []string, id string) bool {
	for _, value := range pending {
		if value == id {
			return true
		}
	}
	return false
}

func TestCreateTreatsBlankIdentityAsPendingViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	_, errOut, code := runProject(t, project,
		"create", "--host", "opencode", "--name", "demo",
		"--description", "   ", "--domain", "   ", "--package", "   ",
		"--docs", "docs", "--no-decisions", "--bundle", "dev", "--content-lang", "en",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	written := cliState(t, project)
	if written.Description != "" || written.Domain != "" || written.BasePackage != "" {
		t.Errorf("identity = %q/%q/%q, want pending values", written.Description, written.Domain, written.BasePackage)
	}
	for _, id := range []string{"description", "domain", "package"} {
		if !containsPending(written.Setup.Pending, id) {
			t.Errorf("pending = %v, want %s", written.Setup.Pending, id)
		}
	}
}

func TestCreateWithToolFlagsViaCLI(t *testing.T) {
	project := t.TempDir()
	_, errOut, code := runProject(t, project,
		"create", "--host", "opencode",
		"--tool", "TOOL-MEMORY=engram",
		"--tool", "TOOL-LIBS-RESEARCH=context7",
	)
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	written := cliState(t, project)
	if written.Tools.Memory != "engram" || written.Tools.LibsResearch != "context7" {
		t.Errorf("tools = %+v, want engram and context7", written.Tools)
	}
}

func TestConfigureClearsToolViaCLI(t *testing.T) {
	project := t.TempDir()
	if _, errOut, code := runProject(t, project,
		"create", "--host", "opencode",
		"--tool", "TOOL-MEMORY=engram",
		"--tool", "TOOL-LIBS-RESEARCH=context7",
	); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	_, errOut, code := runProject(t, project, "--lang", "en", "configure", "--tool", "TOOL-MEMORY=")
	if code != ExitOK {
		t.Fatalf("configure exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	written := cliState(t, project)
	if written.Tools.Memory != "" || written.Tools.LibsResearch != "context7" {
		t.Errorf("tools = %+v, want memory cleared and libs-research kept", written.Tools)
	}
}

func TestToolFlagUsageErrorsViaCLI(t *testing.T) {
	cases := []struct {
		name string
		args []string
		text string
	}{
		{
			name: "unknown slot",
			args: []string{"create", "--host", "opencode", "--tool", "TOOL-NOPE=x"},
			text: "TOOL-MEMORY",
		},
		{
			name: "missing equals",
			args: []string{"create", "--host", "opencode", "--tool", "memory"},
			text: "--tool",
		},
		{
			name: "empty slot",
			args: []string{"create", "--host", "opencode", "--tool", "=engram"},
			text: "--tool",
		},
		{
			name: "invalid value",
			args: []string{"create", "--host", "opencode", "--tool", "TOOL-MEMORY={{x}}"},
			text: "TOOL-MEMORY",
		},
		{
			name: "missing value",
			args: []string{"create", "--host", "opencode", "--tool"},
			text: "--tool",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			project := t.TempDir()
			_, errOut, code := runProject(t, project, testCase.args...)
			if code != ExitUsage {
				t.Errorf("exit code = %d, want %d", code, ExitUsage)
			}
			if !strings.Contains(errOut, testCase.text) {
				t.Errorf("stderr = %q, want %q", errOut, testCase.text)
			}
			if _, err := os.Stat(filepath.Join(project, ".atlas")); !os.IsNotExist(err) {
				t.Errorf(".atlas was created on a usage error: %v", err)
			}
		})
	}
}

func TestCreateDerivesSpecLayoutFromOpenSpecViaCLI(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, "openspec"), 0o755); err != nil {
		t.Fatalf("MkdirAll(openspec) error = %v", err)
	}
	_, stderr, code := runProject(t, project,
		"--lang", "en", "create",
		"--host", "opencode", "--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("exit code = %d, want %d: %s", code, ExitOK, stderr)
	}
	written := cliState(t, project)
	if written.SpecEngine.ID != "openspec" {
		t.Errorf("spec engine = %+v, want openspec", written.SpecEngine)
	}
	if written.Layout.Specs == nil || *written.Layout.Specs != "openspec/specs" {
		t.Errorf("specs = %v, want openspec/specs", written.Layout.Specs)
	}
	if written.Layout.Changes == nil || *written.Layout.Changes != "openspec/changes" {
		t.Errorf("changes = %v, want openspec/changes", written.Layout.Changes)
	}
}

func TestCreateAndConfigureSpecLayoutFlagsViaCLI(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, "openspec"), 0o755); err != nil {
		t.Fatalf("MkdirAll(openspec) error = %v", err)
	}
	_, stderr, code := runProject(t, project,
		"--lang", "en", "create",
		"--host", "opencode", "--docs", "docs", "--no-decisions", "--bundle", "dev",
		"--specs", "specs", "--changes", "work/changes",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, stderr)
	}
	written := cliState(t, project)
	if written.Layout.Specs == nil || *written.Layout.Specs != "specs" {
		t.Errorf("specs = %v, want the --specs override", written.Layout.Specs)
	}
	if written.Layout.Changes == nil || *written.Layout.Changes != "work/changes" {
		t.Errorf("changes = %v, want the --changes override", written.Layout.Changes)
	}

	_, stderr, code = runProject(t, project,
		"--lang", "en", "configure", "--specs", "openspec/specs", "--changes", "openspec/changes",
	)
	if code != ExitOK {
		t.Fatalf("configure exit code = %d, want %d: %s", code, ExitOK, stderr)
	}
	updated := cliState(t, project)
	if updated.Layout.Specs == nil || *updated.Layout.Specs != "openspec/specs" {
		t.Errorf("specs = %v, want the configure override", updated.Layout.Specs)
	}
	if updated.Layout.Changes == nil || *updated.Layout.Changes != "openspec/changes" {
		t.Errorf("changes = %v, want the configure override", updated.Layout.Changes)
	}
}

func TestCreateSpecFlagsRequireValuesViaCLI(t *testing.T) {
	for _, flag := range []string{"--specs", "--changes"} {
		t.Run(flag, func(t *testing.T) {
			project := t.TempDir()
			_, stderr, code := runProject(t, project, "create", "--host", "opencode", flag)
			if code != ExitUsage {
				t.Errorf("exit code = %d, want %d", code, ExitUsage)
			}
			want := message(i18n.English, MsgMissingFlagValue, map[string]string{"flag": flag})
			if !strings.Contains(stderr, want) {
				t.Errorf("stderr = %q, want %q", stderr, want)
			}
			if _, err := os.Stat(filepath.Join(project, ".atlas")); !os.IsNotExist(err) {
				t.Errorf(".atlas was created on a usage error: %v", err)
			}
		})
	}
}

func TestConfigureSwitchingToNoneClearsSpecsViaCLI(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, "openspec"), 0o755); err != nil {
		t.Fatalf("MkdirAll(openspec) error = %v", err)
	}
	_, stderr, code := runProject(t, project,
		"--lang", "en", "create",
		"--host", "opencode", "--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, stderr)
	}
	st := cliState(t, project)
	if st.Layout.Specs == nil {
		t.Fatal("specs is nil after creating an openspec project")
	}
	st.SpecEngine = state.SpecEngine{ID: "none"}
	if err := state.Save(filepath.Join(project, ".atlas", "state.json"), st); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}

	_, stderr, code = runProject(t, project, "--lang", "en", "configure")
	if code != ExitOK {
		t.Fatalf("configure exit code = %d, want %d: %s", code, ExitOK, stderr)
	}
	updated := cliState(t, project)
	if updated.Layout.Specs != nil {
		t.Errorf("specs = %v, want absent after switching to none", *updated.Layout.Specs)
	}
}
