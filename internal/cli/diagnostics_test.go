package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/cedaniel200/atlasctl/internal/commands"
	"github.com/cedaniel200/atlasctl/internal/hooks"
	"github.com/cedaniel200/atlasctl/internal/i18n"
	"github.com/cedaniel200/atlasctl/internal/projectlock"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func TestCheckAcceptsSnapshotViaCLI(t *testing.T) {
	snapshot := t.TempDir()
	writeCLIFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
	writeCLIFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\nLanguage: {{LANGUAGE_USER}}\n")
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	if _, errOut, code := runProject(t, project,
		"create", "--snapshot", snapshot, "--host", "opencode", "--name", "demo",
		"--description", "Demo", "--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev", "--content-lang", "en",
	); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	writeCLIFile(t, project, "AGENTS.md", "adopted edit\n")
	if _, errOut, code := runProject(t, project, "override", "AGENTS.md"); code != ExitOK {
		t.Fatalf("override exit code = %d, want %d: %s", code, ExitOK, errOut)
	}

	out, errOut, code := runProject(t, project, "--lang", "en", "check", "--snapshot", snapshot)
	if code != ExitOK {
		t.Fatalf("check exit code = %d, want %d: %s / %s", code, ExitOK, out, errOut)
	}
	if strings.Contains(out, "override AGENTS.md") {
		t.Errorf("check output = %q, want no stale override with the same snapshot", out)
	}
}

func TestCheckWithoutStateViaCLI(t *testing.T) {
	project := t.TempDir()
	_, errOut, code := runProject(t, project, "--lang", "es", "check")
	if code != ExitUsage {
		t.Errorf("exit code = %d, want %d", code, ExitUsage)
	}
	if want := i18n.New(i18n.Spanish).T(MsgCheckNotConfigured, nil); !strings.Contains(errOut, want) {
		t.Errorf("stderr = %q, want %q", errOut, want)
	}
}

func TestCheckSucceedsWithoutRecommendations(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	_, _, code := runProject(t, project,
		"--lang", "es", "create",
		"--host", "opencode", "--name", "demo", "--description", "Demo project",
		"--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}

	out, errOut, code := runProject(t, project, "--lang", "es", "check")
	if code != ExitOK {
		t.Fatalf("check exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	if want := i18n.New(i18n.Spanish).T(MsgCheckSummaryOK, nil); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func TestCheckReportsPendingAndDispatcherPermission(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	_, _, code := runProject(t, project, "create", "--host", "opencode")
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	dispatcher := filepath.Join(project, filepath.FromSlash(hooks.DispatcherPath))
	if err := os.Chmod(dispatcher, 0o644); err != nil {
		t.Fatalf("Chmod(dispatcher) error = %v", err)
	}

	out, errOut, code := runProject(t, project, "--lang", "en", "check")
	if code != ExitFindings {
		t.Fatalf("check exit code = %d, want %d: %s", code, ExitFindings, errOut)
	}
	catalog := i18n.New(i18n.English)
	for id, args := range map[string]map[string]string{
		MsgCheckStatePending:         nil,
		MsgCheckDispatcherPermission: nil,
		MsgCheckSummaryFindings:      {"count": "7"},
	} {
		if want := catalog.T(id, args); !strings.Contains(out, want) {
			t.Errorf("stdout = %q, want %q", out, want)
		}
	}
}

func TestCheckDistinguishesDispatcherContentAndPermission(t *testing.T) {
	project := t.TempDir()
	_, _, code := runProject(t, project, "create", "--host", "opencode")
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	dispatcher := filepath.Join(project, filepath.FromSlash(hooks.DispatcherPath))
	if err := os.Chmod(dispatcher, 0o644); err != nil {
		t.Fatalf("Chmod(dispatcher) error = %v", err)
	}

	out, _, code := runProject(t, project, "--lang", "en", "check")
	if code != ExitFindings {
		t.Fatalf("check exit code = %d, want %d", code, ExitFindings)
	}
	if want := i18n.New(i18n.English).T(MsgCheckDispatcherPermission, nil); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want the permission message %q", out, want)
	}

	if err := os.WriteFile(dispatcher, []byte("#!/bin/sh\necho edited\n"), 0o755); err != nil {
		t.Fatalf("WriteFile(dispatcher) error = %v", err)
	}
	out, _, code = runProject(t, project, "--lang", "en", "check")
	if code != ExitFindings {
		t.Fatalf("check exit code = %d, want %d", code, ExitFindings)
	}
	catalog := i18n.New(i18n.English)
	if want := catalog.T(MsgCheckDispatcherModified, nil); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want the edited-content message %q", out, want)
	}
	if !strings.Contains(out, catalog.T(MsgCheckNo, nil)) && strings.Contains(out, catalog.T(MsgCheckDispatcherPermission, nil)) {
		t.Errorf("stdout = %q, want the permission message replaced", out)
	}
}

func TestCheckUnreadableStateIsError(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".atlas"), 0o755); err != nil {
		t.Fatalf("MkdirAll(.atlas) error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, ".atlas", "state.json"), []byte("{"), 0o644); err != nil {
		t.Fatalf("WriteFile(state) error = %v", err)
	}

	_, errOut, code := runProject(t, project, "check")
	if code != ExitError {
		t.Errorf("exit code = %d, want %d", code, ExitError)
	}
	if errOut == "" {
		t.Error("stderr is empty, want the inspection error")
	}
}

func TestApplyRestoresDispatcherAndCheckConfirms(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	_, _, code := runProject(t, project,
		"--lang", "es", "create",
		"--host", "opencode", "--name", "demo", "--description", "Demo project",
		"--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	dispatcher := filepath.Join(project, filepath.FromSlash(hooks.DispatcherPath))
	if err := os.Chmod(dispatcher, 0o644); err != nil {
		t.Fatalf("Chmod(dispatcher) error = %v", err)
	}

	if _, _, code := runProject(t, project, "--lang", "es", "check"); code != ExitFindings {
		t.Fatalf("check exit code = %d, want %d", code, ExitFindings)
	}
	if _, errOut, code := runProject(t, project, "--lang", "es", "apply"); code != ExitOK {
		t.Fatalf("apply exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	info, err := os.Stat(dispatcher)
	if err != nil {
		t.Fatalf("Stat(dispatcher) error = %v", err)
	}
	if info.Mode().Perm() != 0o755 {
		t.Errorf("dispatcher mode = %o, want 0755", info.Mode().Perm())
	}
	out, errOut, code := runProject(t, project, "--lang", "es", "check")
	if code != ExitOK {
		t.Fatalf("check exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	if want := i18n.New(i18n.Spanish).T(MsgCheckDispatcherOK, nil); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func TestDoctorViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	_, _, code := runProject(t, project,
		"--lang", "es", "create",
		"--host", "opencode", "--name", "demo", "--description", "Demo project",
		"--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}

	out, errOut, code := runProject(t, project, "--lang", "es", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	catalog := i18n.New(i18n.Spanish)
	lines := []struct {
		id   string
		args map[string]string
	}{
		{MsgDoctorTitle, nil},
		{MsgDoctorBinary, map[string]string{"version": commands.EngineVersion}},
		{MsgDoctorState, map[string]string{"schema": "2", "engine": commands.EngineVersion}},
		{MsgDoctorBundleVersion, map[string]string{"version": "0.6.0"}},
		{MsgDoctorHost, map[string]string{"id": "opencode", "source": catalog.T("doctor.source.flag", nil)}},
		{MsgDoctorSpecNone, nil},
		{MsgDoctorSetupComplete, nil},
		{MsgDoctorProfile, map[string]string{"profile": "go"}},
		{MsgDoctorNextNone, nil},
	}
	for _, line := range lines {
		if want := catalog.T(line.id, line.args); !strings.Contains(out, want) {
			t.Errorf("stdout = %q, want %q", out, want)
		}
	}
}

func TestCheckReportsVersionMismatchViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	_, _, code := runProject(t, project,
		"--lang", "es", "create",
		"--host", "opencode", "--name", "demo", "--description", "Demo project",
		"--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	written := cliState(t, project)
	written.EngineVersion = "0.7.0"
	if err := state.Save(filepath.Join(project, ".atlas", "state.json"), written); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}

	out, errOut, code := runProject(t, project, "--lang", "es", "check")
	if code != ExitFindings {
		t.Fatalf("check exit code = %d, want %d: %s", code, ExitFindings, errOut)
	}
	catalog := i18n.New(i18n.Spanish)
	if want := catalog.T(MsgCheckVersionError, map[string]string{
		"error": "commands: project state requires atlasctl >= 0.7.0; this binary is " + commands.EngineVersion,
	}); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func TestDoctorReportsVersionMismatchViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	_, _, code := runProject(t, project,
		"--lang", "es", "create",
		"--host", "opencode", "--name", "demo", "--description", "Demo project",
		"--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	written := cliState(t, project)
	written.EngineVersion = "0.7.0"
	if err := state.Save(filepath.Join(project, ".atlas", "state.json"), written); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}

	out, errOut, code := runProject(t, project, "--lang", "es", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	catalog := i18n.New(i18n.Spanish)
	if want := catalog.T(MsgDoctorVersionError, map[string]string{
		"error": "commands: project state requires atlasctl >= 0.7.0; this binary is " + commands.EngineVersion,
	}); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if want := catalog.T(MsgDoctorNextReview, nil); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func TestDoctorReportsStaleOverrideViaCLI(t *testing.T) {
	writeSnapshot := func(t *testing.T, base string) string {
		t.Helper()
		snapshot := t.TempDir()
		writeCLIFile(t, snapshot, "dev/bundle.json", `{"id":"dev","version":"0.6.0","requires":[]}`)
		writeCLIFile(t, snapshot, "dev/AGENTS.md", "# {{PROJECT_NAME}}\n\nLanguage: {{LANGUAGE_USER}}\n\n"+base)
		return snapshot
	}
	v1 := writeSnapshot(t, "base v1\n")
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	if _, errOut, code := runProject(t, project,
		"create", "--snapshot", v1, "--host", "opencode", "--name", "demo",
		"--description", "Demo", "--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev", "--content-lang", "en",
	); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	writeCLIFile(t, project, "AGENTS.md", "adopted edit\n")
	if _, errOut, code := runProject(t, project, "override", "AGENTS.md"); code != ExitOK {
		t.Fatalf("override exit code = %d, want %d: %s", code, ExitOK, errOut)
	}

	v2 := writeSnapshot(t, "base v2\n")
	out, errOut, code := runProject(t, project, "--lang", "es", "doctor", "--snapshot", v2)
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	catalog := i18n.New(i18n.Spanish)
	if !strings.Contains(out, "override AGENTS.md") {
		t.Errorf("stdout = %q, want the stale override line", out)
	}
	if want := catalog.T(MsgDoctorNextReview, nil); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func writeCLIV1Project(t *testing.T, project string) {
	t.Helper()
	writeCLIFile(t, project, ".atlas/state.json", `{
  "bootstrap_version": 1,
  "template_version": "0.4.0",
  "status": "configured",
  "host": "opencode",
  "host_source": "env",
  "language": {"user": "es", "agent": "en"},
  "architecture": {"stance": "custom", "notes": ""},
  "profile": "node-scripts",
  "stacks": [{"id": "node-scripts"}],
  "packs": [],
  "optional_agents": [],
  "preferences": {},
  "docs": {"root": "docs"}
}
`)
	writeCLIFile(t, project, ".atlas/manifest.json", `{
  "template_version": "0.4.0",
  "generated_at": "2026-11-22T01:45:29Z",
  "files": {
    "AGENTS.md": {"origin": "core", "sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "ownership": "managed"}
  }
}
`)
	writeCLIFile(t, project, "AGENTS.md", "base\n")
}

func TestCheckAndDoctorReportLockWithoutStateViaCLI(t *testing.T) {
	project := t.TempDir()
	if _, _, code := runProject(t, project, "create", "--host", "opencode"); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	if err := os.Remove(filepath.Join(project, ".atlas", "state.json")); err != nil {
		t.Fatalf("Remove(state) error = %v", err)
	}
	lock, err := projectlock.Acquire(project)
	if err != nil {
		t.Fatalf("Acquire() error = %v", err)
	}
	defer func() { _ = lock.Release() }()

	out, errOut, code := runProject(t, project, "--lang", "en", "check")
	if code != ExitUsage {
		t.Fatalf("check exit code = %d, want %d", code, ExitUsage)
	}
	if !strings.Contains(out, ".atlas/lock") || !strings.Contains(errOut, i18n.New(i18n.English).T(MsgCheckNotConfigured, nil)) {
		t.Errorf("check stdout/stderr = %q / %q, want the lock and not-configured message", out, errOut)
	}
	out, errOut, code = runProject(t, project, "--lang", "en", "doctor")
	if code != ExitUsage {
		t.Fatalf("doctor exit code = %d, want %d", code, ExitUsage)
	}
	if !strings.Contains(out, ".atlas/lock") || !strings.Contains(errOut, i18n.New(i18n.English).T(MsgDoctorNotConfigured, nil)) {
		t.Errorf("doctor stdout/stderr = %q / %q, want the lock and not-configured message", out, errOut)
	}
}

func TestCheckReportsMigrationRequiredViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIV1Project(t, project)
	out, errOut, code := runProject(t, project, "--lang", "es", "check")
	if code != ExitFindings {
		t.Fatalf("check exit code = %d, want %d: %s", code, ExitFindings, errOut)
	}
	if want := i18n.New(i18n.Spanish).T(MsgCheckMigrationRequired, nil); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func TestDoctorReportsMigrationRequiredViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIV1Project(t, project)
	out, errOut, code := runProject(t, project, "--lang", "es", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	catalog := i18n.New(i18n.Spanish)
	for _, id := range []string{MsgDoctorMigrationRequired, MsgDoctorNextMigrate} {
		if want := catalog.T(id, nil); !strings.Contains(out, want) {
			t.Errorf("stdout = %q, want %q", out, want)
		}
	}
}

func TestDoctorExplainHostViaCLI(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".claude"), 0o755); err != nil {
		t.Fatalf("MkdirAll(.claude) error = %v", err)
	}
	if _, _, code := runProject(t, project, "create", "--host", "opencode"); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}

	out, errOut, code := runProject(t, project, "--lang", "en", "doctor", "--explain-host")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	catalog := i18n.New(i18n.English)
	if want := catalog.T(MsgDoctorExplainHeader, nil); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	for _, id := range []string{"opencode", "claude", "cursor", "codex"} {
		if !strings.Contains(out, id+": signals ") {
			t.Errorf("stdout = %q, want the evidence line for %s", out, id)
		}
	}
	if want := catalog.T(MsgDoctorExplainItem, map[string]string{
		"id": "claude", "signals": catalog.T(MsgCheckNone, nil), "paths": ".claude",
		"verification": catalog.T("doctor.verification.unverified", nil),
	}); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func TestDoctorTranslatesMachineValues(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".claude"), 0o755); err != nil {
		t.Fatalf("MkdirAll(.claude) error = %v", err)
	}
	if _, _, code := runProject(t, project, "create", "--host", "opencode"); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}

	out, errOut, code := runProject(t, project, "--lang", "es", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	catalog := i18n.New(i18n.Spanish)
	for _, id := range []string{"doctor.source.flag", "doctor.reason.project", "doctor.verification.unverified"} {
		if want := catalog.T(id, nil); !strings.Contains(out, want) {
			t.Errorf("stdout = %q, want %q", out, want)
		}
	}
	for _, raw := range []string{"flag (", "project (", "unverified"} {
		if strings.Contains(out, raw) {
			t.Errorf("stdout = %q, want the machine value %q translated", out, raw)
		}
	}
}

func TestDoctorHooksLineIsComplete(t *testing.T) {
	project := t.TempDir()
	if _, _, code := runProject(t, project, "create", "--host", "opencode"); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}

	out, _, code := runProject(t, project, "--lang", "en", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d", code, ExitOK)
	}
	catalog := i18n.New(i18n.English)
	want := catalog.T(MsgDoctorHooks, map[string]string{
		"repository": catalog.T(MsgCheckNo, nil),
		"path":       "unset",
		"dispatcher": catalog.T(MsgCheckNo, nil),
		"guards":     catalog.T(MsgCheckNo, nil),
		"active":     catalog.T(MsgCheckNo, nil),
	})
	if !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func TestDoctorReportsManifestMissingAndNextApply(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	_, _, code := runProject(t, project,
		"--lang", "es", "create",
		"--host", "opencode", "--name", "demo", "--description", "Demo project",
		"--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	if err := os.Remove(filepath.Join(project, ".atlas", "manifest.json")); err != nil {
		t.Fatalf("Remove(manifest) error = %v", err)
	}

	out, _, code := runProject(t, project, "--lang", "es", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d", code, ExitOK)
	}
	catalog := i18n.New(i18n.Spanish)
	for _, id := range []string{MsgDoctorManifestMissing, MsgDoctorNextApply} {
		if want := catalog.T(id, nil); !strings.Contains(out, want) {
			t.Errorf("stdout = %q, want %q", out, want)
		}
	}
}

func TestDoctorReportsDriftAndRecommendsApply(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	_, _, code := runProject(t, project,
		"--lang", "es", "create",
		"--host", "opencode", "--name", "demo", "--description", "Demo project",
		"--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	)
	if code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	writeCLIFile(t, project, "AGENTS.md", "edited\n")

	out, _, code := runProject(t, project, "--lang", "es", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d", code, ExitOK)
	}
	catalog := i18n.New(i18n.Spanish)
	if want := catalog.T(MsgDoctorDrift, map[string]string{"count": "1", "paths": "AGENTS.md"}); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
	if want := catalog.T(MsgDoctorNextApply, nil); !strings.Contains(out, want) {
		t.Errorf("stdout = %q, want %q", out, want)
	}
}

func TestDoctorFailsOnUnknownSpecWithoutWriting(t *testing.T) {
	project := t.TempDir()
	if _, _, code := runProject(t, project, "create", "--host", "opencode"); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	written := cliState(t, project)
	written.SpecEngine = state.SpecEngine{ID: "bogus", Root: "spec"}
	if err := state.Save(filepath.Join(project, ".atlas", "state.json"), written); err != nil {
		t.Fatalf("state.Save() error = %v", err)
	}
	stateBefore := readCLIFile(t, project, ".atlas/state.json")
	manifestBefore := readCLIFile(t, project, ".atlas/manifest.json")

	out, errOut, code := runProject(t, project, "--lang", "es", "doctor")
	if code != ExitError {
		t.Fatalf("doctor exit code = %d, want %d: %s", code, ExitError, errOut)
	}
	if out != "" {
		t.Errorf("stdout = %q, want empty on execution error", out)
	}
	catalog := i18n.New(i18n.Spanish)
	if want := catalog.T(MsgDoctorFailed, map[string]string{
		"error": `spec: unknown spec engine "bogus"; supported: openspec, none`,
	}); !strings.Contains(errOut, want) {
		t.Errorf("stderr = %q, want %q", errOut, want)
	}
	if got := readCLIFile(t, project, ".atlas/state.json"); got != stateBefore {
		t.Error("doctor changed the state")
	}
	if got := readCLIFile(t, project, ".atlas/manifest.json"); got != manifestBefore {
		t.Error("doctor changed the manifest")
	}
}

func TestDoctorWithoutStateViaCLI(t *testing.T) {
	project := t.TempDir()
	_, errOut, code := runProject(t, project, "doctor")
	if code != ExitUsage {
		t.Errorf("exit code = %d, want %d", code, ExitUsage)
	}
	if want := i18n.New(i18n.English).T(MsgDoctorNotConfigured, nil); !strings.Contains(errOut, want) {
		t.Errorf("stderr = %q, want %q", errOut, want)
	}
}

func TestDoctorUnknownFlagIsUsage(t *testing.T) {
	project := t.TempDir()
	_, errOut, code := runProject(t, project, "doctor", "--nope")
	if code != ExitUsage {
		t.Errorf("exit code = %d, want %d", code, ExitUsage)
	}
	if want := i18n.New(i18n.English).T(MsgUnknownFlag, map[string]string{"flag": "--nope"}); !strings.Contains(errOut, want) {
		t.Errorf("stderr = %q, want %q", errOut, want)
	}
}

func TestDoctorUnreadableStateIsError(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".atlas"), 0o755); err != nil {
		t.Fatalf("MkdirAll(.atlas) error = %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, ".atlas", "state.json"), []byte("{"), 0o644); err != nil {
		t.Fatalf("WriteFile(state) error = %v", err)
	}

	_, errOut, code := runProject(t, project, "doctor")
	if code != ExitError {
		t.Errorf("exit code = %d, want %d", code, ExitError)
	}
	if errOut == "" {
		t.Error("stderr is empty, want the inspection error")
	}
}

func TestCheckAndDoctorShowStacksViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "backend/go.mod", "module example/backend\n")
	writeCLIFile(t, project, "web/package.json", "{\"name\":\"web\"}\n")
	writeCLIFile(t, project, "mobile/build.gradle.kts", "")
	if _, _, code := runProject(t, project,
		"--lang", "en", "create", "--host", "opencode", "--name", "mono",
		"--description", "Monorepo", "--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev", "--stack", "mobile=mobile",
	); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}

	checkOut, _, _ := runProject(t, project, "--lang", "en", "check")
	for _, line := range []string{
		"stack backend: profile go (found) paths backend",
		"stack mobile: profile unknown (found) paths mobile",
		"stack web: profile node-scripts (found) paths web",
	} {
		if !strings.Contains(checkOut, line) {
			t.Errorf("check output = %q, want %q", checkOut, line)
		}
	}

	doctorOut, _, code := runProject(t, project, "--lang", "en", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d", code, ExitOK)
	}
	for _, line := range []string{"Stacks:", "stack backend: profile go (found) paths backend"} {
		if !strings.Contains(doctorOut, line) {
			t.Errorf("doctor output = %q, want %q", doctorOut, line)
		}
	}
}

func TestCheckAndDoctorReportStaleLockViaCLI(t *testing.T) {
	project := t.TempDir()
	writeCLIFile(t, project, "go.mod", "module example\n")
	if _, _, code := runProject(t, project,
		"--lang", "en", "create", "--host", "opencode", "--name", "locked",
		"--description", "Locked", "--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
	started := time.Now().Add(-2 * time.Hour).UTC().Format(time.RFC3339Nano)
	writeCLIFile(t, project, ".atlas/lock", fmt.Sprintf(`{"pid": 999999, "started_at": %q}`, started))

	checkOut, _, code := runProject(t, project, "--lang", "en", "check")
	if code != ExitFindings {
		t.Fatalf("check exit code = %d, want %d: %s", code, ExitFindings, checkOut)
	}
	for _, marker := range []string{".atlas/lock", "remove", "stale"} {
		if !strings.Contains(checkOut, marker) {
			t.Errorf("check output = %q, want %q", checkOut, marker)
		}
	}

	doctorOut, _, code := runProject(t, project, "--lang", "en", "doctor")
	if code != ExitOK {
		t.Fatalf("doctor exit code = %d, want %d", code, ExitOK)
	}
	for _, marker := range []string{".atlas/lock", "remove", "stale"} {
		if !strings.Contains(doctorOut, marker) {
			t.Errorf("doctor output = %q, want %q", doctorOut, marker)
		}
	}
}
