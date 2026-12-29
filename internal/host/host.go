// Package host declares the host adapters: their capabilities, the generated
// files each one needs and the project routes the application may touch.
package host

import (
	"sort"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/content"
	"github.com/cedaniel200/atlasctl/internal/plan"
)

// Capabilities declares what a host supports and where it reads its adapters.
type Capabilities struct {
	Subagents   bool
	AgentsDir   string
	CommandsDir string
	StartupFile string
	MCPFile     string
}

// Input carries the snapshot and the active bundles whose roles and commands
// are rendered.
type Input struct {
	Snapshot       *content.Snapshot
	Bundles        []string
	OptionalAgents []string
	Stacks         []Stack
	Tools          map[string]string
}

// ToolValues returns the non-empty declared tool values sorted and
// deduplicated, so host frontmatter is deterministic.
func (input Input) ToolValues() []string {
	seen := make(map[string]struct{}, len(input.Tools))
	values := make([]string, 0, len(input.Tools))
	for _, value := range input.Tools {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		values = append(values, value)
	}
	sort.Strings(values)
	return values
}

// Stack is the deterministic data a per-stack adapter needs. It is built from
// the project state and profile, never from a model call.
type Stack struct {
	ID       string
	Profile  string
	Paths    []string
	Commands map[string]string
}

// Strategy generates the adapters of one host. Artifacts is pure: it reads the
// snapshot and returns the files the application should write. AllowedRoutes
// tells the application which project routes belong to the host, LegacyDirs
// which obsolete host directories must disappear and ConfigFiles which files
// are user configuration and must never be pruned.
//
// Detection lives in the strategy so the registry is the only host table:
// there is no parallel list of signals or evidence paths. Detect is read-only;
// the caller injects the environment lookup so detection is testable.
type Strategy interface {
	ID() string
	Capabilities() Capabilities
	Artifacts(Input) ([]plan.Generated, error)
	AllowedRoutes() []string
	ConfigFiles() []string
	LegacyDirs() []string
	Detect(project string, getenv func(string) string) (Evidence, bool)
	Verification() Verification
}
