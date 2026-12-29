package cli

import (
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/i18n"
)

func createOverrideProject(t *testing.T, project string) {
	t.Helper()
	if _, _, code := runProject(t, project,
		"create", "--host", "opencode", "--name", "demo",
		"--description", "Demo", "--domain", "Testing", "--package", "N/A",
		"--docs", "docs", "--no-decisions", "--bundle", "dev",
	); code != ExitOK {
		t.Fatalf("create exit code = %d, want %d", code, ExitOK)
	}
}

func TestOverrideViaCLI(t *testing.T) {
	project := t.TempDir()
	createOverrideProject(t, project)
	writeCLIFile(t, project, "AGENTS.md", "adopted edit\n")

	out, errOut, code := runProject(t, project, "override", "AGENTS.md")
	if code != ExitOK {
		t.Fatalf("override exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	if want := i18n.New(i18n.English).T(MsgOverrideDone, map[string]string{"path": "AGENTS.md", "sha": ""}); strings.Contains(want, "{sha}") {
		t.Fatal("override message is missing the sha marker")
	}
	if !strings.Contains(out, "Override recorded: AGENTS.md") {
		t.Errorf("stdout = %q, want the override message", out)
	}

	applyOut, errOut, code := runProject(t, project, "apply")
	if code != ExitOK {
		t.Fatalf("apply exit code = %d, want %d: %s", code, ExitOK, errOut)
	}
	if strings.Contains(applyOut, "Divergent files: AGENTS.md") {
		t.Errorf("apply reported the override as divergent: %q", applyOut)
	}
	if got := readCLIFile(t, project, "AGENTS.md"); got != "adopted edit\n" {
		t.Errorf("AGENTS.md = %q, want the override preserved", got)
	}
}

func TestOverrideUsageViaCLI(t *testing.T) {
	project := t.TempDir()
	if _, _, code := runProject(t, project, "override"); code != ExitUsage {
		t.Errorf("exit code = %d, want %d", code, ExitUsage)
	}
}

func TestCheckReportsStaleOverrideViaCLI(t *testing.T) {
	project := t.TempDir()
	createOverrideProject(t, project)
	writeCLIFile(t, project, "AGENTS.md", "adopted edit\n")
	if _, errOut, code := runProject(t, project, "override", "AGENTS.md"); code != ExitOK {
		t.Fatalf("override exit code = %d, want %d: %s", code, ExitOK, errOut)
	}

	out, _, _ := runProject(t, project, "--lang", "en", "check")
	if !strings.Contains(out, "override AGENTS.md") || !strings.Contains(out, "recorded base") {
		t.Errorf("check output = %q, want the stale override warning", out)
	}
}
