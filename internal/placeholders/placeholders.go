// Package placeholders resolves the closed project placeholder contract before
// any content is written. It is pure: it receives content and a context and
// returns bytes.
package placeholders

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/profile"
)

// Stack carries one declared stack and its profile data.
type Stack struct {
	ID        string
	ProfileID string
	Paths     []string
	Profile   profile.Data
	Loaded    bool
}

// Layout carries the declared project routes. An empty value means the route
// is absent from the project declaration.
type Layout struct {
	Docs       string
	Decisions  string
	Specs      string
	Changes    string
	SpecEngine string
}

// Context carries the project answers and profile data that feed the
// placeholders.
type Context struct {
	Name                string
	Description         string
	Domain              string
	BasePackage         string
	LanguageUser        string
	LanguageAgent       string
	ArchitectureSummary string
	ArchitectureNotes   string
	Preferences         map[string]string
	Tools               map[string]string
	Layout              Layout
	Stacks              []Stack
	ProfileID           string
	Profile             profile.Data
	ProfileLoaded       bool
}

var known = map[string]bool{
	"PROJECT_NAME": true, "ONE_LINE_DESCRIPTION": true, "STACK_SUMMARY": true,
	"DOMAIN_SUMMARY": true, "PACKAGE_BASE": true, "LANGUAGE_USER": true,
	"LANGUAGE_AGENT": true, "ARCHITECTURE_SUMMARY": true, "ARCHITECTURE_NOTES": true,
	"PROJECT_STRUCTURE": true, "C4_CONTEXT": true, "ADRS_NOTE": true, "LICENSE": true,
	"QUICK_START": true, "DEV_COMMANDS": true, "INSTALL_COMMAND": true,
	"BUILD_COMMAND": true, "RUN_APP_COMMAND": true, "TEST_COMMAND": true,
	"LINT_MAIN_COMMAND": true, "LINT_TEST_COMMAND": true, "STATIC_ANALYSIS_COMMAND": true,
	"QUALITY_COMMAND": true, "COVERAGE_COMMAND": true, "MUTATION_COMMAND": true,
	"CRAP_COMMAND": true, "CRAP_THRESHOLD": true, "QA_ENVIRONMENT": true,
	"SERVICE_NAME": true, "APP_PORT": true, "HEALTH_URL": true, "STACKS_TABLE": true,
	"STACK_CONTEXT": true, "METRICS_PATH": true, "DO_NOT_TOUCH": true, "MEMORY": true,
	"TOOL-LIBS-RESEARCH": true, "TOOL-MEMORY": true, "TOOL-BROWSER": true, "TOOL-ISSUES": true,
	"OPENSPEC_COMMANDS_POLICY": true, "ORCHESTRATION_POLICY": true, "TBD_ITEMS": true,
	"DOCS_PATH": true, "CONTEXT_PATH": true, "DECISIONS_PATH": true,
	"SPECS_PATH": true, "CHANGES_PATH": true, "DOCUMENT_MAP_TABLE": true,
}

// Resolve replaces every {{PLACEHOLDER}} in content. An unknown or missing
// placeholder is an error that names the file and the marker.
func Resolve(content []byte, file string, context Context) ([]byte, error) {
	if !bytes.Contains(content, []byte("{{")) {
		return content, nil
	}
	var out bytes.Buffer
	for index := 0; index < len(content); index++ {
		if content[index] != '{' || index+1 >= len(content) || content[index+1] != '{' {
			out.WriteByte(content[index])
			continue
		}
		end := bytes.Index(content[index+2:], []byte("}}"))
		if end < 0 {
			return nil, fmt.Errorf("placeholders: %s: unterminated placeholder", file)
		}
		token := string(content[index+2 : index+2+end])
		value, err := context.value(token)
		if err != nil {
			return nil, fmt.Errorf("placeholders: %s: {{%s}}: %w", file, token, err)
		}
		out.WriteString(value)
		index += 1 + end + 2
	}
	result := out.Bytes()
	if bytes.Contains(result, []byte("{{")) {
		return nil, fmt.Errorf("placeholders: %s: unresolved placeholder remains", file)
	}
	return result, nil
}

func (c Context) value(token string) (string, error) {
	if !known[token] {
		return "", fmt.Errorf("unknown placeholder")
	}
	switch token {
	case "PROJECT_NAME":
		return required(c.Name)
	case "ONE_LINE_DESCRIPTION":
		return pendingOrTBD(c.Description), nil
	case "DOMAIN_SUMMARY":
		return pendingOrTBD(c.Domain), nil
	case "PACKAGE_BASE":
		return optional(c.BasePackage), nil
	case "LANGUAGE_USER":
		return required(c.LanguageUser)
	case "LANGUAGE_AGENT":
		return required(c.LanguageAgent)
	case "ARCHITECTURE_SUMMARY":
		return required(c.ArchitectureSummary)
	case "ARCHITECTURE_NOTES":
		return optional(c.ArchitectureNotes), nil
	case "STACK_SUMMARY":
		return c.stackSummary()
	case "PROJECT_STRUCTURE":
		return c.projectStructure()
	case "QUICK_START":
		return c.quickStart()
	case "DEV_COMMANDS":
		return c.devCommands()
	case "INSTALL_COMMAND":
		return optional(c.command("install")), nil
	case "BUILD_COMMAND":
		return optional(c.command("build")), nil
	case "RUN_APP_COMMAND":
		return optional(c.command("run")), nil
	case "TEST_COMMAND":
		return optional(c.command("test")), nil
	case "LINT_MAIN_COMMAND":
		return optional(c.command("lint")), nil
	case "LINT_TEST_COMMAND":
		return optional(c.command("lint_tests")), nil
	case "STATIC_ANALYSIS_COMMAND":
		return optional(c.command("static_analysis")), nil
	case "QUALITY_COMMAND":
		return optional(c.command("quality")), nil
	case "COVERAGE_COMMAND":
		return optional(c.command("coverage")), nil
	case "MUTATION_COMMAND":
		return optional(c.command("mutation")), nil
	case "CRAP_COMMAND":
		return optional(c.command("crap")), nil
	case "CRAP_THRESHOLD":
		return optional(c.quality("crap_threshold")), nil
	case "QA_ENVIRONMENT":
		return c.qaEnvironment(), nil
	case "SERVICE_NAME":
		return optional(c.qa("service_name")), nil
	case "APP_PORT":
		return optional(c.qa("app_port")), nil
	case "HEALTH_URL":
		return c.healthURL(), nil
	case "METRICS_PATH":
		return optional(c.qa("metrics_path")), nil
	case "STACKS_TABLE":
		return c.stacksTable(), nil
	case "STACK_CONTEXT":
		return c.stackContext(), nil
	case "OPENSPEC_COMMANDS_POLICY":
		return policy(c.Preferences, "openspec_commands", "ask"), nil
	case "ORCHESTRATION_POLICY":
		return policy(c.Preferences, "orchestration", "orchestrated"), nil
	case "DOCS_PATH":
		return optional(layoutPath(c.Layout.Docs)), nil
	case "CONTEXT_PATH":
		return c.contextPath(), nil
	case "DECISIONS_PATH":
		return optional(layoutPath(c.Layout.Decisions)), nil
	case "SPECS_PATH":
		return optional(layoutPath(c.Layout.Specs)), nil
	case "CHANGES_PATH":
		return optional(layoutPath(c.Layout.Changes)), nil
	case "DOCUMENT_MAP_TABLE":
		return c.documentMapTable(), nil
	case "MEMORY":
		return optional(preference(c.Preferences, "memory")), nil
	case "TOOL-LIBS-RESEARCH":
		return c.tool("TOOL-LIBS-RESEARCH", "the official documentation"), nil
	case "TOOL-MEMORY":
		return c.tool("TOOL-MEMORY", "none configured"), nil
	case "TOOL-BROWSER":
		return c.tool("TOOL-BROWSER", "the available web sources"), nil
	case "TOOL-ISSUES":
		return c.tool("TOOL-ISSUES", "the project's issue tracker"), nil
	case "C4_CONTEXT", "ADRS_NOTE", "LICENSE", "DO_NOT_TOUCH", "TBD_ITEMS":
		return "N/A", nil
	default:
		return "", fmt.Errorf("unknown placeholder")
	}
}

func required(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", fmt.Errorf("has no value")
	}
	return value, nil
}

func optional(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "N/A"
	}
	return value
}

// pendingOrTBD keeps a project operational while its identity is pending: the
// contract renders TBD instead of failing, and check reports the pending
// question.
func pendingOrTBD(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return "TBD"
	}
	return value
}

func (c Context) command(name string) string {
	return c.Profile.Commands[name]
}

// tool returns the declared tool for a slot or its fallback wording. An empty
// slot never renders silently.
func (c Context) tool(slot, fallback string) string {
	if value := strings.TrimSpace(c.Tools[slot]); value != "" {
		return value
	}
	return fallback
}

func (c Context) quality(name string) string {
	return c.Profile.Quality[name]
}

func (c Context) qa(name string) string {
	return c.Profile.QA[name]
}

func (c Context) stackSummary() (string, error) {
	if len(c.Stacks) > 0 {
		if len(c.Stacks) == 1 {
			return stackText(c.Stacks[0]), nil
		}
		parts := make([]string, 0, len(c.Stacks))
		for _, stack := range c.Stacks {
			parts = append(parts, stack.ID+": "+stackText(stack))
		}
		return strings.Join(parts, " · "), nil
	}
	if !c.ProfileLoaded {
		return "", fmt.Errorf("profile data is missing")
	}
	return profileSummary(c.Profile)
}

func profileSummary(profile profile.Data) (string, error) {
	language, err := required(profile.Stack["language"])
	if err != nil {
		return "", fmt.Errorf("profile stack.language has no value")
	}
	runtime := strings.TrimSpace(profile.Stack["runtime"])
	if runtime == "" || runtime == "TBD" || runtime == "N/A" {
		return language, nil
	}
	return language + " · " + runtime, nil
}

func stackText(stack Stack) string {
	if !stack.Loaded {
		return "TBD"
	}
	summary, err := profileSummary(stack.Profile)
	if err != nil {
		return "TBD"
	}
	return summary
}

func (c Context) projectStructure() (string, error) {
	if !c.ProfileLoaded {
		return "", fmt.Errorf("profile data is missing")
	}
	source := textOrTBD(c.Profile.Structure["source"])
	tests := textOrTBD(c.Profile.Structure["tests"])
	return "source: " + source + "; tests: " + tests, nil
}

func (c Context) quickStart() (string, error) {
	if !c.ProfileLoaded {
		return "", fmt.Errorf("profile data is missing")
	}
	return "Install: " + optional(c.command("install")) + "\nRun: " + optional(c.command("run")), nil
}

func (c Context) devCommands() (string, error) {
	if !c.ProfileLoaded {
		return "", fmt.Errorf("profile data is missing")
	}
	keys := []string{
		"install", "build", "run", "test", "test_unit", "lint", "lint_tests",
		"typecheck", "static_analysis", "quality", "coverage", "mutation", "crap",
	}
	var out strings.Builder
	out.WriteString("| Command | Value |\n|---|---|\n")
	for _, key := range keys {
		out.WriteString("| " + key + " | `" + optional(c.command(key)) + "` |\n")
	}
	return strings.TrimSuffix(out.String(), "\n"), nil
}

func (c Context) qaEnvironment() string {
	if !c.ProfileLoaded {
		return "N/A"
	}
	values := []string{
		"docker: " + optional(c.qa("docker")),
		"service: " + optional(c.qa("service_name")),
		"port: " + optional(c.qa("app_port")),
		"health: " + optional(c.qa("health_path")),
		"metrics: " + optional(c.qa("metrics_path")),
	}
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && value != "docker: N/A" && value != "service: N/A" &&
			value != "port: N/A" && value != "health: N/A" && value != "metrics: N/A" {
			return strings.Join(values, "; ")
		}
	}
	return "N/A"
}

func (c Context) healthURL() string {
	port := strings.TrimSpace(c.qa("app_port"))
	path := strings.TrimSpace(c.qa("health_path"))
	if port == "" || path == "" || port == "TBD" || path == "TBD" || port == "N/A" || path == "N/A" {
		return "N/A"
	}
	return "http://localhost:" + port + path
}

func (c Context) stacksTable() string {
	if len(c.Stacks) == 0 {
		return "N/A"
	}
	var out strings.Builder
	out.WriteString("| Stack | Profile | Paths | Install | Build | Run | Test | Lint | Quality | Packs |\n")
	out.WriteString("|---|---|---|---|---|---|---|---|---|---|\n")
	for _, stack := range c.Stacks {
		commands := stack.Profile.Commands
		install, build, run, test, lint, quality := "TBD", "TBD", "TBD", "TBD", "TBD", "TBD"
		if stack.Loaded {
			install = optional(commands["install"])
			build = optional(commands["build"])
			run = optional(commands["run"])
			test = optional(commands["test"])
			lint = optional(commands["lint"])
			quality = optional(commands["quality"])
		}
		cells := []string{
			"`" + stack.ID + "`", "`" + textOrTBD(stack.ProfileID) + "`", stackPaths(stack.Paths),
			"`" + install + "`", "`" + build + "`", "`" + run + "`", "`" + test + "`",
			"`" + lint + "`", "`" + quality + "`", "TBD",
		}
		out.WriteString("| " + strings.Join(cells, " | ") + " |\n")
	}
	return strings.TrimSuffix(out.String(), "\n")
}

func layoutPath(value string) string {
	return strings.TrimSuffix(strings.TrimSpace(value), "/")
}

func (c Context) contextPath() string {
	docs := layoutPath(c.Layout.Docs)
	if docs == "" {
		return "N/A"
	}
	return docs + "/project-context.md"
}

// documentMapTable renders the per-mode artifact map: every route comes from
// the project declaration and an absent route is N/A, never an assumed path.
func (c Context) documentMapTable() string {
	docs := optional(layoutPath(c.Layout.Docs))
	decisions := optional(layoutPath(c.Layout.Decisions))
	specs := optional(layoutPath(c.Layout.Specs))
	changes := layoutPath(c.Layout.Changes)
	context := "N/A"
	if docs != "N/A" {
		context = docs + "/project-context.md"
	}
	changesCell := "`N/A`"
	evidenceOnlyCell := "`N/A`"
	if changes != "" {
		changesCell = "`" + changes + "/<change>/`"
		evidenceOnlyCell = changesCell + " (evidence only; no proposal, specs or tasks)"
	}
	rows := []string{
		"| Artifact | With a spec engine | Without a spec engine |",
		"|---|---|---|",
		"| Behavior specifications | `" + specs + "` | N/A — no specs directory |",
		"| Change and evidence (`proposal`, `design`, `adr`, `tasks`, reports) | " + changesCell + " | " + evidenceOnlyCell + " |",
		"| Durable decisions | `" + decisions + "` | `" + decisions + "` |",
		"| Project context | `" + context + "` | `" + context + "` |",
		"| Documentation | `" + docs + "` | `" + docs + "` |",
	}
	return strings.Join(rows, "\n")
}

func (c Context) stackContext() string {
	if len(c.Stacks) <= 1 {
		return "N/A"
	}
	var out strings.Builder
	for _, stack := range c.Stacks {
		out.WriteString("### Stack `" + stack.ID + "`\n")
		out.WriteString("Profile: `" + textOrTBD(stack.ProfileID) + "`\n")
		out.WriteString("Paths: " + stackPaths(stack.Paths) + "\n")
		if stack.Loaded {
			out.WriteString("Commands: install `" + optional(stack.Profile.Commands["install"]) +
				"` · build `" + optional(stack.Profile.Commands["build"]) +
				"` · run `" + optional(stack.Profile.Commands["run"]) +
				"` · test `" + optional(stack.Profile.Commands["test"]) +
				"` · lint `" + optional(stack.Profile.Commands["lint"]) +
				"` · quality `" + optional(stack.Profile.Commands["quality"]) + "`\n")
		} else {
			out.WriteString("Commands: TBD\n")
		}
		out.WriteString("\n")
	}
	return strings.TrimSpace(out.String())
}

func stackPaths(paths []string) string {
	if len(paths) == 0 {
		return "` . `"
	}
	parts := make([]string, 0, len(paths))
	for _, path := range paths {
		parts = append(parts, "`"+path+"`")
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

func policy(preferences map[string]string, key, fallback string) string {
	if value := strings.TrimSpace(preference(preferences, key)); value != "" {
		return value
	}
	return fallback
}

func preference(preferences map[string]string, key string) string {
	if preferences == nil {
		return ""
	}
	return preferences[key]
}
