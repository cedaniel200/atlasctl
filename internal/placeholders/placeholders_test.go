package placeholders

import (
	"strings"
	"testing"

	"github.com/cedaniel200/atlasctl/internal/profile"
)

func testContext() Context {
	data := profile.Data{
		Stack:     map[string]string{"language": "Go", "runtime": "TBD", "package_manager": "Go modules"},
		Structure: map[string]string{"source": "cmd/", "tests": "."},
		Commands: map[string]string{
			"install": "N/A", "build": "go build ./...", "run": "", "test": "go test ./...",
			"lint": "golangci-lint run", "quality": "go test ./...",
		},
		Quality: map[string]string{"crap_threshold": "6"},
		QA:      map[string]string{"service_name": "api", "app_port": "8080", "health_path": "/health"},
	}
	return Context{
		Name: "demo", Description: "Demo project", Domain: "Testing",
		BasePackage: "example.com/demo", LanguageUser: "es", LanguageAgent: "en",
		ArchitectureSummary: "Layered", ArchitectureNotes: "Domain points inward",
		Preferences:   map[string]string{"openspec_commands": "ask", "orchestration": "orchestrated"},
		Stacks:        []Stack{{ID: "go", ProfileID: "go", Paths: []string{"."}, Profile: data, Loaded: true}},
		ProfileID:     "go",
		ProfileLoaded: true,
		Profile:       data,
	}
}

func TestResolveProjectContent(t *testing.T) {
	input := []byte("# {{PROJECT_NAME}}\n{{STACK_SUMMARY}}\n{{TEST_COMMAND}}\n{{HEALTH_URL}}\n{{PACKAGE_BASE}}\n")
	output, err := Resolve(input, "AGENTS.md", testContext())
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	for _, want := range []string{"# demo", "Go", "go test ./...", "http://localhost:8080/health", "example.com/demo"} {
		if !strings.Contains(string(output), want) {
			t.Errorf("output = %q, want %q", output, want)
		}
	}
	if strings.Contains(string(output), "{{") {
		t.Errorf("output has unresolved markers: %q", output)
	}
}

func TestResolveOptionalToNA(t *testing.T) {
	context := testContext()
	context.BasePackage = ""
	context.Profile.Commands["mutation"] = ""
	output, err := Resolve([]byte("{{PACKAGE_BASE}}|{{MUTATION_COMMAND}}|{{SERVICE_NAME}}"), "AGENTS.md", context)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if string(output) != "N/A|N/A|api" {
		t.Errorf("output = %q, want N/A/N/A/api", output)
	}
}

func TestResolveRejectsUnknownMarker(t *testing.T) {
	_, err := Resolve([]byte("{{NOPE}}"), "AGENTS.md", testContext())
	if err == nil {
		t.Fatal("Resolve() error = nil, want unknown marker")
	}
	if !strings.Contains(err.Error(), "AGENTS.md") || !strings.Contains(err.Error(), "NOPE") {
		t.Errorf("error = %q, want file and marker", err)
	}
}

func TestResolveRendersPendingDescriptionAsTBD(t *testing.T) {
	context := testContext()
	context.Description = ""
	output, err := Resolve([]byte("{{ONE_LINE_DESCRIPTION}}"), "AGENTS.md", context)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	if string(output) != "TBD" {
		t.Errorf("Resolve() = %q, want TBD", output)
	}
}

func TestResolveRejectsMissingProfile(t *testing.T) {
	context := testContext()
	context.Stacks = nil
	context.ProfileLoaded = false
	context.Profile = profile.Data{}
	if _, err := Resolve([]byte("{{STACK_SUMMARY}}"), "AGENTS.md", context); err == nil {
		t.Fatal("Resolve() error = nil, want missing profile")
	}
}

func TestResolveRejectsUnresolvedValue(t *testing.T) {
	context := testContext()
	context.Profile.Commands["test"] = "{{BUILD_COMMAND}}"
	if _, err := Resolve([]byte("{{TEST_COMMAND}}"), "AGENTS.md", context); err == nil {
		t.Fatal("Resolve() error = nil, want unresolved value")
	}
}

func TestStacksTableWithoutStacksIsNA(t *testing.T) {
	context := testContext()
	context.Stacks = nil
	output, err := Resolve([]byte("{{STACKS_TABLE}}"), "AGENTS.md", context)
	if err != nil || string(output) != "N/A" {
		t.Errorf("Resolve() = %q, %v, want N/A", output, err)
	}
}

func TestStacksTableUsesProfileForSingleStack(t *testing.T) {
	output, err := Resolve([]byte("{{STACKS_TABLE}}"), "AGENTS.md", testContext())
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	for _, want := range []string{"| Stack | Profile |", "`go`", "`go test ./...`"} {
		if !strings.Contains(string(output), want) {
			t.Errorf("stack table = %q, want %q", output, want)
		}
	}
}

func TestResolveWithoutMarkersReturnsSameBytes(t *testing.T) {
	input := []byte("plain content\n")
	output, err := Resolve(input, "AGENTS.md", Context{})
	if err != nil || string(output) != string(input) {
		t.Errorf("Resolve() = %q, %v", output, err)
	}
}

func TestResolveToolSlotsUsesDeclaredTools(t *testing.T) {
	context := testContext()
	context.Tools = map[string]string{
		"TOOL-LIBS-RESEARCH": "  context7  ",
		"TOOL-MEMORY":        "engram",
		"TOOL-BROWSER":       "playwright",
		"TOOL-ISSUES":        "github",
	}
	input := []byte("{{TOOL-LIBS-RESEARCH}}|{{TOOL-MEMORY}}|{{TOOL-BROWSER}}|{{TOOL-ISSUES}}")
	output, err := Resolve(input, "AGENTS.md", context)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	want := "context7|engram|playwright|github"
	if string(output) != want {
		t.Errorf("Resolve() = %q, want %q", output, want)
	}
}

func TestResolveEmptyToolSlotsUseFallbacks(t *testing.T) {
	context := testContext()
	context.Tools = map[string]string{"TOOL-LIBS-RESEARCH": "   "}
	input := []byte("{{TOOL-LIBS-RESEARCH}}|{{TOOL-MEMORY}}|{{TOOL-BROWSER}}|{{TOOL-ISSUES}}")
	output, err := Resolve(input, "AGENTS.md", context)
	if err != nil {
		t.Fatalf("Resolve() error = %v", err)
	}
	want := "the official documentation|none configured|the available web sources|the project's issue tracker"
	if string(output) != want {
		t.Errorf("Resolve() = %q, want %q", output, want)
	}
}

func TestResolveRejectsUnknownToolPlaceholder(t *testing.T) {
	_, err := Resolve([]byte("{{TOOL-NOPE}}"), "AGENTS.md", testContext())
	if err == nil {
		t.Fatal("Resolve() error = nil, want unknown placeholder")
	}
	if !strings.Contains(err.Error(), "TOOL-NOPE") {
		t.Errorf("error = %q, want the unknown token", err)
	}
}
