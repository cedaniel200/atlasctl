package host

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/content"
	"github.com/cedaniel200/atlasctl/internal/fsutil"
	"github.com/cedaniel200/atlasctl/internal/plan"
)

// contractFile is the shared contract every host reads; it is always an allowed
// route even when the host does not generate it.
const contractFile = "AGENTS.md"

var descriptionLine = regexp.MustCompile(`(?m)^>\s*(.+)$`)

type sourceFile struct {
	bundle string
	name   string
	data   []byte
}

func validateInput(input Input) error {
	if input.Snapshot == nil {
		return errors.New("host: nil snapshot")
	}
	if len(uniqueSorted(input.Bundles)) == 0 {
		return errors.New("host: at least one active bundle is required")
	}
	return nil
}

// sourceFiles collects the direct markdown children of the source directory a
// bundle declares for roles or commands. Nested files and README.md are not
// source material.
func sourceFiles(input Input, pick func(content.Bundle) string) ([]sourceFile, error) {
	if err := validateInput(input); err != nil {
		return nil, err
	}

	bundles := make(map[string]content.Bundle, len(input.Snapshot.Bundles()))
	for _, bundle := range input.Snapshot.Bundles() {
		bundles[bundle.ID] = bundle
	}

	var files []sourceFile
	for _, id := range uniqueSorted(input.Bundles) {
		bundle, ok := bundles[id]
		if !ok {
			return nil, fmt.Errorf("host: active bundle %q is not in the snapshot", id)
		}
		directory := strings.TrimSuffix(strings.TrimSpace(pick(bundle)), "/")
		if directory == "" {
			continue
		}
		if err := fsutil.ValidateRelative(directory); err != nil {
			return nil, fmt.Errorf("host: bundle %q declares an invalid source directory %q: %w", id, directory, err)
		}

		prefix := directory + "/"
		for _, file := range input.Snapshot.Files() {
			if file.Bundle != id || !strings.HasPrefix(file.Path, prefix) {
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
			files = append(files, sourceFile{bundle: id, name: name, data: file.Data})
		}
	}

	sort.Slice(files, func(i, j int) bool {
		if files[i].name != files[j].name {
			return files[i].name < files[j].name
		}
		return files[i].bundle < files[j].bundle
	})
	return files, nil
}

// renderAgents prepends the host frontmatter to the canonical role body. Role
// files in the bundle carry only the body, never their own YAML frontmatter.
// Only hosts with a per-role MCP permission surface consume the tool values;
// Claude Code, Cursor and Codex inherit host-wide MCP configuration and keep
// their frontmatter unchanged.
func renderAgents(input Input, id string, caps Capabilities, frontmatter func(name, description string, tools []string) string) ([]plan.Generated, error) {
	if caps.AgentsDir == "" {
		return nil, fmt.Errorf("host: %q declares no agents directory", id)
	}
	files, err := sourceFiles(input, func(bundle content.Bundle) string { return bundle.Roles })
	if err != nil {
		return nil, err
	}
	optional := optionalRoles(input)
	tools := input.ToolValues()

	generated := make([]plan.Generated, 0, len(files))
	for _, file := range files {
		if optional[file.name] && !containsRole(input.OptionalAgents, file.name) {
			continue
		}
		if file.name == "engineer" && len(input.Stacks) > 1 {
			for _, stack := range input.Stacks {
				name := "engineer-" + stack.ID
				description := describe(file.data, file.name) + " (" + stack.ID + ")"
				data := append([]byte(frontmatter(name, description, tools)), file.data...)
				data = append(data, []byte(stackBlock(stack))...)
				generated = append(generated, plan.Generated{
					Path:   path.Join(caps.AgentsDir, name+".md"),
					Bundle: file.bundle,
					Origin: "host:" + id,
					Data:   data,
				})
			}
			continue
		}
		if file.name == "engineer" && len(input.Stacks) == 1 {
			stack := input.Stacks[0]
			data := append([]byte(frontmatter(file.name, describe(file.data, file.name), tools)), file.data...)
			data = append(data, []byte(stackBlock(stack))...)
			generated = append(generated, plan.Generated{
				Path:   path.Join(caps.AgentsDir, file.name+".md"),
				Bundle: file.bundle,
				Origin: "host:" + id,
				Data:   data,
			})
			continue
		}
		data := append([]byte(frontmatter(file.name, describe(file.data, file.name), tools)), file.data...)
		generated = append(generated, plan.Generated{
			Path:   path.Join(caps.AgentsDir, file.name+".md"),
			Bundle: file.bundle,
			Origin: "host:" + id,
			Data:   data,
		})
	}
	return generated, nil
}

func stackBlock(stack Stack) string {
	return "\n---\n\n## Stack `" + stack.ID + "`\n\n" +
		"- **Profile:** `" + textOrTBD(stack.Profile) + "`\n" +
		"- **Paths:** " + stackPaths(stack.Paths) + "\n" +
		"- **Commands:** install `" + stackCommand(stack.Commands, "install") +
		"` · build `" + stackCommand(stack.Commands, "build") +
		"` · run `" + stackCommand(stack.Commands, "run") +
		"` · test `" + stackCommand(stack.Commands, "test") +
		"` · lint `" + stackCommand(stack.Commands, "lint") +
		"` · quality `" + stackCommand(stack.Commands, "quality") + "`\n"
}

func stackCommand(commands map[string]string, name string) string {
	value := strings.TrimSpace(commands[name])
	if value == "" {
		return "TBD"
	}
	return value
}

func stackPaths(paths []string) string {
	if len(paths) == 0 {
		return "` . `"
	}
	parts := make([]string, 0, len(paths))
	for _, value := range paths {
		parts = append(parts, "`"+value+"`")
	}
	return strings.Join(parts, ", ")
}

func textOrTBD(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "TBD"
	}
	return value
}

// renderCommands copies command markdown as published. Its frontmatter is valid
// for both current hosts; host-specific command shaping is not needed yet.
func renderCommands(input Input, id string, caps Capabilities) ([]plan.Generated, error) {
	if caps.CommandsDir == "" {
		return nil, fmt.Errorf("host: %q declares no commands directory", id)
	}
	files, err := sourceFiles(input, func(bundle content.Bundle) string { return bundle.Commands })
	if err != nil {
		return nil, err
	}

	generated := make([]plan.Generated, 0, len(files))
	for _, file := range files {
		generated = append(generated, plan.Generated{
			Path:   path.Join(caps.CommandsDir, file.name+".md"),
			Bundle: file.bundle,
			Origin: "host:" + id,
			Data:   file.data,
		})
	}
	return generated, nil
}

// optionalRoles collects the roles the active bundles declare as optional.
func optionalRoles(input Input) map[string]bool {
	bundles := make(map[string]content.Bundle, len(input.Snapshot.Bundles()))
	for _, bundle := range input.Snapshot.Bundles() {
		bundles[bundle.ID] = bundle
	}
	set := map[string]bool{}
	for _, id := range input.Bundles {
		bundle, ok := bundles[id]
		if !ok {
			continue
		}
		for _, role := range bundle.OptionalRoles {
			set[role] = true
		}
	}
	return set
}

func containsRole(values []string, role string) bool {
	for _, value := range values {
		if value == role {
			return true
		}
	}
	return false
}

func describe(data []byte, name string) string {
	if match := descriptionLine.FindSubmatch(data); match != nil {
		return strings.TrimSpace(string(match[1]))
	}
	return "Rol " + name + " del arnés"
}

func allowedRoutes(caps Capabilities, legacy []string) []string {
	routes := []string{
		contractFile,
		caps.AgentsDir,
		caps.CommandsDir,
		caps.StartupFile,
		caps.MCPFile,
	}
	routes = append(routes, legacy...)
	return uniqueSorted(routes)
}

func configFiles(caps Capabilities) []string {
	if caps.MCPFile == "" {
		return nil
	}
	return []string{caps.MCPFile}
}

func primaryBundle(bundles []string) string {
	ids := uniqueSorted(bundles)
	if len(ids) == 0 {
		return ""
	}
	return ids[0]
}

func uniqueSorted(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	unique := make([]string, 0, len(values))
	for _, value := range values {
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		unique = append(unique, value)
	}
	sort.Strings(unique)
	return unique
}
