// Package commands wires create, adopt, configure and apply: it resolves the
// specification engine and layout, selects bundles, renders host artifacts,
// plans, applies, manages the hook configuration and records the state.
package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/cedaniel200/atlasctl/internal/apply"
	"github.com/cedaniel200/atlasctl/internal/bundle"
	"github.com/cedaniel200/atlasctl/internal/content"
	"github.com/cedaniel200/atlasctl/internal/fsutil"
	"github.com/cedaniel200/atlasctl/internal/hooks"
	"github.com/cedaniel200/atlasctl/internal/host"
	"github.com/cedaniel200/atlasctl/internal/i18n"
	"github.com/cedaniel200/atlasctl/internal/plan"
	"github.com/cedaniel200/atlasctl/internal/projectlock"
	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/spec"
	"github.com/cedaniel200/atlasctl/internal/state"
)

// EngineVersion is the version recorded by this build. Distribution injects it
// with -ldflags -X at release time; the default keeps local builds usable.
var EngineVersion = "0.6.0"

// saveStateFile is a seam for tests that need to exercise a failed write. The
// production path is state.Save.
var saveStateFile = state.Save

// ErrNotConfigured reports a command that needs an adopted project.
var ErrNotConfigured = errors.New("commands: project is not configured; run create or adopt first")

// contentRoutes are the project routes the engine may materialize outside
// .atlas/ and the host routes: the shared contract, the canonical skills, the
// legal notices, the harness guides and the owned project-context seed.
var contentRoutes = []string{
	"AGENTS.md",
	".agents/skills",
	"docs/harness",
	"docs/project-context.md",
}

// seedOptions declares which adopter-owned files the command may seed. All
// commands seed the project context when the layout declares docs and the file
// is absent. Only create and adopt seed the detected stack profile;
// ProfileRequired makes an explicit --profile fail clearly when neither the
// project nor the snapshot provides the file.
type seedOptions struct {
	ProjectContext  bool
	Profile         bool
	ProfileRequired bool
}

// Request is the input of create, adopt or configure.
type Request struct {
	Project     string
	Answers     setup.Answers
	Snapshot    string
	Interactive bool
	Prompter    setup.Prompter
	Getenv      func(string) string
	Catalog     i18n.Catalog
	CLILanguage string
	LangSet     bool
}

// ApplyRequest is the input of an application over an adopted project.
type ApplyRequest struct {
	Project  string
	Snapshot string
	Bundles  []string
	Preset   string
	Host     string
	Prune    bool
	DryRun   bool
}

// Result is the outcome of the command.
type Result struct {
	State           state.State
	Pending         []string
	Complete        bool
	AlreadyAdopted  bool
	DryRun          bool
	Report          *apply.Report
	Hooks           hooks.Report
	ProjectContext  string
	StrandedContext string
	SeededProfile   string
	ProfileSeeds    []ProfileSeed
	ConfigNotes     []ConfigNote
}

// Create resolves the initial configuration and materializes the minimum.
func Create(request Request) (Result, error) {
	return run(request, true)
}

// Adopt adds the harness to an existing project without moving its files. An
// already adopted project is reported, not failed: the human can use configure
// or apply.
func Adopt(request Request) (Result, error) {
	lock, err := acquireProjectLock(request.Project)
	if err != nil {
		return Result{}, err
	}
	defer releaseProjectLock(lock)
	existing, err := loadState(filepath.Join(request.Project, ".atlas", "state.json"))
	if err != nil {
		return Result{}, err
	}
	if existing != nil {
		if _, err := spec.Resolve(existing.SpecEngine, request.Project); err != nil {
			return Result{}, err
		}
		return Result{
			State:          *existing,
			Pending:        existing.Setup.Pending,
			Complete:       existing.Setup.Complete,
			AlreadyAdopted: true,
		}, nil
	}
	return runLocked(request, true, lock != nil)
}

// Configure updates an adopted project without rewriting owned or override
// content: it reuses the same pipeline, whose plan is idempotent.
func Configure(request Request) (Result, error) {
	lock, err := acquireProjectLock(request.Project)
	if err != nil {
		return Result{}, err
	}
	defer releaseProjectLock(lock)
	existing, err := loadState(filepath.Join(request.Project, ".atlas", "state.json"))
	if err != nil {
		return Result{}, err
	}
	if existing == nil {
		return Result{}, ErrNotConfigured
	}
	// A CLI language change must not invent a content language. When the project
	// has none and the request only carries --lang, update the communication
	// setting and leave the content and its pending question untouched.
	if request.LangSet && reflect.DeepEqual(request.Answers, setup.Answers{}) && strings.TrimSpace(existing.Language.User) == "" {
		if request.CLILanguage != "" {
			existing.Language.CLI = request.CLILanguage
		}
		if existing.Language.Agent == "" {
			existing.Language.Agent = "en"
		}
		if err := saveStateFile(filepath.Join(request.Project, ".atlas", "state.json"), existing); err != nil {
			return Result{}, err
		}
		return Result{
			State:    *existing,
			Pending:  existing.Setup.Pending,
			Complete: existing.Setup.Complete,
		}, nil
	}
	return runLocked(request, false, lock != nil)
}

// Apply updates an adopted project with the existing state and manifest. It
// never asks setup questions; flags only override bundles, host or pruning.
func Apply(request ApplyRequest) (Result, error) {
	if request.Project == "" {
		return Result{}, errors.New("commands: project root is required")
	}
	lock, err := acquireProjectLock(request.Project)
	if err != nil {
		return Result{}, err
	}
	defer releaseProjectLock(lock)
	existing, manifest, err := loadExisting(request.Project)
	if err != nil {
		return Result{}, err
	}
	if existing == nil {
		return Result{}, ErrNotConfigured
	}

	st := *existing
	var strategy host.Strategy
	if st.Host.ID != "" {
		strategy, err = host.Lookup(st.Host.ID)
		if err != nil {
			return Result{}, err
		}
	}
	if request.Host != "" {
		strategy, err = host.Lookup(request.Host)
		if err != nil {
			return Result{}, err
		}
		if request.Host != st.Host.ID {
			st.Host = state.Host{ID: strategy.ID(), Source: "flag", Evidence: []string{}}
		}
	}

	bundles := request.Bundles
	if len(bundles) == 0 {
		bundles = st.Bundles
	}
	if len(bundles) == 0 && request.Preset == "" {
		bundles = []string{setup.DefaultBundle}
	}
	return deploy(request.Project, request.Snapshot, existing, manifest, st, strategy, bundles, request.Preset, request.Prune, request.DryRun, seedOptions{ProjectContext: true}, lock != nil)
}

func run(request Request, seedOwned bool) (Result, error) {
	if request.Project == "" {
		return Result{}, errors.New("commands: project root is required")
	}
	lock, err := acquireProjectLock(request.Project)
	if err != nil {
		return Result{}, err
	}
	defer releaseProjectLock(lock)
	return runLocked(request, seedOwned, lock != nil)
}

func runLocked(request Request, seedOwned, lockHeld bool) (Result, error) {
	existing, manifest, err := loadExisting(request.Project)
	if err != nil {
		return Result{}, err
	}

	resolved, err := setup.Resolve(setup.Request{
		Project:     request.Project,
		Existing:    existing,
		Answers:     request.Answers,
		Interactive: request.Interactive,
		Prompter:    request.Prompter,
		Catalog:     request.Catalog,
		Getenv:      request.Getenv,
		CLILanguage: request.CLILanguage,
		LangSet:     request.LangSet,
	})
	if err != nil {
		return Result{}, err
	}
	seed := seedOptions{ProjectContext: true}
	seed.Profile = seedOwned
	seed.ProfileRequired = request.Answers.Profile != ""
	return deploy(request.Project, request.Snapshot, existing, manifest, resolved.State, resolved.Strategy, resolved.Bundles, resolved.Preset, false, false, seed, lockHeld)
}

func deploy(project, snapshotPath string, existing *state.State, manifest *state.Manifest, st state.State, strategy host.Strategy, bundles []string, preset string, prune, dryRun bool, seed seedOptions, lockHeld bool) (result Result, err error) {
	if err := ensureWritableVersion(existing, manifest); err != nil {
		return Result{}, err
	}
	if st.Architecture.Stance == "" {
		st.Architecture.Stance = "custom"
	}
	if _, err := spec.Resolve(st.SpecEngine, project); err != nil {
		return Result{}, err
	}
	normalizeLayoutDefaults(&st)
	layout, err := spec.ResolveLayout(st.Layout)
	if err != nil {
		return Result{}, err
	}
	st.Layout = layoutState(layout)

	snapshot, err := bundle.Load(snapshotPath)
	if err != nil {
		return Result{}, err
	}
	selection, err := bundle.Select(snapshot, bundle.Request{Bundles: bundles, Preset: preset})
	if err != nil {
		return Result{}, err
	}
	if !lockHeld {
		lock, err := projectlock.Acquire(project)
		if err != nil {
			return Result{}, err
		}
		defer func() { _ = lock.Release() }()
	}
	stacksForSeed := st.Stacks
	if len(stacksForSeed) == 0 && st.Profile != "" {
		stacksForSeed = state.Stacks{{ID: st.Profile, Profile: st.Profile, Paths: []string{"."}}}
	}
	seededProfiles, profileSeeds, err := seedStackProfiles(project, stacksForSeed, seed.Profile, selection.IDs)
	if err != nil {
		return Result{}, err
	}
	if seed.ProfileRequired {
		if err := requireStackProfiles(project, selection.Snapshot, stacksForSeed); err != nil {
			return Result{}, err
		}
	}
	movedContext := projectContextMove{}
	if !dryRun && existing != nil {
		movedContext, err = moveOwnedContext(project, existing.Layout.Docs, st.Layout.Docs)
		if err != nil {
			return Result{}, err
		}
		if movedContext.moved {
			defer func() {
				if err == nil {
					return
				}
				if rollbackErr := rollbackContextMove(project, movedContext); rollbackErr != nil {
					err = fmt.Errorf("%w; restoring the project context also failed: %v", err, rollbackErr)
				}
			}()
		}
	}
	if len(seededProfiles) > 0 {
		defer func() {
			if err != nil {
				for _, profile := range seededProfiles {
					_ = fsutil.RemoveProjectFile(project, profile.Path)
				}
			}
		}()
	}
	profileStatus := aggregateProfileStatus(profileSeeds)
	selection.Snapshot, err = resolvePlaceholders(project, selection.Snapshot, st)
	if err != nil {
		return Result{}, err
	}
	selection.Snapshot, err = relocateDocs(selection.Snapshot, st.Layout.Docs)
	if err != nil {
		return Result{}, err
	}
	settleStackPending(project, &st)
	owned, projectContext := ownedContent(project, selection.Snapshot, st.Layout.Docs, seed.ProjectContext || movedContext.moved)
	owned = append(owned, seededProfiles...)
	configNotes, err := integrateHostConfig(project, selection.Snapshot, strategy, selection.IDs, &owned)
	if err != nil {
		return Result{}, err
	}

	var artifacts []plan.Generated
	if strategy != nil {
		stackSpecs, err := hostStackSpecs(project, selection.Snapshot, st)
		if err != nil {
			return Result{}, err
		}
		artifacts, err = strategy.Artifacts(host.Input{
			Snapshot:       selection.Snapshot,
			Bundles:        selection.IDs,
			OptionalAgents: st.OptionalAgents,
			Stacks:         stackSpecs,
			Tools:          st.Tools.SlotValues(),
		})
		if err != nil {
			return Result{}, err
		}
	}
	artifacts = append(artifacts, plan.Generated{
		Path:   hooks.DispatcherPath,
		Bundle: selection.IDs[0],
		Origin: "core",
		Data:   hooks.Script(st.SpecEngine.Root),
		Mode:   0o755,
	})

	var previous host.Strategy
	if existing != nil && existing.Host.ID != "" {
		previous, err = host.Lookup(existing.Host.ID)
		if err != nil {
			return Result{}, err
		}
	}
	transition := host.Transition(previous, strategy)
	allowed := append([]string(nil), contentRoutes...)
	if docsRoot := strings.TrimSuffix(st.Layout.Docs, "/"); docsRoot != "" {
		allowed = append(allowed, docsRoot+"/harness", docsRoot+"/project-context.md")
	}
	allowed = append(allowed, transition.Allowed...)

	var existingManifest *state.Manifest
	if manifest != nil {
		copy := *manifest
		existingManifest = &copy
	}
	if manifest == nil {
		manifest = &state.Manifest{SchemaVersion: state.SchemaVersion}
	}
	planned, err := plan.Build(plan.Request{
		Snapshot:  selection.Snapshot,
		Manifest:  manifest,
		Reader:    fsutil.RootReader{Root: project},
		Modes:     fsutil.RootModes{Root: project},
		Generated: artifacts,
		Owned:     owned,
		Options: plan.Options{
			Prune:          prune,
			SpecEngineRoot: st.SpecEngine.Root,
			HostConfig:     transition.ConfigFiles,
		},
	})
	if err != nil {
		return Result{}, err
	}
	versions := bundleVersions(selection.Snapshot)
	planned.Manifest.BundleVersions = versions
	strandedContext := strandedProjectContext(planned.Manifest, st.Layout.Docs)
	skipManifestWrite := existingManifest != nil && manifestsMatch(existingManifest, planned.Manifest, EngineVersion)
	if dryRun {
		if err := apply.Validate(apply.Request{
			Root:       project,
			Plan:       planned,
			Allowed:    allowed,
			RemoveDirs: transition.LegacyDirs,
			Tracked:    manifestPaths(manifest),
		}); err != nil {
			return Result{}, err
		}
		return Result{
			State:           st,
			Pending:         st.Setup.Pending,
			Complete:        st.Setup.Complete,
			DryRun:          true,
			Report:          preview(planned),
			ProjectContext:  projectContext,
			StrandedContext: strandedContext,
			SeededProfile:   profileStatus,
			ProfileSeeds:    profileSeeds,
			ConfigNotes:     configNotes,
		}, nil
	}

	report, err := apply.Apply(apply.Request{
		Root:              project,
		Plan:              planned,
		Allowed:           allowed,
		RemoveDirs:        transition.LegacyDirs,
		Tracked:           manifestPaths(manifest),
		EngineVersion:     EngineVersion,
		GeneratedAt:       time.Now().UTC(),
		SkipManifestWrite: skipManifestWrite,
	})
	if err != nil {
		return Result{}, err
	}
	if !skipManifestWrite {
		// The manifest is written before the state. If a later step fails, restore
		// the previous manifest so seeded owned entries do not outlive the cleanup
		// of their files.
		defer func() {
			if err == nil {
				return
			}
			if restoreErr := restoreManifest(project, existingManifest); restoreErr != nil {
				err = fmt.Errorf("%w; restoring the manifest also failed: %v", err, restoreErr)
			}
		}()
	}

	hookReport, err := hooks.Install(project)
	if err != nil {
		return Result{}, err
	}

	st.SchemaVersion = state.SchemaVersion
	st.EngineVersion = EngineVersion
	st.Bundles = selection.IDs
	st.Content.BundleVersion = primaryVersion(selection.Snapshot)
	st.Content.BundleVersions = versions
	st.Hooks.Installed = hookReport.Active
	if st.MaxParallel == "" {
		st.MaxParallel = state.MaxParallelAuto
	}

	if err := fsutil.CheckNoSymlinks(project, ".atlas/state.json"); err != nil {
		return Result{}, err
	}
	statePath := filepath.Join(project, ".atlas", "state.json")
	if err := saveStateFile(statePath, &st); err != nil {
		return Result{}, err
	}

	return Result{
		State:           st,
		Pending:         st.Setup.Pending,
		Complete:        st.Setup.Complete,
		Report:          report,
		Hooks:           hookReport,
		ProjectContext:  projectContext,
		StrandedContext: strandedContext,
		SeededProfile:   profileStatus,
		ProfileSeeds:    profileSeeds,
		ConfigNotes:     configNotes,
	}, nil
}

// manifestPaths lists the paths recorded in a manifest so apply can delete an
// orphan that a legacy host route no longer authorizes.
func manifestPaths(manifest *state.Manifest) []string {
	if manifest == nil {
		return nil
	}
	paths := make([]string, 0, len(manifest.Files))
	for filePath := range manifest.Files {
		paths = append(paths, filePath)
	}
	return paths
}

func requireStackProfiles(project string, snapshot *content.Snapshot, stacks state.Stacks) error {
	for _, stack := range stacks {
		_, ok, err := loadProfile(project, snapshot, stack.Profile)
		if err != nil {
			return err
		}
		if ok {
			continue
		}
		path, pathErr := ProfilePath(stack.Profile)
		if pathErr != nil {
			return pathErr
		}
		return fmt.Errorf("commands: profile %q is missing: add %s or choose a profile detected from the project", stack.Profile, path)
	}
	return nil
}

func hostStackSpecs(project string, snapshot *content.Snapshot, st state.State) ([]host.Stack, error) {
	specs := make([]host.Stack, 0, len(st.Stacks))
	for _, stack := range st.Stacks {
		spec := host.Stack{
			ID: stack.ID, Profile: stack.Profile,
			Paths: append([]string(nil), stack.Paths...),
		}
		loaded, ok, err := loadProfile(project, snapshot, stack.Profile)
		if err != nil {
			return nil, err
		}
		if ok {
			spec.Commands = loaded.Commands
		}
		specs = append(specs, spec)
	}
	return specs, nil
}

func manifestsMatch(existing, desired *state.Manifest, engineVersion string) bool {
	if existing == nil || desired == nil {
		return false
	}
	if existing.SchemaVersion != desired.SchemaVersion || existing.EngineVersion != engineVersion {
		return false
	}
	if !reflect.DeepEqual(existing.Bundles, desired.Bundles) || len(existing.Files) != len(desired.Files) {
		return false
	}
	if !reflect.DeepEqual(existing.BundleVersions, desired.BundleVersions) {
		return false
	}
	for path, entry := range desired.Files {
		if existing.Files[path] != entry {
			return false
		}
	}
	return true
}

func preview(planned *plan.Plan) *apply.Report {
	report := &apply.Report{}
	for _, action := range planned.Actions {
		switch action.Kind {
		case plan.Create, plan.Update:
			report.Updated = append(report.Updated, action.Path)
		case plan.Keep:
			report.Conserved = append(report.Conserved, action.Path)
		case plan.Delete:
			report.Pruned = append(report.Pruned, action.Path)
		}
		if action.Divergent {
			report.Divergent = append(report.Divergent, action.Path)
			switch action.Layer {
			case state.LayerBase:
				report.DivergentBase = append(report.DivergentBase, action.Path)
			case state.LayerGenerated:
				report.DivergentGenerated = append(report.DivergentGenerated, action.Path)
			}
		}
	}
	report.Dropped = append(report.Dropped, planned.Dropped...)
	return report
}

type projectContextMove struct {
	oldPath    string
	newPath    string
	moved      bool
	createdNew bool
}

func moveOwnedContext(project, oldDocs, newDocs string) (projectContextMove, error) {
	oldRoot := strings.TrimSuffix(strings.TrimSpace(oldDocs), "/")
	newRoot := strings.TrimSuffix(strings.TrimSpace(newDocs), "/")
	if oldRoot == "" || newRoot == "" || oldRoot == newRoot {
		return projectContextMove{}, nil
	}
	move := projectContextMove{
		oldPath: oldRoot + "/project-context.md",
		newPath: newRoot + "/project-context.md",
	}
	oldAbsolute, err := fsutil.SafeJoin(project, move.oldPath)
	if err != nil {
		return projectContextMove{}, err
	}
	data, err := os.ReadFile(oldAbsolute)
	if errors.Is(err, os.ErrNotExist) {
		return projectContextMove{}, nil
	}
	if err != nil {
		return projectContextMove{}, err
	}
	newAbsolute, err := fsutil.SafeJoin(project, move.newPath)
	if err != nil {
		return projectContextMove{}, err
	}
	if existing, readErr := os.ReadFile(newAbsolute); readErr == nil {
		if string(existing) != string(data) {
			return projectContextMove{}, fmt.Errorf("commands: both %s and %s exist with different content; merge them before changing docs", move.oldPath, move.newPath)
		}
	} else if !errors.Is(readErr, os.ErrNotExist) {
		return projectContextMove{}, readErr
	} else {
		if err := fsutil.WriteProjectFile(project, move.newPath, data); err != nil {
			return projectContextMove{}, err
		}
		move.createdNew = true
	}
	if err := fsutil.RemoveProjectFile(project, move.oldPath); err != nil {
		if move.createdNew {
			_ = fsutil.RemoveProjectFile(project, move.newPath)
		}
		return projectContextMove{}, err
	}
	move.moved = true
	return move, nil
}

func strandedProjectContext(manifest *state.Manifest, docsRoot string) string {
	if manifest == nil {
		return ""
	}
	docsRoot = strings.TrimSuffix(strings.TrimSpace(docsRoot), "/")
	expected := ""
	if docsRoot != "" {
		expected = docsRoot + "/project-context.md"
	}
	var paths []string
	for path, entry := range manifest.Files {
		if entry.Layer != state.LayerOwned {
			continue
		}
		if path != "project-context.md" && !strings.HasSuffix(path, "/project-context.md") {
			continue
		}
		if path != expected {
			paths = append(paths, path)
		}
	}
	sort.Strings(paths)
	if len(paths) == 0 {
		return ""
	}
	return paths[0]
}

func rollbackContextMove(project string, move projectContextMove) error {
	if !move.moved {
		return nil
	}
	newAbsolute, err := fsutil.SafeJoin(project, move.newPath)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(newAbsolute)
	if err != nil {
		return err
	}
	oldAbsolute, err := fsutil.SafeJoin(project, move.oldPath)
	if err != nil {
		return err
	}
	if _, err := os.Stat(oldAbsolute); errors.Is(err, os.ErrNotExist) {
		if err := fsutil.WriteProjectFile(project, move.oldPath, data); err != nil {
			return err
		}
	}
	if move.createdNew {
		if err := fsutil.RemoveProjectFile(project, move.newPath); err != nil {
			return err
		}
	}
	return nil
}

func restoreManifest(project string, existing *state.Manifest) error {
	if existing == nil {
		return fsutil.RemoveProjectFile(project, ".atlas/manifest.json")
	}
	return state.SaveManifest(filepath.Join(project, ".atlas", "manifest.json"), existing)
}

func acquireProjectLock(project string) (*projectlock.Lock, error) {
	if project == "" {
		return nil, errors.New("commands: project root is required")
	}
	if _, err := os.Stat(filepath.Join(project, ".atlas")); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	return projectlock.Acquire(project)
}

func releaseProjectLock(lock *projectlock.Lock) {
	if lock != nil {
		_ = lock.Release()
	}
}

func loadExisting(project string) (*state.State, *state.Manifest, error) {
	statePath := filepath.Join(project, ".atlas", "state.json")
	existing, err := loadState(statePath)
	if err != nil {
		return nil, nil, err
	}

	manifestPath := filepath.Join(project, ".atlas", "manifest.json")
	manifest, err := loadManifest(manifestPath)
	if err != nil {
		return nil, nil, err
	}
	return existing, manifest, nil
}

func loadExistingAny(project string) (*state.State, *state.Manifest, error) {
	statePath := filepath.Join(project, ".atlas", "state.json")
	existing, err := loadStateAny(statePath)
	if err != nil {
		return nil, nil, err
	}

	manifestPath := filepath.Join(project, ".atlas", "manifest.json")
	manifest, err := loadManifestAny(manifestPath)
	if err != nil {
		return nil, nil, err
	}
	return existing, manifest, nil
}

func loadStateAny(path string) (*state.State, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return state.Load(path)
}

func loadState(path string) (*state.State, error) {
	loaded, err := loadStateAny(path)
	if err != nil {
		return nil, err
	}
	if loaded == nil {
		return nil, nil
	}
	if loaded.SchemaVersion != state.SchemaVersion {
		return nil, fmt.Errorf("commands: state schema %d requires atlasctl migrate", loaded.SchemaVersion)
	}
	return loaded, nil
}

func loadManifestAny(path string) (*state.Manifest, error) {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return state.LoadManifest(path)
}

func loadManifest(path string) (*state.Manifest, error) {
	loaded, err := loadManifestAny(path)
	if err != nil {
		return nil, err
	}
	if loaded == nil {
		return nil, nil
	}
	if loaded.SchemaVersion != state.SchemaVersion {
		return nil, fmt.Errorf("commands: manifest schema %d requires atlasctl migrate", loaded.SchemaVersion)
	}
	return loaded, nil
}

func primaryVersion(snapshot *content.Snapshot) string {
	bundles := snapshot.Bundles()
	if len(bundles) == 0 {
		return ""
	}
	return bundles[0].Version
}

// bundleVersions maps every active bundle to its version so multi-bundle
// selections keep all of them in state and manifest.
func bundleVersions(snapshot *content.Snapshot) map[string]string {
	bundles := snapshot.Bundles()
	versions := make(map[string]string, len(bundles))
	for _, bundle := range bundles {
		versions[bundle.ID] = bundle.Version
	}
	return versions
}

func layoutState(layout spec.Layout) state.Layout {
	result := state.Layout{Docs: layout.Docs}
	if layout.DecisionsDeclared {
		value := layout.Decisions
		result.Decisions = &value
	}
	if layout.SpecsDeclared {
		value := layout.Specs
		result.Specs = &value
	}
	if layout.ChangesDeclared {
		value := layout.Changes
		result.Changes = &value
	}
	return result
}

// normalizeLayoutDefaults fills the specification-engine paths implied by the
// declared engine when the state predates them. A state without a spec engine
// never keeps a specs route; an openspec state derives specs and changes under
// its declared root. It never writes directories.
func normalizeLayoutDefaults(st *state.State) {
	switch st.SpecEngine.ID {
	case "none":
		st.Layout.Specs = nil
		if blankPath(st.Layout.Changes) {
			value := "changes"
			st.Layout.Changes = &value
		}
	case "openspec":
		root := strings.TrimSuffix(strings.TrimSpace(st.SpecEngine.Root), "/")
		if root == "" {
			return
		}
		if blankPath(st.Layout.Specs) {
			value := root + "/specs"
			st.Layout.Specs = &value
		}
		if blankPath(st.Layout.Changes) {
			value := root + "/changes"
			st.Layout.Changes = &value
		}
	}
}

func blankPath(value *string) bool {
	return value == nil || strings.TrimSpace(*value) == ""
}
