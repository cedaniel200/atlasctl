package commands

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/spec"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func configuredSpecProject(t *testing.T, engine state.SpecEngine) string {
	t.Helper()
	project := t.TempDir()
	if _, err := Create(request(t, project, setup.Answers{Host: "opencode"})); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	written := readState(t, project)
	written.SpecEngine = engine
	statePath := filepath.Join(project, ".atlas", "state.json")
	if err := state.Save(statePath, written); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}
	return project
}

func specFakeOpenSpec(t *testing.T, exitCode int, output string) string {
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
	t.Setenv("PATH", bin)
	t.Setenv("OPENSPEC_LOG", log)
	return log
}

func specReadInvocation(t *testing.T, log string) []string {
	t.Helper()
	data, err := os.ReadFile(log)
	if err != nil {
		t.Fatalf("ReadFile(log) error = %v", err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

func projectSnapshot(t *testing.T, project string) map[string]string {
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

func TestSpecActionRejectsUnconfiguredProject(t *testing.T) {
	project := t.TempDir()
	for _, kind := range []SpecActionKind{SpecValidate, SpecArchive, SpecSync} {
		err := SpecAction(SpecActionRequest{Project: project, Kind: kind, Change: "demo"})
		if !errors.Is(err, ErrNotConfigured) {
			t.Errorf("%s error = %v, want ErrNotConfigured", kind, err)
		}
	}
}

func TestSpecActionNoneEngineReportsNotApplicableWithoutWriting(t *testing.T) {
	project := configuredSpecProject(t, state.SpecEngine{ID: "none"})
	before := projectSnapshot(t, project)
	for _, kind := range []SpecActionKind{SpecValidate, SpecArchive, SpecSync} {
		err := SpecAction(SpecActionRequest{Project: project, Kind: kind, Change: "demo"})
		if !errors.Is(err, spec.ErrNotApplicable) {
			t.Errorf("%s error = %v, want ErrNotApplicable", kind, err)
		}
	}
	if after := projectSnapshot(t, project); !reflect.DeepEqual(after, before) {
		t.Errorf("project changed after not-applicable actions")
	}
}

func TestSpecActionUnknownEngineListsSupportedAdapters(t *testing.T) {
	project := configuredSpecProject(t, state.SpecEngine{ID: "bogus", Root: "spec"})
	before := projectSnapshot(t, project)
	for _, kind := range []SpecActionKind{SpecValidate, SpecArchive, SpecSync} {
		err := SpecAction(SpecActionRequest{Project: project, Kind: kind, Change: "demo"})
		if err == nil {
			t.Fatalf("%s error = nil, want the unknown adapter rejected", kind)
		}
		for _, want := range []string{"unknown spec engine", "bogus", "openspec", "none"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s error = %q, want %q", kind, err, want)
			}
		}
	}
	if after := projectSnapshot(t, project); !reflect.DeepEqual(after, before) {
		t.Errorf("project changed after unknown-adapter actions")
	}
}

func TestSpecActionRejectsInvalidChangeNames(t *testing.T) {
	project := configuredSpecProject(t, state.SpecEngine{ID: "openspec", Root: "openspec"})
	log := specFakeOpenSpec(t, 0, "")
	for _, change := range []string{"", "   ", "-flag"} {
		for _, kind := range []SpecActionKind{SpecValidate, SpecArchive, SpecSync} {
			err := SpecAction(SpecActionRequest{Project: project, Kind: kind, Change: change})
			if !errors.Is(err, ErrInvalidChange) {
				t.Errorf("%s(%q) error = %v, want ErrInvalidChange", kind, change, err)
			}
		}
	}
	if _, err := os.Stat(log); !os.IsNotExist(err) {
		t.Errorf("the CLI was invoked for an invalid change: %v", err)
	}
}

func TestSpecActionDelegatesToOpenSpec(t *testing.T) {
	project := configuredSpecProject(t, state.SpecEngine{ID: "openspec", Root: "openspec"})
	cases := []struct {
		kind SpecActionKind
		want []string
	}{
		{SpecValidate, []string{"validate", "--no-interactive", "--type", "change", "demo"}},
		{SpecArchive, []string{"archive", "--yes", "demo"}},
		{SpecSync, []string{"sync", "demo"}},
	}
	for _, testCase := range cases {
		t.Run(string(testCase.kind), func(t *testing.T) {
			log := specFakeOpenSpec(t, 0, "")
			err := SpecAction(SpecActionRequest{Project: project, Kind: testCase.kind, Change: "demo"})
			if err != nil {
				t.Fatalf("SpecAction() error = %v", err)
			}
			if got := specReadInvocation(t, log); !reflect.DeepEqual(got, testCase.want) {
				t.Errorf("invocation = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestSpecActionSurfacesOpenSpecFailure(t *testing.T) {
	project := configuredSpecProject(t, state.SpecEngine{ID: "openspec", Root: "openspec"})
	before := projectSnapshot(t, project)
	specFakeOpenSpec(t, 1, "boom")

	for _, kind := range []SpecActionKind{SpecValidate, SpecArchive, SpecSync} {
		err := SpecAction(SpecActionRequest{Project: project, Kind: kind, Change: "demo"})
		if err == nil {
			t.Fatalf("%s error = nil, want the CLI error", kind)
		}
		for _, want := range []string{string(kind), "boom"} {
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%s error = %q, want %q", kind, err, want)
			}
		}
	}
	if after := projectSnapshot(t, project); !reflect.DeepEqual(after, before) {
		t.Errorf("project changed after failed actions")
	}
}

func TestSpecActionMissingOpenSpecCLI(t *testing.T) {
	project := configuredSpecProject(t, state.SpecEngine{ID: "openspec", Root: "openspec"})
	before := projectSnapshot(t, project)
	t.Setenv("PATH", t.TempDir())

	for _, kind := range []SpecActionKind{SpecValidate, SpecArchive, SpecSync} {
		err := SpecAction(SpecActionRequest{Project: project, Kind: kind, Change: "demo"})
		if err == nil {
			t.Fatalf("%s error = nil, want a missing CLI error", kind)
		}
		if !strings.Contains(err.Error(), "openspec") || !strings.Contains(err.Error(), "install") {
			t.Errorf("%s error = %q, want an actionable installation message", kind, err)
		}
	}
	if after := projectSnapshot(t, project); !reflect.DeepEqual(after, before) {
		t.Errorf("project changed after missing-CLI actions")
	}
}
