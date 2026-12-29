package guarantees

import (
	"bytes"
	"fmt"
	"path"
	"sort"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/cedaniel200/atlasctl/internal/content"
)

// promptViolation is one breach of the prompt standard, always naming the file
// and the rule so the report is actionable.
type promptViolation struct {
	Path   string
	Rule   string
	Detail string
}

func checkPromptStandards(snapshot *content.Snapshot) []promptViolation {
	var violations []promptViolation
	for _, bundle := range snapshot.Bundles() {
		roleDir := strings.TrimSuffix(strings.TrimSpace(bundle.Roles), "/")
		if roleDir == "" {
			continue
		}
		prefix := roleDir + "/"
		for _, file := range snapshot.Files() {
			if file.Bundle != bundle.ID || !strings.HasPrefix(file.Path, prefix) {
				continue
			}
			relative := strings.TrimPrefix(file.Path, prefix)
			if path.Dir(relative) != "." || !strings.HasSuffix(relative, ".md") {
				continue
			}
			name := strings.TrimSuffix(relative, ".md")
			if name == "" || name == "README" {
				continue
			}
			violations = append(violations, checkLineCap(file, 120, "roles <= 120 lines")...)
			violations = append(violations, checkFrontmatter(file)...)
		}
	}
	for _, file := range snapshot.Files() {
		if strings.HasPrefix(file.Path, ".agents/skills/") && strings.HasSuffix(file.Path, "/SKILL.md") {
			violations = append(violations, checkLineCap(file, 100, "skills <= 100 lines")...)
			violations = append(violations, checkFrontmatter(file)...)
		}
		if file.Path == "docs/project-context.md" {
			violations = append(violations, checkLineCap(file, 80, "project context <= 80 lines")...)
			violations = append(violations, checkFrontmatter(file)...)
		}
		if strings.HasPrefix(file.Path, ".atlas/packs/") && strings.HasSuffix(file.Path, ".md") {
			violations = append(violations, checkFrontmatter(file)...)
		}
	}
	return append(violations, duplicateRoleParagraphs(snapshot)...)
}

func checkLineCap(file content.File, limit int, rule string) []promptViolation {
	lines := lineCount(file.Data)
	if lines <= limit {
		return nil
	}
	return []promptViolation{{
		Path: file.Path, Rule: rule, Detail: fmt.Sprintf("%d lines", lines),
	}}
}

func lineCount(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	count := bytes.Count(data, []byte("\n"))
	if data[len(data)-1] != '\n' {
		count++
	}
	return count
}

func checkFrontmatter(file content.File) []promptViolation {
	if !bytes.HasPrefix(file.Data, []byte("---")) {
		return nil
	}
	return []promptViolation{{
		Path: file.Path, Rule: "no frontmatter in canonical content",
	}}
}

func duplicateRoleParagraphs(snapshot *content.Snapshot) []promptViolation {
	blocks := map[string][]string{}
	for _, bundle := range snapshot.Bundles() {
		roleDir := strings.TrimSuffix(strings.TrimSpace(bundle.Roles), "/")
		if roleDir == "" {
			continue
		}
		prefix := roleDir + "/"
		for _, file := range snapshot.Files() {
			if file.Bundle != bundle.ID || !strings.HasPrefix(file.Path, prefix) {
				continue
			}
			relative := strings.TrimPrefix(file.Path, prefix)
			if path.Dir(relative) != "." || !strings.HasSuffix(relative, ".md") {
				continue
			}
			name := strings.TrimSuffix(relative, ".md")
			if name == "" || name == "README" {
				continue
			}
			for _, block := range paragraphs(file.Data) {
				blocks[block] = append(blocks[block], file.Path)
			}
		}
	}

	var violations []promptViolation
	keys := make([]string, 0, len(blocks))
	for block := range blocks {
		keys = append(keys, block)
	}
	sort.Strings(keys)
	for _, block := range keys {
		paths := uniqueStrings(blocks[block])
		if len(paths) < 2 {
			continue
		}
		violations = append(violations, promptViolation{
			Path:   strings.Join(paths, ", "),
			Rule:   "no duplicated role paragraphs",
			Detail: firstLine(block),
		})
	}
	return violations
}

// paragraphs returns each block of consecutive non-empty lines with at least
// three lines. Whole paragraphs are compared, so a shared table header is not a
// duplicate unless the table body is also identical.
func paragraphs(data []byte) []string {
	var result []string
	var current []string
	flush := func() {
		if len(current) >= 3 {
			result = append(result, strings.Join(current, "\n"))
		}
		current = nil
	}
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimRight(raw, " \t\r")
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		current = append(current, line)
	}
	flush()
	return result
}

func firstLine(block string) string {
	if index := strings.IndexByte(block, '\n'); index >= 0 {
		return block[:index]
	}
	return block
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	var result []string
	for _, value := range values {
		if seen[value] {
			continue
		}
		seen[value] = true
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

// promptStandardBaseline records the files that predate the standard. The
// snapshot check reports them and fails only for a new violation, so the
// standard becomes a ratchet instead of hiding the current debt.
var promptStandardBaseline = buildPromptStandardBaseline()

func buildPromptStandardBaseline() map[string]bool {
	baseline := map[string]bool{}
	for _, role := range []string{
		".atlas/agents/analyst.md",
		".atlas/agents/engineer.md",
		".atlas/agents/qa-analyst.md",
		".atlas/agents/reviewer.md",
	} {
		baseline[role+"|roles <= 120 lines"] = true
	}
	oversizeSkills := []string{
		".agents/skills/architectural-decision-records/SKILL.md",
		".agents/skills/openspec-apply-change/SKILL.md",
		".agents/skills/openspec-archive-change/SKILL.md",
		".agents/skills/openspec-explore/SKILL.md",
		".agents/skills/openspec-propose/SKILL.md",
		".agents/skills/openspec-sync-specs/SKILL.md",
		".agents/skills/test-driven-development/SKILL.md",
		".agents/skills/using-git-worktrees/SKILL.md",
	}
	allSkills := []string{
		".agents/skills/architectural-decision-records/SKILL.md",
		".agents/skills/conventional-commits/SKILL.md",
		".agents/skills/gherkin-specs/SKILL.md",
		".agents/skills/git-workflow/SKILL.md",
		".agents/skills/grilling/SKILL.md",
		".agents/skills/implementation-standards/SKILL.md",
		".agents/skills/openspec-apply-change/SKILL.md",
		".agents/skills/openspec-archive-change/SKILL.md",
		".agents/skills/openspec-explore/SKILL.md",
		".agents/skills/openspec-propose/SKILL.md",
		".agents/skills/openspec-sync-specs/SKILL.md",
		".agents/skills/openspec-workflow/SKILL.md",
		".agents/skills/session-end/SKILL.md",
		".agents/skills/session-startup/SKILL.md",
		".agents/skills/test-driven-development/SKILL.md",
		".agents/skills/update-harness/SKILL.md",
		".agents/skills/using-git-worktrees/SKILL.md",
	}
	for _, skill := range oversizeSkills {
		baseline[skill+"|skills <= 100 lines"] = true
	}
	for _, skill := range allSkills {
		baseline[skill+"|no frontmatter in canonical content"] = true
	}
	return baseline
}

func TestPromptStandardsSnapshot(t *testing.T) {
	snapshot, err := content.Embedded()
	if err != nil {
		t.Fatalf("content.Embedded() error = %v", err)
	}
	seen := map[string]bool{}
	for _, violation := range checkPromptStandards(snapshot) {
		key := violation.Path + "|" + violation.Rule
		seen[key] = true
		if promptStandardBaseline[key] {
			t.Logf("known standard violation: %s: %s (%s)", violation.Path, violation.Rule, violation.Detail)
			continue
		}
		t.Errorf("prompt standard: %s: %s (%s)", violation.Path, violation.Rule, violation.Detail)
	}
	for key := range promptStandardBaseline {
		if !seen[key] {
			t.Logf("baseline entry no longer violates: %s", key)
		}
	}
}

func TestPromptStandardsLineCaps(t *testing.T) {
	snapshot := promptSnapshot(t, map[string]string{
		"dev/roles/long.md":                roleWithLines(121),
		"dev/.agents/skills/long/SKILL.md": skillWithLines(101),
		"dev/docs/project-context.md":      contextWithLines(81),
		"dev/roles/ok.md":                  roleWithLines(120),
		"dev/.agents/skills/ok/SKILL.md":   skillWithLines(100),
	})
	violations := checkPromptStandards(snapshot)
	for _, want := range []promptViolation{
		{Path: "roles/long.md", Rule: "roles <= 120 lines"},
		{Path: ".agents/skills/long/SKILL.md", Rule: "skills <= 100 lines"},
		{Path: "docs/project-context.md", Rule: "project context <= 80 lines"},
	} {
		if !containsViolation(violations, want.Path, want.Rule) {
			t.Errorf("missing violation %s: %s", want.Path, want.Rule)
		}
	}
	for _, notWant := range []struct{ path, rule string }{
		{"roles/ok.md", "roles <= 120 lines"},
		{".agents/skills/ok/SKILL.md", "skills <= 100 lines"},
	} {
		if containsViolation(violations, notWant.path, notWant.rule) {
			t.Errorf("false violation for %s: %s", notWant.path, notWant.rule)
		}
	}
}

func TestPromptStandardsFrontmatter(t *testing.T) {
	snapshot := promptSnapshot(t, map[string]string{
		"dev/roles/role.md":                     "---\nname: role\n---\n\n# role\n",
		"dev/.agents/skills/demo/SKILL.md":      "---\nname: demo\n---\n\n# demo\n",
		"dev/docs/project-context.md":           "---\nname: context\n---\n\n# context\n",
		"dev/.atlas/packs/_templates/pack/a.md": "---\nname: pack\n---\n\n# pack\n",
		"dev/roles/clean.md":                    "# clean\n\nBody.\n",
	})
	violations := checkPromptStandards(snapshot)
	for _, path := range []string{
		"roles/role.md",
		".agents/skills/demo/SKILL.md",
		"docs/project-context.md",
		".atlas/packs/_templates/pack/a.md",
	} {
		if !containsViolation(violations, path, "no frontmatter in canonical content") {
			t.Errorf("missing frontmatter violation for %s", path)
		}
	}
}

func TestPromptStandardsDuplicateParagraphs(t *testing.T) {
	shared := "## Contract\nThe contract is the source.\nIt is not copied here.\n"
	snapshot := promptSnapshot(t, map[string]string{
		"dev/roles/one.md": "# one\n\n" + shared,
		"dev/roles/two.md": "# two\n\n" + shared,
	})
	violations := checkPromptStandards(snapshot)
	found := false
	for _, violation := range violations {
		if violation.Rule != "no duplicated role paragraphs" {
			continue
		}
		found = true
		if !strings.Contains(violation.Path, "roles/one.md") || !strings.Contains(violation.Path, "roles/two.md") {
			t.Errorf("duplicate violation does not name both files: %+v", violation)
		}
	}
	if !found {
		t.Error("missing duplicated paragraph violation")
	}

	short := promptSnapshot(t, map[string]string{
		"dev/roles/one.md": "# one\n\nline one\nline two\n",
		"dev/roles/two.md": "# two\n\nline one\nline two\n",
	})
	for _, violation := range checkPromptStandards(short) {
		if violation.Rule == "no duplicated role paragraphs" {
			t.Errorf("two-line repeat was flagged: %+v", violation)
		}
	}
}

func promptSnapshot(t *testing.T, files map[string]string) *content.Snapshot {
	t.Helper()
	fsys := fstest.MapFS{
		"dev/bundle.json": {Data: []byte(`{"id":"dev","version":"0.6.0","requires":[],"roles":"roles"}`)},
	}
	for name, data := range files {
		fsys[name] = &fstest.MapFile{Data: []byte(data)}
	}
	snapshot, err := content.Load(fsys)
	if err != nil {
		t.Fatalf("content.Load() error = %v", err)
	}
	return snapshot
}

func roleWithLines(lines int) string {
	return numberedLines("# role", lines)
}

func skillWithLines(lines int) string {
	return numberedLines("# skill", lines)
}

func contextWithLines(lines int) string {
	return numberedLines("# context", lines)
}

func numberedLines(title string, lines int) string {
	var builder strings.Builder
	builder.WriteString(title + "\n\n")
	for index := 2; index < lines; index++ {
		fmt.Fprintf(&builder, "line %d\n", index)
	}
	return builder.String()
}

func containsViolation(violations []promptViolation, path, rule string) bool {
	for _, violation := range violations {
		if violation.Path == path && violation.Rule == rule {
			return true
		}
	}
	return false
}
