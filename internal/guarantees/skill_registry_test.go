package guarantees

import (
	"fmt"
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/content"
)

type skillRegistryEntry struct {
	Name string
	Path string
	Line int
}

// checkSkillRegistry verifies the contract between the snapshot skills and the
// Skill Registry table of AGENTS.md: every skill declares name and description,
// every skill is registered, and every registry row points to an existing skill.
func checkSkillRegistry(snapshot *content.Snapshot) []promptViolation {
	var violations []promptViolation

	skills := map[string]content.File{}
	for _, file := range snapshot.Files() {
		if !strings.HasPrefix(file.Path, ".agents/skills/") || !strings.HasSuffix(file.Path, "/SKILL.md") {
			continue
		}
		relative := strings.TrimSuffix(strings.TrimPrefix(file.Path, ".agents/skills/"), "/SKILL.md")
		if relative == "" || strings.Contains(relative, "/") {
			continue
		}
		skills[relative] = file
	}

	for name, file := range skills {
		fields, ok := parseSkillFrontmatter(file.Data)
		if !ok {
			violations = append(violations, promptViolation{
				Path: file.Path, Rule: "skills declare name and description",
				Detail: fmt.Sprintf("skill %q has no frontmatter", name),
			})
			continue
		}
		if strings.TrimSpace(fields["name"]) == "" {
			violations = append(violations, promptViolation{
				Path: file.Path, Rule: "skills declare name and description",
				Detail: fmt.Sprintf("skill %q has no name", name),
			})
		} else if fields["name"] != name {
			violations = append(violations, promptViolation{
				Path: file.Path, Rule: "skills declare name and description",
				Detail: fmt.Sprintf("skill %q declares name %q", name, fields["name"]),
			})
		}
		if strings.TrimSpace(fields["description"]) == "" {
			violations = append(violations, promptViolation{
				Path: file.Path, Rule: "skills declare name and description",
				Detail: fmt.Sprintf("skill %q has no description", name),
			})
		}
	}

	agents, ok := snapshotFile(snapshot, "AGENTS.md")
	if !ok {
		return append(violations, promptViolation{
			Path: "AGENTS.md", Rule: "skill registry matches the snapshot",
			Detail: "AGENTS.md is missing from the snapshot",
		})
	}
	entries := parseSkillRegistry(agents.Data)

	registered := map[string]bool{}
	for _, entry := range entries {
		if registered[entry.Name] {
			violations = append(violations, promptViolation{
				Path: "AGENTS.md", Rule: "skill registry matches the snapshot",
				Detail: fmt.Sprintf("skill %q is registered twice (line %d)", entry.Name, entry.Line),
			})
		}
		registered[entry.Name] = true

		if _, exists := skills[entry.Name]; !exists {
			violations = append(violations, promptViolation{
				Path: "AGENTS.md", Rule: "skill registry matches the snapshot",
				Detail: fmt.Sprintf("entry %q points to a missing skill (line %d)", entry.Name, entry.Line),
			})
			continue
		}
		expected := strings.TrimSuffix(entry.Path, "/") + "/SKILL.md"
		if _, exists := snapshotFile(snapshot, expected); !exists {
			violations = append(violations, promptViolation{
				Path: "AGENTS.md", Rule: "skill registry matches the snapshot",
				Detail: fmt.Sprintf("entry %q points to %q, which has no SKILL.md (line %d)", entry.Name, entry.Path, entry.Line),
			})
			continue
		}
		pathName := strings.TrimSuffix(strings.TrimPrefix(entry.Path, ".agents/skills/"), "/")
		if pathName != entry.Name {
			violations = append(violations, promptViolation{
				Path: "AGENTS.md", Rule: "skill registry matches the snapshot",
				Detail: fmt.Sprintf("entry %q points to %q (line %d)", entry.Name, entry.Path, entry.Line),
			})
		}
	}

	for name, file := range skills {
		if !registered[name] {
			violations = append(violations, promptViolation{
				Path: file.Path, Rule: "skill registry matches the snapshot",
				Detail: fmt.Sprintf("skill %q is not listed in the Skill Registry of AGENTS.md", name),
			})
		}
	}
	return violations
}

func snapshotFile(snapshot *content.Snapshot, filePath string) (content.File, bool) {
	for _, file := range snapshot.Files() {
		if file.Path == filePath {
			return file, true
		}
	}
	return content.File{}, false
}

func parseSkillFrontmatter(data []byte) (map[string]string, bool) {
	text := strings.TrimPrefix(string(data), "\ufeff")
	if !strings.HasPrefix(text, "---\n") {
		return nil, false
	}
	rest := strings.TrimPrefix(text, "---\n")
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return nil, false
	}
	fields := map[string]string{}
	for _, line := range strings.Split(rest[:end], "\n") {
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		fields[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return fields, true
}

func parseSkillRegistry(data []byte) []skillRegistryEntry {
	inRegistry := false
	var entries []skillRegistryEntry
	for index, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			inRegistry = trimmed == "## Skill Registry"
			continue
		}
		if !inRegistry || !strings.HasPrefix(trimmed, "|") {
			continue
		}
		cells := splitTableRow(trimmed)
		if len(cells) < 2 {
			continue
		}
		name := codeSpan(cells[0])
		path := codeSpan(cells[1])
		if name == "" || path == "" {
			continue
		}
		entries = append(entries, skillRegistryEntry{Name: name, Path: path, Line: index + 1})
	}
	return entries
}

func splitTableRow(line string) []string {
	line = strings.TrimSpace(line)
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	parts := strings.Split(line, "|")
	for index := range parts {
		parts[index] = strings.TrimSpace(parts[index])
	}
	return parts
}

func codeSpan(value string) string {
	start := strings.IndexByte(value, '`')
	if start < 0 {
		return ""
	}
	rest := value[start+1:]
	end := strings.IndexByte(rest, '`')
	if end < 0 {
		return ""
	}
	return rest[:end]
}

func TestSkillRegistrySnapshot(t *testing.T) {
	snapshot, err := content.Embedded()
	if err != nil {
		t.Fatalf("content.Embedded() error = %v", err)
	}
	for _, violation := range checkSkillRegistry(snapshot) {
		t.Errorf("skill registry: %s: %s (%s)", violation.Path, violation.Rule, violation.Detail)
	}
}

func TestSkillRegistryRules(t *testing.T) {
	validSkill := "---\nname: alpha\ndescription: Alpha skill.\n---\n\n# Alpha\n"
	validRegistry := "## Skill Registry\n\n| Skill | Path | Trigger |\n|---|---|---|\n| `alpha` | `.agents/skills/alpha/` | Alpha. |\n"

	t.Run("valid", func(t *testing.T) {
		snapshot := promptSnapshot(t, map[string]string{
			"dev/.agents/skills/alpha/SKILL.md": validSkill,
			"dev/AGENTS.md":                     validRegistry,
		})
		if violations := checkSkillRegistry(snapshot); len(violations) != 0 {
			t.Errorf("unexpected violations: %+v", violations)
		}
	})

	t.Run("missing description", func(t *testing.T) {
		snapshot := promptSnapshot(t, map[string]string{
			"dev/.agents/skills/alpha/SKILL.md": "---\nname: alpha\n---\n\n# Alpha\n",
			"dev/AGENTS.md":                     validRegistry,
		})
		if !containsViolation(checkSkillRegistry(snapshot), ".agents/skills/alpha/SKILL.md", "skills declare name and description") {
			t.Error("missing description was not reported")
		}
	})

	t.Run("missing registry entry", func(t *testing.T) {
		snapshot := promptSnapshot(t, map[string]string{
			"dev/.agents/skills/alpha/SKILL.md": validSkill,
			"dev/AGENTS.md":                     "## Skill Registry\n\n| Skill | Path | Trigger |\n|---|---|---|\n",
		})
		if !containsViolation(checkSkillRegistry(snapshot), ".agents/skills/alpha/SKILL.md", "skill registry matches the snapshot") {
			t.Error("unregistered skill was not reported")
		}
	})

	t.Run("dangling registry entry", func(t *testing.T) {
		snapshot := promptSnapshot(t, map[string]string{
			"dev/AGENTS.md": "## Skill Registry\n\n| Skill | Path | Trigger |\n|---|---|---|\n| `ghost` | `.agents/skills/ghost/` | Ghost. |\n",
		})
		if !containsViolation(checkSkillRegistry(snapshot), "AGENTS.md", "skill registry matches the snapshot") {
			t.Error("dangling registry entry was not reported")
		}
	})

	t.Run("wrong path", func(t *testing.T) {
		snapshot := promptSnapshot(t, map[string]string{
			"dev/.agents/skills/alpha/SKILL.md": validSkill,
			"dev/AGENTS.md":                     "## Skill Registry\n\n| Skill | Path | Trigger |\n|---|---|---|\n| `alpha` | `.agents/skills/other/` | Alpha. |\n",
		})
		if !containsViolation(checkSkillRegistry(snapshot), "AGENTS.md", "skill registry matches the snapshot") {
			t.Error("wrong registry path was not reported")
		}
	})

	t.Run("name mismatch", func(t *testing.T) {
		snapshot := promptSnapshot(t, map[string]string{
			"dev/.agents/skills/alpha/SKILL.md": "---\nname: beta\ndescription: Alpha skill.\n---\n\n# Alpha\n",
			"dev/AGENTS.md":                     validRegistry,
		})
		if !containsViolation(checkSkillRegistry(snapshot), ".agents/skills/alpha/SKILL.md", "skills declare name and description") {
			t.Error("frontmatter name mismatch was not reported")
		}
	})
}
