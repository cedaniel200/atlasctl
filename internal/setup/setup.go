// Package setup resolves the answers of the initial configuration: host,
// language, project layout, profile and bundles. It detects first, asks only
// what remains ambiguous and records unanswered questions as pending. It never
// writes to the project.
package setup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/fsutil"
	"github.com/cedaniel200/atlasctl/internal/host"
	"github.com/cedaniel200/atlasctl/internal/i18n"
	"github.com/cedaniel200/atlasctl/internal/spec"
	"github.com/cedaniel200/atlasctl/internal/state"
)

// DefaultBundle is the activation set of a new project in 0.6.0.
const DefaultBundle = "dev"

// Answers carries the flag equivalents of the interview. Empty values mean the
// question was not answered by a flag.
type Answers struct {
	Host            string
	Name            string
	Description     string
	Domain          string
	BasePackage     string
	Docs            string
	NoDocs          bool
	Decisions       string
	NoDecisions     bool
	Specs           string
	Changes         string
	Bundles         []string
	Preset          string
	Profile         string
	Stacks          []StackAnswer
	ContentLanguage string
	Tools           map[string]string
}

// StackAnswer is one explicit --stack <id>=<path> declaration.
type StackAnswer struct {
	ID   string
	Path string
}

// Request is the input of a setup resolution.
type Request struct {
	Project     string
	Existing    *state.State
	Answers     Answers
	Interactive bool
	Prompter    Prompter
	Catalog     i18n.Catalog
	Getenv      func(string) string
	CLILanguage string
	LangSet     bool
}

// Result is the resolved state fragment plus the active bundle request. The
// command layer completes the state with the engine version, content version
// and hook status.
type Result struct {
	State    state.State
	Pending  []string
	Complete bool
	Bundles  []string
	Preset   string
	Strategy host.Strategy
}

// Resolve detects, asks and leaves pending questions without writing.
func Resolve(request Request) (Result, error) {
	if request.Project == "" {
		return Result{}, errors.New("setup: project root is required")
	}
	if request.Answers.Docs != "" && request.Answers.NoDocs {
		return Result{}, errors.New("setup: --docs and --no-docs cannot be combined")
	}
	if request.Answers.Decisions != "" && request.Answers.NoDecisions {
		return Result{}, errors.New("setup: --decisions and --no-decisions cannot be combined")
	}
	if request.Interactive && request.Prompter != nil && request.Catalog == nil {
		return Result{}, errors.New("setup: a prompt catalog is required")
	}

	resolved := state.State{SchemaVersion: state.SchemaVersion}
	if request.Existing != nil {
		resolved = *request.Existing
	}
	pending := pendingSet(request.Existing)

	cliLanguage := request.CLILanguage
	if cliLanguage == "" {
		cliLanguage = string(i18n.English)
	}

	strategy, err := resolveHost(request, &resolved, pending)
	if err != nil {
		return Result{}, err
	}
	if err := resolveLanguage(request, &resolved, pending, cliLanguage); err != nil {
		return Result{}, err
	}
	if err := resolveProjectData(request, &resolved, pending); err != nil {
		return Result{}, err
	}
	if err := resolveStacks(request, &resolved, pending); err != nil {
		return Result{}, err
	}
	resolved.SpecEngine = resolveSpecEngine(request.Project, request.Existing)
	if err := resolveDocs(request, &resolved, pending); err != nil {
		return Result{}, err
	}
	if err := resolveDecisions(request, &resolved, pending); err != nil {
		return Result{}, err
	}
	if err := resolveSpecLayout(request, &resolved); err != nil {
		return Result{}, err
	}
	if err := resolveTools(request, &resolved); err != nil {
		return Result{}, err
	}
	bundles, preset, err := resolveBundles(request, &resolved, pending)
	if err != nil {
		return Result{}, err
	}

	ordered := sortPending(pending)
	resolved.Setup = state.Setup{Complete: len(ordered) == 0, Pending: ordered}
	return Result{
		State:    resolved,
		Pending:  ordered,
		Complete: len(ordered) == 0,
		Bundles:  bundles,
		Preset:   preset,
		Strategy: strategy,
	}, nil
}

func resolveHost(request Request, resolved *state.State, pending map[string]bool) (host.Strategy, error) {
	if request.Answers.Host != "" {
		strategy, err := host.Lookup(request.Answers.Host)
		if err != nil {
			return nil, err
		}
		resolved.Host = state.Host{ID: strategy.ID(), Source: "flag", Evidence: []string{}}
		delete(pending, PendingHost)
		return strategy, nil
	}

	if request.Existing != nil && request.Existing.Host.ID != "" && !pending[PendingHost] {
		strategy, err := host.Lookup(request.Existing.Host.ID)
		if err != nil {
			return nil, err
		}
		resolved.Host = request.Existing.Host
		return strategy, nil
	}

	resolution, err := host.Resolve(request.Project, "", request.Getenv)
	if err != nil {
		return nil, err
	}
	if resolution.Host != "" && resolution.Reason != host.ReasonProject {
		return chooseHost(resolution, resolved, pending)
	}

	if resolution.Reason == host.ReasonProject {
		if request.Interactive && request.Prompter != nil {
			answer, err := ask(request, "setup.prompt.host", map[string]string{
				"choices":  joinChoices(host.IDs()),
				"default":  resolution.Host,
				"detected": hostDetectionHint(resolution),
			}, resolution.Host)
			if err != nil {
				return nil, err
			}
			if answer == "" || answer == "none" {
				pending[PendingHost] = true
				resolved.Host = state.Host{Evidence: []string{}}
				return nil, nil
			}
			strategy, err := host.Lookup(answer)
			if err != nil {
				return nil, err
			}
			resolved.Host = state.Host{ID: strategy.ID(), Source: "question", Evidence: []string{}}
			delete(pending, PendingHost)
			return strategy, nil
		}
		return nil, fmt.Errorf("setup: project evidence suggests host %q; confirm with --host %s (supported: %s)",
			resolution.Host, resolution.Host, strings.Join(host.IDs(), ", "))
	}

	if request.Interactive && request.Prompter != nil {
		answer, err := ask(request, "setup.prompt.host", map[string]string{
			"choices":  joinChoices(host.IDs()),
			"default":  "none",
			"detected": "",
		}, "none")
		if err != nil {
			return nil, err
		}
		if answer != "" && answer != "none" {
			strategy, err := host.Lookup(answer)
			if err != nil {
				return nil, err
			}
			resolved.Host = state.Host{ID: strategy.ID(), Source: "question", Evidence: []string{}}
			delete(pending, PendingHost)
			return strategy, nil
		}
		pending[PendingHost] = true
		resolved.Host = state.Host{Evidence: []string{}}
		return nil, nil
	}

	return nil, fmt.Errorf("setup: no host selected; pass --host <%s>", strings.Join(host.IDs(), "|"))
}

func chooseHost(resolution host.Resolution, resolved *state.State, pending map[string]bool) (host.Strategy, error) {
	strategy, err := host.Lookup(resolution.Host)
	if err != nil {
		return nil, err
	}
	resolved.Host = state.Host{
		ID:       resolution.Host,
		Source:   hostSource(resolution.Reason),
		Evidence: hostEvidence(resolution.Evidence),
	}
	delete(pending, PendingHost)
	return strategy, nil
}

func hostDetectionHint(resolution host.Resolution) string {
	for _, evidence := range resolution.Evidence {
		if evidence.Host == resolution.Host && len(evidence.Paths) > 0 {
			return "; detected by " + strings.Join(evidence.Paths, ", ")
		}
	}
	return ""
}

func resolveLanguage(request Request, resolved *state.State, pending map[string]bool, cliLanguage string) error {
	if request.Answers.ContentLanguage != "" {
		language, ok := i18n.Parse(request.Answers.ContentLanguage)
		if !ok {
			return fmt.Errorf("setup: unsupported language %q", request.Answers.ContentLanguage)
		}
		resolved.Language.User = string(language)
		if request.LangSet || resolved.Language.CLI == "" {
			resolved.Language.CLI = cliLanguage
		}
		if resolved.Language.Agent == "" {
			resolved.Language.Agent = "en"
		}
		delete(pending, PendingLanguage)
		return nil
	}

	// --lang is the CLI language only: it never edits the content language of an
	// existing project. A new project needs a content default, so it falls back to
	// the CLI language when no content language has been recorded yet. An
	// existing project with no content language must resolve it explicitly.
	if request.LangSet {
		resolved.Language.CLI = cliLanguage
		if resolved.Language.Agent == "" {
			resolved.Language.Agent = "en"
		}
		if resolved.Language.User == "" {
			switch {
			case request.Existing == nil:
				resolved.Language.User = cliLanguage
				delete(pending, PendingLanguage)
			case request.Interactive && request.Prompter != nil:
				// Fall through to the language question below.
			default:
				return fmt.Errorf("setup: content language is pending; pass --content-lang <es|en> or answer the language question")
			}
		}
		if resolved.Language.User != "" {
			return nil
		}
	}

	if request.Existing != nil && request.Existing.Language.User != "" && !pending[PendingLanguage] {
		resolved.Language = request.Existing.Language
		return nil
	}

	if request.Interactive && request.Prompter != nil {
		answer, err := ask(request, "setup.prompt.language", map[string]string{"default": cliLanguage}, cliLanguage)
		if err != nil {
			return err
		}
		language, ok := i18n.Parse(answer)
		if !ok {
			return fmt.Errorf("setup: unsupported language %q", answer)
		}
		resolved.Language = state.Language{CLI: cliLanguage, User: string(language), Agent: "en"}
		delete(pending, PendingLanguage)
		return nil
	}

	resolved.Language = state.Language{CLI: cliLanguage, User: cliLanguage, Agent: "en"}
	pending[PendingLanguage] = true
	return nil
}

func resolveStacks(request Request, resolved *state.State, pending map[string]bool) error {
	stacks := state.Stacks{}
	if request.Existing != nil {
		stacks = append(stacks, request.Existing.Stacks...)
	}
	hasFlags := len(request.Answers.Stacks) > 0
	if len(stacks) == 0 || hasFlags {
		for _, detected := range DetectStacks(request.Project) {
			if hasStackID(stacks, detected.Stack.ID) || hasStackPath(stacks, detected.Stack.PrimaryPath()) {
				continue
			}
			stacks = append(stacks, detected.Stack)
		}
	}
	if hasFlags {
		for _, answer := range request.Answers.Stacks {
			id := strings.TrimSpace(answer.ID)
			value := strings.TrimSpace(answer.Path)
			if err := validateStackID(id); err != nil {
				return err
			}
			if err := validateStackPath(value); err != nil {
				return fmt.Errorf("setup: stack %q path: %w", id, err)
			}
			absolute := filepath.Join(request.Project, filepath.FromSlash(value))
			info, err := os.Stat(absolute)
			if err != nil || !info.IsDir() {
				return fmt.Errorf("setup: stack %q path %q is not a directory", id, value)
			}
			profile := FallbackProfile
			if proposal, ok := DetectProfile(absolute); ok {
				profile = proposal.ID
			}
			stack := state.Stack{ID: id, Profile: profile, Paths: []string{value}}
			replaced := false
			for index := range stacks {
				if stacks[index].ID == id || stacks[index].PrimaryPath() == value {
					stacks[index] = stack
					replaced = true
					break
				}
			}
			if !replaced {
				stacks = append(stacks, stack)
			}
		}
	}
	if len(stacks) == 0 && request.Existing != nil {
		if profileID := strings.TrimSpace(request.Existing.Profile); profileID != "" && profileID != FallbackProfile {
			stacks = append(stacks, state.Stack{ID: ProjectStackID(request.Project), Profile: profileID, Paths: []string{"."}})
		}
	}
	if explicit := strings.TrimSpace(request.Answers.Profile); explicit != "" {
		if len(stacks) > 1 {
			return fmt.Errorf("setup: --profile applies to a single stack; %d stacks are declared", len(stacks))
		}
		if len(stacks) == 0 {
			stacks = append(stacks, state.Stack{ID: ProjectStackID(request.Project), Profile: explicit, Paths: []string{"."}})
		} else {
			stacks[0].Profile = explicit
		}
	}
	normalized, err := normalizeStackSet(stacks)
	if err != nil {
		return err
	}
	if len(normalized) == 0 {
		resolved.Stacks = nil
		resolved.Profile = strings.TrimSpace(request.Answers.Profile)
		if resolved.Profile == "" {
			resolved.Profile = FallbackProfile
			pending[PendingStack] = true
		}
		return nil
	}
	resolved.Stacks = normalized
	resolved.Profile = normalized[0].Profile
	unknown := false
	for _, stack := range normalized {
		if stack.Profile == "" || stack.Profile == FallbackProfile {
			unknown = true
			break
		}
	}
	if unknown {
		pending[PendingStack] = true
	} else {
		delete(pending, PendingStack)
	}
	return nil
}

func normalizeStackSet(stacks state.Stacks) (state.Stacks, error) {
	byID := map[string]state.Stack{}
	for _, stack := range stacks {
		stack.ID = strings.TrimSpace(stack.ID)
		stack.Profile = strings.TrimSpace(stack.Profile)
		if stack.ID == "" {
			stack.ID = stack.Profile
		}
		if stack.Profile == "" {
			stack.Profile = stack.ID
		}
		if err := validateStackID(stack.ID); err != nil {
			return nil, err
		}
		if len(stack.Paths) == 0 {
			stack.Paths = []string{"."}
		}
		for index, value := range stack.Paths {
			value = strings.TrimSpace(value)
			if value == "" {
				value = "."
			}
			if err := validateStackPath(value); err != nil {
				return nil, fmt.Errorf("setup: stack %q path %q: %w", stack.ID, value, err)
			}
			stack.Paths[index] = value
		}
		byID[stack.ID] = stack
	}
	normalized := make(state.Stacks, 0, len(byID))
	for _, stack := range byID {
		normalized = append(normalized, stack)
	}
	sort.Slice(normalized, func(i, j int) bool {
		if normalized[i].PrimaryPath() != normalized[j].PrimaryPath() {
			return normalized[i].PrimaryPath() < normalized[j].PrimaryPath()
		}
		return normalized[i].ID < normalized[j].ID
	})
	return normalized, nil
}

func validateStackPath(value string) error {
	if value == "." {
		return nil
	}
	return fsutil.ValidateRelative(value)
}

func hasStackID(stacks state.Stacks, id string) bool {
	for _, stack := range stacks {
		if stack.ID == id {
			return true
		}
	}
	return false
}

func hasStackPath(stacks state.Stacks, value string) bool {
	for _, stack := range stacks {
		for _, path := range stack.Paths {
			if path == value {
				return true
			}
		}
	}
	return false
}

func validateStackID(id string) error {
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, "/\\") {
		return fmt.Errorf("setup: invalid stack id %q", id)
	}
	return nil
}

// resolveTools applies the declared tool slots. An empty map leaves the
// existing tools untouched, so configure without --tool keeps them.
func resolveTools(request Request, resolved *state.State) error {
	if len(request.Answers.Tools) == 0 {
		return nil
	}
	slots := make([]string, 0, len(request.Answers.Tools))
	for slot := range request.Answers.Tools {
		slots = append(slots, slot)
	}
	sort.Strings(slots)
	for _, slot := range slots {
		if err := resolved.Tools.SetTool(slot, request.Answers.Tools[slot]); err != nil {
			return fmt.Errorf("setup: %w", err)
		}
	}
	return nil
}

func resolveSpecEngine(project string, existing *state.State) state.SpecEngine {
	if existing != nil && existing.SpecEngine.ID != "" {
		return existing.SpecEngine
	}
	return spec.Detect(project)
}

func hostSource(reason host.Reason) string {
	switch reason {
	case host.ReasonFlag:
		return "flag"
	case host.ReasonProject:
		return "evidence"
	case host.ReasonEnvironment, host.ReasonEnvironmentAndProject:
		return "env"
	default:
		return ""
	}
}

func hostEvidence(evidence []host.Evidence) []string {
	set := map[string]bool{}
	for _, item := range evidence {
		for _, signal := range item.Signals {
			set[signal] = true
		}
		for _, path := range item.Paths {
			set[path] = true
		}
	}
	return sortedStrings(set)
}
