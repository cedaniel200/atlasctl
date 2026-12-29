package cli

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/classify"
	"github.com/cedaniel200/atlasctl/internal/commands"
	"github.com/cedaniel200/atlasctl/internal/hooks"
	"github.com/cedaniel200/atlasctl/internal/i18n"
	"github.com/cedaniel200/atlasctl/internal/projectlock"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func runCheck(options options, env Env, catalog i18n.Catalog) int {
	snapshot, usageErr := parseCheckArgs(options.args)
	if usageErr != nil {
		return reportUsageError(catalog, env.Stderr, usageErr)
	}

	report, err := commands.Check(commands.CheckRequest{Project: env.Project, Snapshot: snapshot, Getenv: env.Getenv})
	if err != nil {
		if errors.Is(err, commands.ErrNotConfigured) {
			fmt.Fprintln(env.Stderr, catalog.T(MsgCheckNotConfigured, nil))
			return ExitUsage
		}
		fmt.Fprintln(env.Stderr, catalog.T(MsgCheckFailed, map[string]string{"error": err.Error()}))
		return ExitError
	}

	if report.NotConfigured {
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckTitle, nil))
		if report.Lock.Exists {
			fmt.Fprintln(env.Stdout, lockLine(catalog, report.Lock))
		}
		fmt.Fprintln(env.Stderr, catalog.T(MsgCheckNotConfigured, nil))
		return ExitUsage
	}
	if report.MigrationRequired {
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckTitle, nil))
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckMigrationRequired, nil))
		return ExitFindings
	}

	fmt.Fprintln(env.Stdout, catalog.T(MsgCheckTitle, nil))
	for _, item := range report.Setup {
		fmt.Fprintln(env.Stdout, setupLine(catalog, item))
	}
	if len(report.Stacks) > 0 {
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckStacksTitle, nil))
		for _, stack := range report.Stacks {
			fmt.Fprintln(env.Stdout, stackLine(catalog, stack))
		}
	}
	if report.Lock.Exists {
		fmt.Fprintln(env.Stdout, lockLine(catalog, report.Lock))
	}
	if report.VersionError != "" {
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckVersionError, map[string]string{"error": report.VersionError}))
	}
	if report.OverrideError != "" {
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckOverrideError, map[string]string{"error": report.OverrideError}))
	}
	for _, override := range report.Overrides {
		if override.Stale {
			fmt.Fprintln(env.Stdout, catalog.T(MsgCheckOverrideStale, map[string]string{
				"path": override.Path, "recorded": override.BaseSHA, "current": override.CurrentBaseSHA,
			}))
		} else if override.Detail != "" {
			fmt.Fprintln(env.Stdout, catalog.T(MsgCheckOverrideUnknown, map[string]string{
				"path": override.Path, "detail": override.Detail,
			}))
		}
	}
	if report.Manifest == nil {
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckManifestMissing, nil))
	} else {
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckManifest, map[string]string{
			"files": strconv.Itoa(len(report.Manifest.Files)),
		}))
	}
	for _, file := range report.Files {
		fmt.Fprintln(env.Stdout, fileLine(catalog, file))
	}
	fmt.Fprintln(env.Stdout, dispatcherLine(catalog, report.Dispatcher))
	fmt.Fprintln(env.Stdout, hooksLine(catalog, report.Hooks))
	fmt.Fprintln(env.Stdout, specLine(catalog, report.Spec))
	if report.Spec.CLIApplicable && !report.Spec.CLIFound {
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckSpecCLIMissing, nil))
	}
	fmt.Fprintln(env.Stdout, layoutLine(catalog, report.Layout.Docs, report.Layout.Decisions))
	if report.ContextMissing != "" {
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckContextMissing, map[string]string{"path": report.ContextMissing}))
	}
	if report.StrandedContext != "" {
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckContextStranded, map[string]string{"path": report.StrandedContext}))
	}

	if report.Recommendations == 0 {
		fmt.Fprintln(env.Stdout, catalog.T(MsgCheckSummaryOK, nil))
		return ExitOK
	}
	fmt.Fprintln(env.Stdout, catalog.T(MsgCheckSummaryFindings, map[string]string{
		"count": strconv.Itoa(report.Recommendations),
	}))
	return ExitFindings
}

func parseCheckArgs(args []string) (string, *usageError) {
	var snapshot string
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case matchesFlag(arg, "--snapshot"):
			value, next, err := flagValue(args, index, "--snapshot")
			if err != nil {
				return "", err
			}
			snapshot, index = value, next
		default:
			return "", &usageError{id: MsgUnknownFlag, args: map[string]string{"flag": arg}}
		}
	}
	return snapshot, nil
}

func lockLine(catalog i18n.Catalog, lock projectlock.Status) string {
	state := MsgCheckLockActive
	if lock.Stale {
		state = MsgCheckLockStale
	}
	started := "unknown"
	if !lock.StartedAt.IsZero() {
		started = lock.StartedAt.Format("2006-01-02T15:04:05Z")
	}
	pid := "unknown"
	if lock.PID != 0 {
		pid = strconv.Itoa(lock.PID)
	}
	return catalog.T(MsgCheckLock, map[string]string{
		"path": lock.Path, "pid": pid, "started": started, "state": catalog.T(state, nil),
	})
}

func stackLine(catalog i18n.Catalog, stack commands.StackStatus) string {
	status := MsgCheckStackFound
	if !stack.ProfileFound {
		status = MsgCheckStackMissing
	}
	paths := strings.Join(stack.Paths, ", ")
	if paths == "" {
		paths = "."
	}
	return catalog.T(MsgCheckStack, map[string]string{
		"id": stack.ID, "profile": stack.Profile,
		"status": catalog.T(status, nil), "paths": paths,
	})
}

func setupLine(catalog i18n.Catalog, item commands.SetupStatus) string {
	value := item.Value
	if value == "" {
		value = catalog.T(MsgCheckNone, nil)
	}
	status := MsgCheckStateSet
	switch {
	case item.Pending:
		status = MsgCheckStatePending
	case item.ID == commands.SetupProfile:
		if item.Value == "" {
			status = MsgCheckStateNotDetected
		} else {
			status = MsgCheckStateDetected
		}
	case item.Value == "":
		status = MsgCheckStateAbsent
	}
	return catalog.T(MsgCheckSetupItem, map[string]string{
		"id": item.ID, "value": value, "status": catalog.T(status, nil),
	})
}

func fileLine(catalog i18n.Catalog, file commands.FileStatus) string {
	status := MsgCheckFileGeneratedModified
	switch {
	case file.Layer == state.LayerBase && file.Status == classify.StatusModified:
		status = MsgCheckFileBaseModified
	case file.Layer == state.LayerBase && file.Status == classify.StatusAbsent:
		status = MsgCheckFileBaseMissing
	case file.Status == classify.StatusAbsent:
		status = MsgCheckFileGeneratedMissing
	}
	return catalog.T(MsgCheckFile, map[string]string{
		"path": file.Path, "layer": string(file.Layer), "status": catalog.T(status, nil),
	})
}

func dispatcherLine(catalog i18n.Catalog, dispatcher *commands.FileStatus) string {
	switch {
	case dispatcher == nil:
		return catalog.T(MsgCheckDispatcherMissing, nil)
	case !dispatcher.Tracked:
		return catalog.T(MsgCheckDispatcherUntracked, nil)
	case dispatcher.Status == classify.StatusAbsent:
		return catalog.T(MsgCheckDispatcherMissing, nil)
	case dispatcher.Status == classify.StatusModified:
		return catalog.T(MsgCheckDispatcherModified, nil)
	case !dispatcher.Executable:
		return catalog.T(MsgCheckDispatcherPermission, nil)
	default:
		return catalog.T(MsgCheckDispatcherOK, nil)
	}
}

func hooksLine(catalog i18n.Catalog, status hooks.Report) string {
	yes := catalog.T(MsgCheckYes, nil)
	no := catalog.T(MsgCheckNo, nil)
	switch {
	case !status.Repository:
		return catalog.T(MsgCheckHooksNoRepo, nil)
	case status.PathState == hooks.PathForeign:
		return catalog.T(MsgCheckHooksForeign, map[string]string{"path": status.HooksPath})
	case status.Active && status.GuardsDir:
		return catalog.T(MsgCheckHooksActive, map[string]string{
			"guards": strconv.Itoa(len(status.Guards)),
		})
	default:
		dispatcher, guards := no, no
		if status.Dispatcher {
			dispatcher = yes
		}
		if status.GuardsDir {
			guards = yes
		}
		return catalog.T(MsgCheckHooksInactive, map[string]string{
			"path": string(status.PathState), "dispatcher": dispatcher, "guards": guards,
		})
	}
}

func specLine(catalog i18n.Catalog, spec commands.SpecStatus) string {
	switch {
	case spec.ID == "none":
		return catalog.T(MsgCheckSpecNone, nil)
	case spec.Root == "":
		return catalog.T(MsgCheckSpecID, map[string]string{"id": spec.ID})
	default:
		return catalog.T(MsgCheckSpec, map[string]string{"id": spec.ID, "root": spec.Root})
	}
}

func layoutLine(catalog i18n.Catalog, docs, decisions string) string {
	if docs == "" {
		docs = catalog.T(MsgCheckNone, nil)
	}
	if decisions == "" {
		decisions = catalog.T(MsgCheckNone, nil)
	}
	return catalog.T(MsgCheckLayout, map[string]string{"docs": docs, "decisions": decisions})
}

func joinedOrNone(catalog i18n.Catalog, values []string) string {
	if len(values) == 0 {
		return catalog.T(MsgCheckNone, nil)
	}
	return strings.Join(values, ", ")
}
