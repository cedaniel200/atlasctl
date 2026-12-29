package cli

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/i18n"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func TestMultiBundleVersionsPersistAndDoctorNamesThem(t *testing.T) {
	snapshot := t.TempDir()
	writeCLIFile(t, snapshot, "core/bundle.json", `{"id":"core","version":"0.6.1","requires":[]}`)
	writeCLIFile(t, snapshot, "core/.agents/skills/core.md", "# Core\n")
	writeCLIFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.2","requires":["core"]}`)
	writeCLIFile(t, snapshot, "dev/AGENTS.md", "# Contract\n")

	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	_, errOut, code := runProject(t, project,
		"--lang", "en", "create", "--snapshot", snapshot,
		"--host", "opencode", "--name", "demo", "--description", "Demo", "--domain", "Testing",
		"--package", "N/A", "--docs", "docs", "--no-decisions", "--bundle", "dev", "--content-lang", "en",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}

	written := cliState(t, project)
	if want := []string{"core", "dev"}; !reflect.DeepEqual(written.Bundles, want) {
		t.Errorf("bundles = %v, want %v", written.Bundles, want)
	}
	if written.Content.BundleVersion != "0.6.1" {
		t.Errorf("primary bundle version = %q, want 0.6.1", written.Content.BundleVersion)
	}
	versions := map[string]string{"core": "0.6.1", "dev": "0.6.2"}
	if !reflect.DeepEqual(written.Content.BundleVersions, versions) {
		t.Errorf("state bundle versions = %v, want %v", written.Content.BundleVersions, versions)
	}
	manifest, err := state.LoadManifest(filepath.Join(project, ".atlas", "manifest.json"))
	if err != nil {
		t.Fatalf("LoadManifest() error = %v", err)
	}
	if !reflect.DeepEqual(manifest.BundleVersions, versions) {
		t.Errorf("manifest bundle versions = %v, want %v", manifest.BundleVersions, versions)
	}

	out, errOut, code := runProject(t, project, "--lang", "en", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	catalog := i18n.New(i18n.English)
	wantLine := catalog.T(MsgDoctorBundleVersions, map[string]string{"versions": "core 0.6.1, dev 0.6.2"})
	if !strings.Contains(out, wantLine) {
		t.Errorf("stdout = %q, want %q", out, wantLine)
	}
	for _, marker := range []string{"core 0.6.1", "dev 0.6.2"} {
		if !strings.Contains(out, marker) {
			t.Errorf("stdout = %q, want %q", out, marker)
		}
	}
}

func TestForeignHooksPathReportsChainInstructions(t *testing.T) {
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not available")
	}

	project := t.TempDir()
	gitCLI(t, project, "init", "--quiet")
	gitCLI(t, project, "symbolic-ref", "HEAD", "refs/heads/main")
	gitCLI(t, project, "config", "user.name", "CLI Test")
	gitCLI(t, project, "config", "user.email", "cli@example.test")
	writeCLIFile(t, project, "README.md", "# repo\n")
	gitCLI(t, project, "add", "README.md")
	gitCLI(t, project, "commit", "--quiet", "--no-verify", "-m", "chore: base")
	if _, errOut, code := runProject(t, project, "create", "--host", "opencode"); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	gitCLI(t, project, "config", "--local", "core.hooksPath", ".githooks")

	out, errOut, code := runProject(t, project, "--lang", "en", "check")
	if code != ExitFindings {
		t.Fatalf("check exit code = %d, want %d: %s", code, ExitFindings, errOut)
	}
	catalog := i18n.New(i18n.English)
	if want := catalog.T(MsgCheckHooksForeign, map[string]string{"path": ".githooks"}); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	for _, marker := range []string{"chain", ".atlas/hooks/pre-commit", "never overwrites"} {
		if !strings.Contains(out, marker) {
			t.Errorf("stdout = %q, want %q", out, marker)
		}
	}

	doctorOut, errOut, code := runProject(t, project, "--lang", "en", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	if want := catalog.T(MsgDoctorHooksChain, nil); !strings.Contains(doctorOut, want) {
		t.Errorf("stdout = %q, want %q", doctorOut, want)
	}
	if !strings.Contains(doctorOut, "chain") || !strings.Contains(doctorOut, ".atlas/hooks/pre-commit") {
		t.Errorf("stdout = %q, want the chain instruction", doctorOut)
	}

	spanish, _, code := runProject(t, project, "--lang", "es", "check")
	if code != ExitFindings {
		t.Fatalf("check (es) exit code = %d, want %d", code, ExitFindings)
	}
	if !strings.Contains(spanish, "encadenar") {
		t.Errorf("stdout = %q, want the Spanish chain instruction", spanish)
	}
}

func TestCheckAndDoctorRequireOpenSpecCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	if err := os.MkdirAll(filepath.Join(project, "openspec"), 0o755); err != nil {
		t.Fatalf("MkdirAll(openspec) error = %v", err)
	}
	_, errOut, code := runProject(t, project,
		"--lang", "en", "create",
		"--host", "opencode", "--name", "demo", "--description", "Demo", "--domain", "Testing",
		"--package", "N/A", "--docs", "docs", "--no-decisions", "--bundle", "dev", "--content-lang", "en",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	if written := cliState(t, project); written.SpecEngine.ID != "openspec" {
		t.Fatalf("spec engine = %+v, want openspec", written.SpecEngine)
	}

	emptyPath := t.TempDir()
	environment := map[string]string{"PATH": emptyPath}
	catalog := i18n.New(i18n.English)

	out, errOut, code := runProjectEnv(t, project, environment, "--lang", "en", "check")
	if code != ExitFindings {
		t.Fatalf("check exit code = %d, want %d: %s", code, ExitFindings, errOut)
	}
	if want := catalog.T(MsgCheckSpecCLIMissing, nil); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if strings.Contains(out, catalog.T(MsgCheckSummaryOK, nil)) {
		t.Errorf("stdout = %q, want no green summary", out)
	}

	doctorOut, errOut, code := runProjectEnv(t, project, environment, "--lang", "en", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	if want := catalog.T(MsgDoctorSpecCLIMissing, nil); !strings.Contains(doctorOut, want) {
		t.Errorf("stdout = %q, want %q", doctorOut, want)
	}
	if want := catalog.T(MsgDoctorNextSpecCLI, nil); !strings.Contains(doctorOut, want) {
		t.Errorf("stdout = %q, want %q", doctorOut, want)
	}
	if strings.Contains(doctorOut, catalog.T(MsgDoctorNextNone, nil)) {
		t.Errorf("stdout = %q, want a non-empty next action", doctorOut)
	}
}

func bogusSpecProject(t *testing.T) string {
	t.Helper()
	project := t.TempDir()
	_, errOut, code := runProject(t, project,
		"--lang", "en", "create",
		"--host", "opencode", "--name", "demo", "--description", "Demo", "--domain", "Testing",
		"--package", "N/A", "--docs", "docs", "--no-decisions", "--bundle", "dev", "--content-lang", "en",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	writeCLIFile(t, project, "go.mod", "module example\n")
	written := cliState(t, project)
	written.SpecEngine = state.SpecEngine{ID: "bogus", Root: "spec"}
	if err := state.Save(filepath.Join(project, ".atlas", "state.json"), written); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}
	return project
}

func assertUnknownSpecError(t *testing.T, stderr string) {
	t.Helper()
	for _, want := range []string{`unknown spec engine "bogus"`, "openspec, none"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr = %q, want %q", stderr, want)
		}
	}
}

func TestCommandsRejectUnknownSpecEngineWithoutMutatingViaCLI(t *testing.T) {
	cases := []struct {
		name  string
		args  []string
		check func(t *testing.T, project string)
	}{
		{name: "override", args: []string{"override", "AGENTS.md"}},
		{
			name: "profile detect --write",
			args: []string{"profile", "detect", "--write"},
			check: func(t *testing.T, project string) {
				if _, err := os.Stat(filepath.Join(project, ".atlas", "profiles", "go.yaml")); !os.IsNotExist(err) {
					t.Errorf("profile written despite unknown spec engine: %v", err)
				}
			},
		},
		{name: "adopt", args: []string{"adopt", "--host", "opencode"}},
		{
			name: "migrate --yes",
			args: []string{"migrate", "--yes"},
			check: func(t *testing.T, project string) {
				backups, err := filepath.Glob(filepath.Join(project, ".atlas", "backups", "*"))
				if err != nil || len(backups) != 0 {
					t.Errorf("backups = %v (%v), want none", backups, err)
				}
			},
		},
		{name: "doctor", args: []string{"doctor"}},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			project := bogusSpecProject(t)
			stateBefore := readCLIFile(t, project, ".atlas/state.json")
			manifestBefore := readCLIFile(t, project, ".atlas/manifest.json")

			_, errOut, code := runProject(t, project, testCase.args...)
			if code != ExitError {
				t.Fatalf("exit code = %d, want %d: %s", code, ExitError, errOut)
			}
			assertUnknownSpecError(t, errOut)
			if got := readCLIFile(t, project, ".atlas/state.json"); got != stateBefore {
				t.Error("state changed despite the unknown spec engine")
			}
			if got := readCLIFile(t, project, ".atlas/manifest.json"); got != manifestBefore {
				t.Error("manifest changed despite the unknown spec engine")
			}
			if _, err := os.Stat(filepath.Join(project, ".atlas", "lock")); !os.IsNotExist(err) {
				t.Errorf("lock survived the rejected command: %v", err)
			}
			if testCase.check != nil {
				testCase.check(t, project)
			}
		})
	}
}
