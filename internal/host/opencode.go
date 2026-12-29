package host

import (
	"fmt"
	"sort"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/plan"
)

const (
	openCodeID           = "opencode"
	openCodeLegacyAgents = ".opencode/agent"
)

var openCodeCapabilities = Capabilities{
	Subagents:   true,
	AgentsDir:   ".opencode/agents",
	CommandsDir: ".opencode/commands",
	StartupFile: "AGENTS.md",
	MCPFile:     "opencode.json",
}

type opencode struct{}

func (opencode) ID() string { return openCodeID }

func (opencode) Capabilities() Capabilities { return openCodeCapabilities }

func (opencode) Artifacts(input Input) ([]plan.Generated, error) {
	agents, err := renderAgents(input, openCodeID, openCodeCapabilities, openCodeFrontmatter)
	if err != nil {
		return nil, err
	}
	commands, err := renderCommands(input, openCodeID, openCodeCapabilities)
	if err != nil {
		return nil, err
	}
	return append(agents, commands...), nil
}

func (opencode) AllowedRoutes() []string {
	return allowedRoutes(openCodeCapabilities, []string{openCodeLegacyAgents})
}

func (opencode) ConfigFiles() []string { return configFiles(openCodeCapabilities) }

func (opencode) LegacyDirs() []string { return []string{openCodeLegacyAgents} }

// openCodeFrontmatter is the frontmatter OpenCode 2 reads for a role adapter.
// Declared tools become MCP permission actions; with none declared the output
// stays byte-identical to the plain frontmatter.
func openCodeFrontmatter(_ string, description string, tools []string) string {
	actions := mcpToolActions(tools)
	if len(actions) == 0 {
		return fmt.Sprintf("---\ndescription: %s\nmode: all\n---\n\n", description)
	}
	var out strings.Builder
	out.WriteString("---\n")
	fmt.Fprintf(&out, "description: %s\n", description)
	out.WriteString("mode: all\npermissions:\n")
	for _, action := range actions {
		fmt.Fprintf(&out, "  - action: \"%s\"\n    resource: \"*\"\n    effect: allow\n", action)
	}
	out.WriteString("---\n\n")
	return out.String()
}

// mcpToolActions normalizes each tool value into an OpenCode MCP permission
// action and returns them sorted and deduplicated.
func mcpToolActions(tools []string) []string {
	seen := map[string]struct{}{}
	actions := make([]string, 0, len(tools))
	for _, tool := range tools {
		tool = strings.TrimSpace(tool)
		if tool == "" {
			continue
		}
		action := normalizeMCPAction(tool) + "_*"
		if _, ok := seen[action]; ok {
			continue
		}
		seen[action] = struct{}{}
		actions = append(actions, action)
	}
	sort.Strings(actions)
	return actions
}

// normalizeMCPAction keeps ASCII letters, digits, underscore and hyphen and
// replaces any other character with an underscore.
func normalizeMCPAction(value string) string {
	var out strings.Builder
	for _, character := range value {
		switch {
		case character >= 'a' && character <= 'z',
			character >= 'A' && character <= 'Z',
			character >= '0' && character <= '9',
			character == '_', character == '-':
			out.WriteRune(character)
		default:
			out.WriteByte('_')
		}
	}
	return out.String()
}
