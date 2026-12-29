package cli

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/i18n"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func createSpecCLIProject(t *testing.T, engine state.SpecEngine) string {
	t.Helper()
	project := t.TempDir()
	_, errOut, code := runProject(t, project,
		"create", "--host", "opencode", "--name", "demo", "--description", "Demo",
		"--domain", "Testing", "--package", "N/A", "--docs", "docs", "--no-decisions",
		"--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	statePath := filepath.Join(project, ".atlas", "state.json")
	loaded, err := state.Load(statePath)
	if err != nil {
		t.Fatalf("state.Load() error = %v", err)
	}
	loaded.SpecEngine = engine
	if err := state.Save(statePath, loaded); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}
	return project
}

func fakeOpenSpecCLI(t *testing.T, exitCode int, output string) (string, string) {
	t.Helper()
	bin := t.TempDir()
	log := filepath.Join(t.TempDir(), "openspec.log")
	script := "#!/bin/sh\n" +
		"for argument in \"$@\"; do printf '%s\\n' \"$argument\" >> \"$OPENSPEC_LOG\"; done\n"
	if output != "" {
		script += fmt.Sprintf("printf '%%s\\n' %q >&2\n", output)
	}
	script += fmt.Sprintf("exit %d\n", exitCode)
	if err := os.WriteFile(filepath.Join(bin, "openspec"), []byte(script), 0o755); err != nil {
		t.Fatalf("WriteFile(fake openspec) error = %v", err)
	}
	return bin, log
}

func readOpenSpecArgs(t *testing.T, log string) []string {
	t.Helper()
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatalf("ReadFile(log) error = %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

func cliSnapshot(t *testing.T, project string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(project, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		relative, err := filepath.Rel(project, path)
		if err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		files[filepath.ToSlash(relative)] = fmt.Sprintf("%v:%s", info.Mode().Perm(), data)
		return nil
	})
	if err != nil {
		t.Fatalf("WalkDir() error = %v", err)
	}
	return files
}

func TestSpecCommandsUsageViaCLI(t *testing.T) {
	project := t.TempDir()
	for _, command := range []string{"validate", "archive", "sync"} {
		want := message(i18n.English, MsgSpecUsage, map[string]string{"command": command})
		for _, args := range [][]string{{command}, {command, "one", "two"}} {
			stdout, stderr, code := runProject(t, project, append([]string{"--lang", "en"}, args...)...)
			if code != ExitUsage {
				t.Errorf("%v exit code = %d, want %d", args, code, ExitUsage)
			}
			if stdout != "" {
				t.Errorf("%v stdout = %q, want empty", args, stdout)
			}
			if stderr != want {
				t.Errorf("%v stderr = %q, want %q", args, stderr, want)
			}
		}
		wantSpanish := message(i18n.Spanish, MsgSpecUsage, map[string]string{"command": command})
		_, stderr, code := runProject(t, project, "--lang", "es", command)
		if code != ExitUsage {
			t.Errorf("spanish %s exit code = %d, want %d", command, code, ExitUsage)
		}
		if stderr != wantSpanish {
			t.Errorf("spanish %s stderr = %q, want %q", command, stderr, wantSpanish)
		}
	}
}

func TestSpecCommandsNotConfiguredViaCLI(t *testing.T) {
	project := t.TempDir()
	for _, command := range []string{"validate", "archive", "sync"} {
		stdout, stderr, code := runProject(t, project, "--lang", "en", command, "demo")
		if code != ExitUsage {
			t.Errorf("%s exit code = %d, want %d", command, code, ExitUsage)
		}
		if stdout != "" {
			t.Errorf("%s stdout = %q, want empty", command, stdout)
		}
		if want := message(i18n.English, MsgSpecNotConfigured, nil); stderr != want {
			t.Errorf("%s stderr = %q, want %q", command, stderr, want)
		}
	}
}

func TestSpecCommandsNoneEngineViaCLI(t *testing.T) {
	project := createSpecCLIProject(t, state.SpecEngine{ID: "none"})
	before := cliSnapshot(t, project)
	emptyPath := t.TempDir()
	for _, command := range []string{"validate", "archive", "sync"} {
		stdout, stderr, code := runProjectEnv(t, project, map[string]string{"PATH": emptyPath},
			"--lang", "en", command, "demo")
		if code != ExitOK {
			t.Errorf("%s exit code = %d, want %d: %s", command, code, ExitOK, stderr)
		}
		if want := message(i18n.English, MsgSpecNotApplicable, map[string]string{"command": command}); stdout != want {
			t.Errorf("%s stdout = %q, want %q", command, stdout, want)
		}
		if stderr != "" {
			t.Errorf("%s stderr = %q, want empty", command, stderr)
		}
	}
	if after := cliSnapshot(t, project); !reflect.DeepEqual(after, before) {
		t.Errorf("project changed after not-applicable commands")
	}
}

func TestSpecCommandsDelegateToOpenSpecViaCLI(t *testing.T) {
	cases := []struct {
		command string
		args    []string
		done    string
	}{
		{"validate", []string{"validate", "--no-interactive", "--type", "change", "demo"}, MsgValidateDone},
		{"archive", []string{"archive", "--yes", "demo"}, MsgArchiveDone},
		{"sync", []string{"sync", "demo"}, MsgSyncDone},
	}
	for _, testCase := range cases {
		t.Run(testCase.command, func(t *testing.T) {
			project := createSpecCLIProject(t, state.SpecEngine{ID: "openspec", Root: "openspec"})
			before := cliSnapshot(t, project)
			bin, log := fakeOpenSpecCLI(t, 0, "")
			t.Setenv("PATH", bin)
			t.Setenv("OPENSPEC_LOG", log)

			stdout, stderr, code := runProjectEnv(t, project, map[string]string{"PATH": bin, "OPENSPEC_LOG": log},
				"--lang", "en", testCase.command, "demo")
			if code != ExitOK {
				t.Fatalf("%s exit code = %d, want %d: %s", testCase.command, code, ExitOK, stderr)
			}
			if want := message(i18n.English, testCase.done, map[string]string{"change": "demo"}); stdout != want {
				t.Errorf("%s stdout = %q, want %q", testCase.command, stdout, want)
			}
			if stderr != "" {
				t.Errorf("%s stderr = %q, want empty", testCase.command, stderr)
			}
			if got := readOpenSpecArgs(t, log); !reflect.DeepEqual(got, testCase.args) {
				t.Errorf("openspec invocation = %v, want %v", got, testCase.args)
			}
			if after := cliSnapshot(t, project); !reflect.DeepEqual(after, before) {
				t.Errorf("project changed after %s", testCase.command)
			}
		})
	}
}

func TestSpecCommandsSurfaceOpenSpecFailureViaCLI(t *testing.T) {
	for _, command := range []string{"validate", "archive", "sync"} {
		t.Run(command, func(t *testing.T) {
			project := createSpecCLIProject(t, state.SpecEngine{ID: "openspec", Root: "openspec"})
			before := cliSnapshot(t, project)
			bin, log := fakeOpenSpecCLI(t, 1, "boom")
			t.Setenv("PATH", bin)
			t.Setenv("OPENSPEC_LOG", log)

			stdout, stderr, code := runProjectEnv(t, project, map[string]string{"PATH": bin, "OPENSPEC_LOG": log},
				"--lang", "en", command, "demo")
			if code != ExitError {
				t.Errorf("%s exit code = %d, want %d", command, code, ExitError)
			}
			if stdout != "" {
				t.Errorf("%s stdout = %q, want empty", command, stdout)
			}
			prefix := i18n.New(i18n.English).T(MsgSpecFailed, map[string]string{"command": command, "error": ""})
			for _, want := range []string{prefix, "boom", "demo"} {
				if !strings.Contains(stderr, want) {
					t.Errorf("%s stderr = %q, want %q", command, stderr, want)
				}
			}
			if after := cliSnapshot(t, project); !reflect.DeepEqual(after, before) {
				t.Errorf("project changed after failed %s", command)
			}
		})
	}
}

func TestSpecCommandsMissingOpenSpecCLIViaCLI(t *testing.T) {
	emptyPath := t.TempDir()
	for _, command := range []string{"validate", "archive", "sync"} {
		t.Run(command, func(t *testing.T) {
			project := createSpecCLIProject(t, state.SpecEngine{ID: "openspec", Root: "openspec"})
			before := cliSnapshot(t, project)
			t.Setenv("PATH", emptyPath)

			stdout, stderr, code := runProjectEnv(t, project, map[string]string{"PATH": emptyPath},
				"--lang", "en", command, "demo")
			if code != ExitError {
				t.Errorf("%s exit code = %d, want %d", command, code, ExitError)
			}
			if stdout != "" {
				t.Errorf("%s stdout = %q, want empty", command, stdout)
			}
			for _, want := range []string{"install", "openspec", "does not download tools"} {
				if !strings.Contains(stderr, want) {
					t.Errorf("%s stderr = %q, want %q", command, stderr, want)
				}
			}
			if after := cliSnapshot(t, project); !reflect.DeepEqual(after, before) {
				t.Errorf("project changed after missing-CLI %s", command)
			}
		})
	}
}

func TestSpecCommandsUnknownEngineViaCLI(t *testing.T) {
	emptyPath := t.TempDir()
	for _, command := range []string{"validate", "archive", "sync"} {
		t.Run(command, func(t *testing.T) {
			project := createSpecCLIProject(t, state.SpecEngine{ID: "bogus", Root: "spec"})
			before := cliSnapshot(t, project)
			t.Setenv("PATH", emptyPath)

			stdout, stderr, code := runProjectEnv(t, project, map[string]string{"PATH": emptyPath},
				"--lang", "en", command, "demo")
			if code != ExitError {
				t.Errorf("%s exit code = %d, want %d", command, code, ExitError)
			}
			if stdout != "" {
				t.Errorf("%s stdout = %q, want empty", command, stdout)
			}
			for _, want := range []string{"unknown spec engine", "bogus", "openspec, none"} {
				if !strings.Contains(stderr, want) {
					t.Errorf("%s stderr = %q, want %q", command, stderr, want)
				}
			}
			if after := cliSnapshot(t, project); !reflect.DeepEqual(after, before) {
				t.Errorf("project changed after unknown-adapter %s", command)
			}
		})
	}
}
