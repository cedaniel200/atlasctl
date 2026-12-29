package commands

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/bundle"
	"github.com/cedaniel200/atlasctl/internal/classify"
	"github.com/cedaniel200/atlasctl/internal/fsutil"
	"github.com/cedaniel200/atlasctl/internal/hooks"
	"github.com/cedaniel200/atlasctl/internal/host"
	"github.com/cedaniel200/atlasctl/internal/projectlock"
	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/spec"
	"github.com/cedaniel200/atlasctl/internal/state"
)

// SetupProfile is the profile identifier reported by check. It is
// not a setup question: an absent profile is information, never a failure.
const SetupProfile = "profile"

// CheckRequest is the input of a read-only project inspection.
type CheckRequest struct {
	Project  string
	Snapshot string
	Getenv   func(string) string
}

// SetupStatus is one setup identifier, its resolved value and whether it is
// still pending.
type SetupStatus struct {
	ID      string
	Value   string
	Pending bool
}

// StackStatus is one declared stack and whether its profile file exists.
type StackStatus struct {
	ID           string
	Profile      string
	Paths        []string
	ProfileFound bool
}

// OverrideStatus reports whether an override was written on an older base.
type OverrideStatus struct {
	Path           string
	BaseSHA        string
	CurrentBaseSHA string
	Stale          bool
	Detail         string
}

// FileStatus is a file that needs attention: a base or generated file that is
// absent or changed on disk.
type FileStatus struct {
	Path       string
	Layer      state.Layer
	Status     classify.Status
	Tracked    bool
	Executable bool
}

// SpecStatus reports the resolved specification adapter and, when the adapter
// delegates to an external CLI, whether that CLI is on the declared PATH.
type SpecStatus struct {
	ID            string
	Root          string
	CLIApplicable bool
	CLIPath       string
	CLIFound      bool
}

// CheckReport is the read-only inspection of an adopted project.
type CheckReport struct {
	State             *state.State
	Manifest          *state.Manifest
	MigrationRequired bool
	Setup             []SetupStatus
	Stacks            []StackStatus
	Overrides         []OverrideStatus
	OverrideError     string
	VersionError      string
	ContextMissing    string
	StrandedContext   string
	Files             []FileStatus
	Lock              projectlock.Status
	NotConfigured     bool
	Dispatcher        *FileStatus
	Hooks             hooks.Report
	HooksRecommended  bool
	Spec              SpecStatus
	Layout            spec.Layout
	Recommendations   int
}

// Check inspects an adopted project without writing anything. Pending setup is
// a state, not an error; an unreadable state, manifest or invalid declaration
// is an error.
func Check(request CheckRequest) (CheckReport, error) {
	if request.Project == "" {
		return CheckReport{}, errors.New("commands: project root is required")
	}
	lock, err := projectlock.Inspect(request.Project)
	if err != nil {
		return CheckReport{}, err
	}
	existing, manifest, err := loadExistingAny(request.Project)
	if err != nil || existing == nil {
		if lock.Exists {
			return CheckReport{Lock: lock, NotConfigured: true}, nil
		}
		if err != nil {
			return CheckReport{}, err
		}
		return CheckReport{}, ErrNotConfigured
	}

	report := CheckReport{State: existing, Manifest: manifest, Lock: lock}
	if err := ensureWritableVersion(existing, manifest); err != nil {
		report.VersionError = err.Error()
		report.Recommendations++
	}
	if needsMigration(existing, manifest) {
		report.MigrationRequired = true
		report.Setup = setupStatuses(request.Project, existing)
		report.Stacks = stackStatuses(request.Project, existing)
		report.Recommendations = 1
		return report, nil
	}
	report.Setup = setupStatuses(request.Project, existing)
	report.Stacks = stackStatuses(request.Project, existing)
	report.Overrides, report.OverrideError = overrideStatuses(request, existing, manifest)
	for _, item := range report.Setup {
		if item.Pending {
			report.Recommendations++
		}
	}
	for _, stack := range report.Stacks {
		if !stack.ProfileFound {
			report.Recommendations++
		}
	}
	for _, override := range report.Overrides {
		if override.Stale {
			report.Recommendations++
		}
	}
	if report.Lock.Exists && report.Lock.Stale {
		report.Recommendations++
	}

	report.Hooks, err = hooks.Status(request.Project)
	if err != nil {
		return CheckReport{}, err
	}

	if manifest == nil {
		report.Recommendations++
	} else {
		classified, err := classify.Classify(manifest, fsutil.RootReader{Root: request.Project})
		if err != nil {
			return CheckReport{}, err
		}
		var dispatcherContent *classify.File
		for _, file := range classified.Files() {
			if file.Path == hooks.DispatcherPath {
				copy := file
				dispatcherContent = &copy
				continue
			}
			if file.Layer != state.LayerBase && file.Layer != state.LayerGenerated {
				continue
			}
			if file.Status == classify.StatusIntact {
				continue
			}
			report.Files = append(report.Files, FileStatus{
				Path: file.Path, Layer: file.Layer, Status: file.Status, Tracked: true,
			})
			report.Recommendations++
		}
		report.Dispatcher = dispatcherStatus(request.Project, dispatcherContent)
	}
	if report.Dispatcher == nil {
		report.Dispatcher = dispatcherStatus(request.Project, nil)
	}
	if !report.Dispatcher.Tracked || report.Dispatcher.Status != classify.StatusIntact || !report.Dispatcher.Executable {
		report.Recommendations++
	}

	if report.Hooks.Repository && (report.Hooks.PathState != hooks.PathHarness || !report.Hooks.GuardsDir) {
		report.HooksRecommended = true
		report.Recommendations++
	}

	adapter, err := spec.Resolve(existing.SpecEngine, request.Project)
	if err != nil {
		return CheckReport{}, err
	}
	report.Spec = inspectSpecAdapter(adapter, request.Getenv)
	if report.Spec.CLIApplicable && !report.Spec.CLIFound {
		report.Recommendations++
	}
	layout, err := spec.ResolveLayout(existing.Layout)
	if err != nil {
		return CheckReport{}, err
	}
	report.Layout = layout
	report.ContextMissing = missingProjectContext(request.Project, layout.Docs)
	if report.ContextMissing != "" {
		report.Recommendations++
	}
	report.StrandedContext = strandedProjectContext(manifest, layout.Docs)
	if report.StrandedContext != "" {
		report.Recommendations++
	}
	return report, nil
}

func overrideStatuses(request CheckRequest, existing *state.State, manifest *state.Manifest) ([]OverrideStatus, string) {
	if manifest == nil {
		return nil, ""
	}
	hasOverrides := false
	for _, entry := range manifest.Files {
		if entry.Layer == state.LayerOverrides {
			hasOverrides = true
			break
		}
	}
	if !hasOverrides {
		return nil, ""
	}
	bundles := existing.Bundles
	if len(bundles) == 0 {
		bundles = []string{setup.DefaultBundle}
	}
	snapshot, err := bundle.Load(request.Snapshot)
	if err != nil {
		return nil, err.Error()
	}
	selection, err := bundle.Select(snapshot, bundle.Request{Bundles: bundles})
	if err != nil {
		return nil, err.Error()
	}
	// apply resolves placeholders and relocates documentation before hashing the
	// base it writes. The stale check must compare against the same resolved base
	// or every override recorded by apply looks stale.
	selection.Snapshot, err = resolvePlaceholders(request.Project, selection.Snapshot, *existing)
	if err != nil {
		return nil, err.Error()
	}
	selection.Snapshot, err = relocateDocs(selection.Snapshot, existing.Layout.Docs)
	if err != nil {
		return nil, err.Error()
	}
	var overrides []OverrideStatus
	for path, entry := range manifest.Files {
		if entry.Layer != state.LayerOverrides {
			continue
		}
		status := OverrideStatus{Path: path, BaseSHA: entry.SHA256}
		file, ok := selection.Snapshot.Read(entry.Bundle, path)
		if !ok {
			for _, current := range selection.Snapshot.Bundles() {
				if candidate, exists := selection.Snapshot.Read(current.ID, path); exists {
					file, ok = candidate, true
					break
				}
			}
		}
		if !ok {
			status.Detail = "base is no longer published"
			overrides = append(overrides, status)
			continue
		}
		status.CurrentBaseSHA = file.SHA256
		status.Stale = file.SHA256 != entry.SHA256
		overrides = append(overrides, status)
	}
	sort.Slice(overrides, func(i, j int) bool { return overrides[i].Path < overrides[j].Path })
	return overrides, ""
}

func missingProjectContext(project, docsRoot string) string {
	docsRoot = strings.TrimSuffix(strings.TrimSpace(docsRoot), "/")
	if docsRoot == "" {
		return ""
	}
	agents, err := os.ReadFile(filepath.Join(project, "AGENTS.md"))
	if err != nil || !strings.Contains(string(agents), "project-context.md") {
		return ""
	}
	target := docsRoot + "/project-context.md"
	if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(target))); errors.Is(err, fs.ErrNotExist) {
		return target
	}
	return ""
}

func needsMigration(existing *state.State, manifest *state.Manifest) bool {
	if existing != nil && existing.SchemaVersion != state.SchemaVersion {
		return true
	}
	return manifest != nil && manifest.SchemaVersion != state.SchemaVersion
}

func stackStatuses(project string, existing *state.State) []StackStatus {
	statuses := make([]StackStatus, 0, len(existing.Stacks))
	for _, stack := range existing.Stacks {
		statuses = append(statuses, StackStatus{
			ID: stack.ID, Profile: stack.Profile,
			Paths:        append([]string(nil), stack.Paths...),
			ProfileFound: ProfileExists(project, stack.Profile),
		})
	}
	return statuses
}

func setupStatuses(project string, existing *state.State) []SetupStatus {
	pending := make(map[string]bool, len(existing.Setup.Pending))
	for _, id := range existing.Setup.Pending {
		pending[id] = true
	}
	decisions := ""
	if existing.Layout.Decisions != nil {
		decisions = *existing.Layout.Decisions
	}
	return []SetupStatus{
		{ID: setup.PendingHost, Value: existing.Host.ID, Pending: pending[setup.PendingHost]},
		{ID: setup.PendingStack, Value: stackValue(project, existing), Pending: pending[setup.PendingStack]},
		{ID: setup.PendingLanguage, Value: existing.Language.User, Pending: pending[setup.PendingLanguage]},
		{ID: setup.PendingDocs, Value: existing.Layout.Docs, Pending: pending[setup.PendingDocs]},
		{ID: setup.PendingDecisions, Value: decisions, Pending: pending[setup.PendingDecisions]},
		{ID: setup.PendingBundles, Value: joinValues(existing.Bundles), Pending: pending[setup.PendingBundles]},
		{ID: setup.PendingName, Value: existing.Name, Pending: pending[setup.PendingName]},
		{ID: setup.PendingDescription, Value: existing.Description, Pending: pending[setup.PendingDescription]},
		{ID: setup.PendingDomain, Value: existing.Domain, Pending: pending[setup.PendingDomain]},
		{ID: setup.PendingPackage, Value: existing.BasePackage, Pending: pending[setup.PendingPackage]},
		{ID: SetupProfile, Value: existing.Profile},
	}
}

func dispatcherStatus(project string, content *classify.File) *FileStatus {
	status := &FileStatus{Path: hooks.DispatcherPath, Layer: state.LayerGenerated}
	info, err := os.Stat(filepath.Join(project, filepath.FromSlash(hooks.DispatcherPath)))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		status.Status = classify.StatusAbsent
	case err != nil:
		status.Status = classify.StatusModified
	default:
		status.Executable = info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0
	}
	if content != nil {
		status.Tracked = true
		status.Status = content.Status
	}
	return status
}

func joinValues(values []string) string {
	result := ""
	for _, value := range values {
		if value == "" {
			continue
		}
		if result != "" {
			result += ", "
		}
		result += value
	}
	return result
}

// DoctorRequest is the input of a diagnostic report.
type DoctorRequest struct {
	Project  string
	Snapshot string
	Getenv   func(string) string
}

// HostEvidence is one host's detection signals and evidence paths.
type HostEvidence struct {
	ID           string
	Verification host.Verification
	Signals      []string
	Paths        []string
}

// DoctorReport is the read-only diagnostic of an adopted project.
type DoctorReport struct {
	State                  *state.State
	Manifest               *state.Manifest
	Host                   state.Host
	Resolution             host.Resolution
	ResolutionVerification host.Verification
	Hosts                  []HostEvidence
	Hooks                  hooks.Report
	Spec                   SpecStatus
	Layout                 spec.Layout
	LayoutError            string
	Setup                  state.Setup
	Profile                string
	Stacks                 []StackStatus
	Drift                  []string
	Overrides              []OverrideStatus
	OverrideError          string
	VersionError           string
	BundleVersion          string
	BundleVersions         map[string]string
	MigrationRequired      bool
	ContextMissing         string
	NotConfigured          bool
	Lock                   projectlock.Status
	NextAction             string
}

// Doctor inspects the host, hooks, specification adapter, layout and versions
// without writing. A declaration that cannot be resolved is reported in the
// report instead of stopping the diagnosis.
func Doctor(request DoctorRequest) (DoctorReport, error) {
	if request.Project == "" {
		return DoctorReport{}, errors.New("commands: project root is required")
	}
	lock, err := projectlock.Inspect(request.Project)
	if err != nil {
		return DoctorReport{}, err
	}
	existing, manifest, err := loadExistingAny(request.Project)
	if err != nil || existing == nil {
		if lock.Exists {
			return DoctorReport{Lock: lock, NotConfigured: true}, nil
		}
		if err != nil {
			return DoctorReport{}, err
		}
		return DoctorReport{}, ErrNotConfigured
	}

	report := DoctorReport{
		State:          existing,
		Manifest:       manifest,
		Host:           existing.Host,
		Setup:          existing.Setup,
		Profile:        existing.Profile,
		Stacks:         stackStatuses(request.Project, existing),
		BundleVersion:  existing.Content.BundleVersion,
		BundleVersions: existing.Content.BundleVersions,
		Lock:           lock,
	}
	if needsMigration(existing, manifest) {
		report.MigrationRequired = true
		report.NextAction = "migrate"
		return report, nil
	}
	if err := ensureWritableVersion(existing, manifest); err != nil {
		report.VersionError = err.Error()
	}
	report.Overrides, report.OverrideError = overrideStatuses(CheckRequest{
		Project:  request.Project,
		Snapshot: request.Snapshot,
	}, existing, manifest)
	if manifest != nil {
		classified, err := classify.Classify(manifest, fsutil.RootReader{Root: request.Project})
		if err != nil {
			return DoctorReport{}, err
		}
		for _, file := range classified.Files() {
			if file.Path == hooks.DispatcherPath {
				continue
			}
			if file.Layer != state.LayerBase && file.Layer != state.LayerGenerated {
				continue
			}
			if file.Status == classify.StatusIntact {
				continue
			}
			report.Drift = append(report.Drift, file.Path)
		}
		sort.Strings(report.Drift)
	}

	resolution, err := host.Resolve(request.Project, "", request.Getenv)
	if err != nil {
		return DoctorReport{}, err
	}
	report.Resolution = resolution
	for _, strategy := range host.All() {
		evidence, _ := strategy.Detect(request.Project, request.Getenv)
		report.Hosts = append(report.Hosts, HostEvidence{
			ID:           strategy.ID(),
			Verification: strategy.Verification(),
			Signals:      evidence.Signals,
			Paths:        evidence.Paths,
		})
		if strategy.ID() == resolution.Host {
			report.ResolutionVerification = strategy.Verification()
		}
	}

	report.Hooks, err = hooks.Status(request.Project)
	if err != nil {
		return DoctorReport{}, err
	}

	adapter, err := spec.Resolve(existing.SpecEngine, request.Project)
	if err != nil {
		return DoctorReport{}, err
	}
	report.Spec = inspectSpecAdapter(adapter, request.Getenv)

	layout, err := spec.ResolveLayout(existing.Layout)
	if err != nil {
		report.LayoutError = err.Error()
	} else {
		report.Layout = layout
	}
	report.ContextMissing = missingProjectContext(request.Project, report.Layout.Docs)
	report.NextAction = nextAction(report)
	return report, nil
}

func missingStackProfile(stacks []StackStatus) bool {
	for _, stack := range stacks {
		if !stack.ProfileFound {
			return true
		}
	}
	return false
}

// inspectSpecAdapter reports the adapter and probes its external CLI through
// the injected environment so tests never depend on the host PATH.
func inspectSpecAdapter(adapter spec.Adapter, getenv func(string) string) SpecStatus {
	status := SpecStatus{ID: adapter.ID(), Root: adapter.Root()}
	if binary := spec.Binary(adapter); binary != "" {
		status.CLIApplicable = true
		if path, found := spec.FindOnPath(binary, getenv); found {
			status.CLIPath = path
			status.CLIFound = true
		}
	}
	return status
}

// nextAction recommends the next command without changing anything. A foreign
// hooks path needs a human decision, not an automatic application; a missing
// external CLI is reported as an action to install it on PATH.
func nextAction(report DoctorReport) string {
	switch {
	case report.VersionError != "":
		return "review"
	case report.LayoutError != "":
		return "review"
	case report.Hooks.Repository && report.Hooks.PathState == hooks.PathForeign:
		return "review"
	case report.Lock.Exists && report.Lock.Stale:
		return "review"
	case hasStaleOverride(report.Overrides):
		return "review"
	case report.Spec.CLIApplicable && !report.Spec.CLIFound:
		return "install-spec-cli"
	case report.ContextMissing != "":
		return "apply"
	case len(report.Drift) > 0:
		return "apply"
	case !report.Setup.Complete:
		return "configure"
	case missingStackProfile(report.Stacks):
		return "configure"
	case report.Manifest == nil:
		return "apply"
	case report.Hooks.Repository && (!report.Hooks.Dispatcher || !report.Hooks.GuardsDir || report.Hooks.PathState != hooks.PathHarness):
		return "apply"
	default:
		return "none"
	}
}

func hasStaleOverride(overrides []OverrideStatus) bool {
	for _, override := range overrides {
		if override.Stale {
			return true
		}
	}
	return false
}
