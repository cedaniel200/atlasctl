// Package state reads and writes the engine's project state and manifest.
package state

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/cedaniel200/atlasctl/internal/fsutil"
)

const (
	// SchemaVersion is the schema version this build reads and writes.
	SchemaVersion = 2

	// MaxParallelAuto lets the engine derive the parallelism from the machine.
	MaxParallelAuto = "auto"
)

// Stack is one stack declared in the project. Two stacks may share a profile;
// their paths and adapter names still differ.
type Stack struct {
	ID      string   `json:"id"`
	Profile string   `json:"profile"`
	Paths   []string `json:"paths"`
}

// PrimaryPath is the first declared path, or the project root.
func (s Stack) PrimaryPath() string {
	if len(s.Paths) == 0 {
		return "."
	}
	return s.Paths[0]
}

// Stacks is the declared stack list. It accepts both the legacy array of
// profile ids and the object form, so existing projects keep loading.
type Stacks []Stack

// UnmarshalJSON maps a legacy string array to objects and normalizes the
// object form.
func (s *Stacks) UnmarshalJSON(data []byte) error {
	if len(data) == 0 || string(data) == "null" {
		*s = Stacks{}
		return nil
	}
	var objects []Stack
	if err := json.Unmarshal(data, &objects); err == nil {
		*s = normalizeStacks(objects)
		return nil
	}
	var names []string
	if err := json.Unmarshal(data, &names); err == nil {
		stacks := make([]Stack, 0, len(names))
		for _, name := range names {
			if name = strings.TrimSpace(name); name != "" {
				stacks = append(stacks, Stack{ID: name, Profile: name, Paths: []string{"."}})
			}
		}
		*s = normalizeStacks(stacks)
		return nil
	}
	return fmt.Errorf("state: unsupported stacks format")
}

func normalizeStacks(stacks []Stack) Stacks {
	out := make(Stacks, 0, len(stacks))
	for _, stack := range stacks {
		stack.ID = strings.TrimSpace(stack.ID)
		stack.Profile = strings.TrimSpace(stack.Profile)
		if stack.ID == "" {
			stack.ID = stack.Profile
		}
		if stack.Profile == "" {
			stack.Profile = stack.ID
		}
		if stack.ID == "" || stack.Profile == "" {
			continue
		}
		if len(stack.Paths) == 0 {
			stack.Paths = []string{"."}
		}
		for index, value := range stack.Paths {
			value = strings.TrimSpace(value)
			if value == "" {
				value = "."
			}
			stack.Paths[index] = strings.ReplaceAll(value, "\\", "/")
		}
		out = append(out, stack)
	}
	return out
}

// Tool slot identifiers. Content refers to tools through these closed slots and
// never names a concrete tool.
const (
	SlotLibsResearch = "TOOL-LIBS-RESEARCH"
	SlotMemory       = "TOOL-MEMORY"
	SlotBrowser      = "TOOL-BROWSER"
	SlotIssues       = "TOOL-ISSUES"
)

// ToolSlots is the closed list of slot identifiers in canonical order.
var ToolSlots = []string{SlotLibsResearch, SlotMemory, SlotBrowser, SlotIssues}

const maxToolValueLength = 64

// Tools declares which tool fills each slot. An empty value keeps the slot in
// its fallback form.
type Tools struct {
	LibsResearch string `json:"libs-research"`
	Memory       string `json:"memory"`
	Browser      string `json:"browser"`
	Issues       string `json:"issues"`
}

// ParseToolSlot maps a flag name to its canonical slot identifier. It accepts
// the canonical identifier case-insensitively and the state key (memory,
// libs-research, browser, issues), also case-insensitively.
func ParseToolSlot(name string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "tool-libs-research", "libs-research":
		return SlotLibsResearch, nil
	case "tool-memory", "memory":
		return SlotMemory, nil
	case "tool-browser", "browser":
		return SlotBrowser, nil
	case "tool-issues", "issues":
		return SlotIssues, nil
	default:
		return "", fmt.Errorf("state: unknown tool slot %q; closed list: %s", strings.TrimSpace(name), strings.Join(ToolSlots, ", "))
	}
}

// CleanToolValue trims whitespace and validates a tool value. Control
// characters, placeholder markers and values longer than 64 characters are
// rejected.
func CleanToolValue(value string) (string, error) {
	for _, character := range value {
		if unicode.IsControl(character) {
			return "", fmt.Errorf("value contains control characters")
		}
	}
	if strings.Contains(value, "{{") || strings.Contains(value, "}}") {
		return "", fmt.Errorf("value contains placeholder markers")
	}
	trimmed := strings.TrimSpace(value)
	if utf8.RuneCountInString(trimmed) > maxToolValueLength {
		return "", fmt.Errorf("value exceeds %d characters", maxToolValueLength)
	}
	return trimmed, nil
}

// SetTool assigns a value to a slot named by canonical identifier or state key.
// An empty value clears the slot.
func (t *Tools) SetTool(name, value string) error {
	slot, err := ParseToolSlot(name)
	if err != nil {
		return err
	}
	cleaned, err := CleanToolValue(value)
	if err != nil {
		return fmt.Errorf("state: tool slot %s: %w", slot, err)
	}
	t.set(slot, cleaned)
	return nil
}

// SlotValues returns every slot mapped to its declared value.
func (t Tools) SlotValues() map[string]string {
	return map[string]string{
		SlotLibsResearch: t.LibsResearch,
		SlotMemory:       t.Memory,
		SlotBrowser:      t.Browser,
		SlotIssues:       t.Issues,
	}
}

func (t *Tools) set(slot, value string) {
	switch slot {
	case SlotLibsResearch:
		t.LibsResearch = value
	case SlotMemory:
		t.Memory = value
	case SlotBrowser:
		t.Browser = value
	case SlotIssues:
		t.Issues = value
	}
}

// UnmarshalJSON enforces the closed tool slot list and validates each value so
// a hand-edited state cannot smuggle unknown slots or placeholder markers in.
func (t *Tools) UnmarshalJSON(data []byte) error {
	*t = Tools{}
	if len(data) == 0 || string(data) == "null" {
		return nil
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("state: tools: %w", err)
	}
	keys := make([]string, 0, len(raw))
	for key := range raw {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		slot, ok := storageSlot(key)
		if !ok {
			return fmt.Errorf("state: unknown tool slot %q; closed list: %s", key, strings.Join(ToolSlots, ", "))
		}
		var decoded any
		if err := json.Unmarshal(raw[key], &decoded); err != nil {
			return fmt.Errorf("state: tool slot %s: expected a string", slot)
		}
		value, ok := decoded.(string)
		if !ok {
			return fmt.Errorf("state: tool slot %s: expected a string", slot)
		}
		cleaned, err := CleanToolValue(value)
		if err != nil {
			return fmt.Errorf("state: tool slot %s: %w", slot, err)
		}
		t.set(slot, cleaned)
	}
	return nil
}

func storageSlot(key string) (string, bool) {
	switch key {
	case "libs-research", SlotLibsResearch:
		return SlotLibsResearch, true
	case "memory", SlotMemory:
		return SlotMemory, true
	case "browser", SlotBrowser:
		return SlotBrowser, true
	case "issues", SlotIssues:
		return SlotIssues, true
	default:
		return "", false
	}
}

// State is the project state stored in .atlas/state.json.
type State struct {
	SchemaVersion  int               `json:"schema_version"`
	EngineVersion  string            `json:"engine_version"`
	Name           string            `json:"name"`
	Description    string            `json:"description"`
	Domain         string            `json:"domain"`
	BasePackage    string            `json:"base_package"`
	Bundles        []string          `json:"bundles"`
	Setup          Setup             `json:"setup"`
	Host           Host              `json:"host"`
	SpecEngine     SpecEngine        `json:"spec_engine"`
	Language       Language          `json:"language"`
	Layout         Layout            `json:"layout"`
	Hooks          Hooks             `json:"hooks"`
	MaxParallel    string            `json:"max_parallel"`
	Content        Content           `json:"content"`
	Profile        string            `json:"profile"`
	Stacks         Stacks            `json:"stacks"`
	Packs          []string          `json:"packs"`
	OptionalAgents []string          `json:"optional_agents"`
	Architecture   Architecture      `json:"architecture"`
	Tools          Tools             `json:"tools"`
	Preferences    map[string]string `json:"preferences"`
}

// Setup records whether the initial configuration is complete and which
// questions are still pending. A project with pending items is operational;
// check reports them without failing.
type Setup struct {
	Complete bool     `json:"complete"`
	Pending  []string `json:"pending"`
}

// Host identifies the active host, how it was resolved and the evidence used.
// Source is one of env, evidence, flag or question.
type Host struct {
	ID       string   `json:"id"`
	Source   string   `json:"source"`
	Evidence []string `json:"evidence"`
}

// SpecEngine declares which specification engine the project uses and where it
// lives, so the engine never hardcodes a directory.
type SpecEngine struct {
	ID   string `json:"id"`
	Root string `json:"root"`
}

// Language separates the language of the binary from the language of the
// content it applies.
type Language struct {
	CLI   string `json:"cli"`
	User  string `json:"user"`
	Agent string `json:"agent"`
}

// Layout declares where the project keeps its documentation, decisions and
// specification-engine paths. A nil pointer means the route is absent: the
// project has no decisions directory, no specs directory or no changes path.
type Layout struct {
	Docs      string  `json:"docs"`
	Decisions *string `json:"decisions"`
	Specs     *string `json:"specs"`
	Changes   *string `json:"changes"`
}

// Hooks records whether the Git hooks are installed.
type Hooks struct {
	Installed bool `json:"installed"`
}

// Content records the versions of the content the project was built from.
// BundleVersion keeps the version of the first active bundle for backward
// compatibility; BundleVersions records every active bundle and its version.
type Content struct {
	BundleVersion  string            `json:"bundle_version"`
	BundleVersions map[string]string `json:"bundle_versions,omitempty"`
}

// Architecture records the project's stance and any notes the human provided.
type Architecture struct {
	Stance string `json:"stance"`
	Notes  string `json:"notes"`
}

// Load reads and decodes a state file. A v1 state is mapped to the v2 shape
// but keeps SchemaVersion at 1, so callers still require an explicit migration.
func Load(path string) (*State, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	var probe struct {
		SchemaVersion int `json:"schema_version"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return nil, fmt.Errorf("decode %s: %w", path, err)
	}
	if err := checkReadableSchema(probe.SchemaVersion); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if probe.SchemaVersion >= SchemaVersion {
		var value State
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, fmt.Errorf("decode %s: %w", path, err)
		}
		return &value, nil
	}

	var legacy legacyState
	if err := json.Unmarshal(data, &legacy); err != nil {
		return nil, fmt.Errorf("decode %s as schema v1: %w", path, err)
	}
	value, err := legacy.toState()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return value, nil
}

// Save encodes and writes a state file.
func Save(path string, value *State) error {
	if err := requireWritableSchema(value.SchemaVersion); err != nil {
		return err
	}
	return saveJSON(path, value.normalized())
}

func (s *State) normalized() State {
	out := *s
	out.Bundles = nonNil(out.Bundles)
	out.Setup.Pending = nonNil(out.Setup.Pending)
	out.Host.Evidence = nonNil(out.Host.Evidence)
	out.Stacks = normalizeStacks(out.Stacks)
	out.Packs = nonNil(out.Packs)
	out.OptionalAgents = nonNil(out.OptionalAgents)
	out.Tools = out.Tools.normalized()
	if out.Preferences == nil {
		out.Preferences = map[string]string{}
	}
	return out
}

func (t Tools) normalized() Tools {
	t.LibsResearch = strings.TrimSpace(t.LibsResearch)
	t.Memory = strings.TrimSpace(t.Memory)
	t.Browser = strings.TrimSpace(t.Browser)
	t.Issues = strings.TrimSpace(t.Issues)
	return t
}

func nonNil(values []string) []string {
	if values == nil {
		return []string{}
	}
	return values
}

func saveJSON(path string, value any) error {
	data, err := encode(value)
	if err != nil {
		return fmt.Errorf("encode %s: %w", path, err)
	}
	if err := fsutil.WriteFile(path, data); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

func encode(value any) ([]byte, error) {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
