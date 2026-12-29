package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/commands"
	"github.com/cedaniel200/atlasctl/internal/i18n"
	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

func runSetup(options options, env Env, catalog i18n.Catalog) int {
	answers, snapshot, usageErr := parseSetupArgs(options.args)
	if usageErr != nil {
		return reportUsageError(catalog, env.Stderr, usageErr)
	}

	interactive := env.Interactive && env.Stdin != nil
	var prompter setup.Prompter
	if interactive {
		prompter = setup.NewTerminal(env.Stdin, env.Stdout)
	}
	language := i18n.Resolve(options.lang, env.Getenv)

	request := commands.Request{
		Project:     env.Project,
		Answers:     answers,
		Snapshot:    snapshot,
		Interactive: interactive,
		Prompter:    prompter,
		Getenv:      env.Getenv,
		Catalog:     catalog,
		CLILanguage: string(language),
		LangSet:     options.lang != "",
	}

	var result commands.Result
	var err error
	switch options.command {
	case "create":
		result, err = commands.Create(request)
	case "adopt":
		result, err = commands.Adopt(request)
	case "configure":
		result, err = commands.Configure(request)
	}
	if err != nil {
		fmt.Fprintln(env.Stderr, catalog.T(MsgSetupFailed, map[string]string{"error": err.Error()}))
		return ExitError
	}
	if result.AlreadyAdopted {
		fmt.Fprintln(env.Stdout, catalog.T(MsgSetupAlreadyAdopted, nil))
		return ExitOK
	}
	switch options.command {
	case "create":
		fmt.Fprintln(env.Stdout, catalog.T(MsgSetupCreated, nil))
	case "adopt":
		fmt.Fprintln(env.Stdout, catalog.T(MsgSetupAdopted, nil))
	case "configure":
		fmt.Fprintln(env.Stdout, catalog.T(MsgSetupConfigured, nil))
	}
	if docs := strings.TrimSuffix(result.State.Layout.Docs, "/"); docs != "" && result.ProjectContext != "" {
		path := docs + "/project-context.md"
		switch result.ProjectContext {
		case "created":
			fmt.Fprintln(env.Stdout, catalog.T(MsgSetupProjectContextCreated, map[string]string{"path": path}))
		case "preserved":
			fmt.Fprintln(env.Stdout, catalog.T(MsgSetupProjectContextPreserved, map[string]string{"path": path}))
		}
	}
	if result.StrandedContext != "" {
		fmt.Fprintln(env.Stdout, catalog.T(MsgSetupContextStranded, map[string]string{"path": result.StrandedContext}))
	}
	for _, seed := range result.ProfileSeeds {
		switch seed.Status {
		case "created":
			fmt.Fprintln(env.Stdout, catalog.T(MsgSetupProfileCreated, map[string]string{"path": seed.Path}))
		case "preserved":
			fmt.Fprintln(env.Stdout, catalog.T(MsgSetupProfilePreserved, map[string]string{"path": seed.Path}))
		}
	}
	if len(result.ProfileSeeds) == 0 && result.SeededProfile != "" {
		if path, err := commands.ProfilePath(result.State.Profile); err == nil {
			switch result.SeededProfile {
			case "created":
				fmt.Fprintln(env.Stdout, catalog.T(MsgSetupProfileCreated, map[string]string{"path": path}))
			case "preserved":
				fmt.Fprintln(env.Stdout, catalog.T(MsgSetupProfilePreserved, map[string]string{"path": path}))
			}
		}
	}
	printConfigNotes(catalog, env, result.ConfigNotes)
	if result.Report != nil {
		fmt.Fprintln(env.Stdout, catalog.T(MsgSetupReport, map[string]string{
			"updated":   strconv.Itoa(len(result.Report.Updated)),
			"conserved": strconv.Itoa(len(result.Report.Conserved)),
			"divergent": strconv.Itoa(len(result.Report.Divergent)),
			"pruned":    strconv.Itoa(len(result.Report.Pruned)),
		}))
		if len(result.Report.Divergent) > 0 {
			fmt.Fprintln(env.Stdout, catalog.T(MsgApplyDivergentPaths, map[string]string{"paths": strings.Join(result.Report.Divergent, ", ")}))
			printDivergentAdvice(catalog, env, result.Report)
		}
		if len(result.Report.Dropped) > 0 {
			fmt.Fprintln(env.Stdout, catalog.T(MsgApplyDropped, map[string]string{"paths": strings.Join(result.Report.Dropped, ", ")}))
		}
	}
	if len(result.Pending) > 0 {
		fmt.Fprintln(env.Stdout, catalog.T(MsgSetupPending, map[string]string{"pending": strings.Join(result.Pending, ", ")}))
	} else {
		fmt.Fprintln(env.Stdout, catalog.T(MsgSetupComplete, nil))
	}
	return ExitOK
}

// parseSetupArgs parses the flag equivalents of the interview.
func parseSetupArgs(args []string) (setup.Answers, string, *usageError) {
	var answers setup.Answers
	var snapshot string

	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--no-docs":
			answers.NoDocs = true
		case arg == "--no-decisions":
			answers.NoDecisions = true
		case matchesFlag(arg, "--name"):
			value, next, err := flagValue(args, index, "--name")
			if err != nil {
				return answers, snapshot, err
			}
			answers.Name, index = value, next
		case matchesFlag(arg, "--description"):
			value, next, err := flagValue(args, index, "--description")
			if err != nil {
				return answers, snapshot, err
			}
			answers.Description, index = value, next
		case matchesFlag(arg, "--domain"):
			value, next, err := flagValue(args, index, "--domain")
			if err != nil {
				return answers, snapshot, err
			}
			answers.Domain, index = value, next
		case matchesFlag(arg, "--package"):
			value, next, err := flagValue(args, index, "--package")
			if err != nil {
				return answers, snapshot, err
			}
			answers.BasePackage, index = value, next
		case matchesFlag(arg, "--host"):
			value, next, err := flagValue(args, index, "--host")
			if err != nil {
				return answers, snapshot, err
			}
			answers.Host, index = value, next
		case matchesFlag(arg, "--docs"):
			value, next, err := flagValue(args, index, "--docs")
			if err != nil {
				return answers, snapshot, err
			}
			answers.Docs, index = value, next
		case matchesFlag(arg, "--decisions"):
			value, next, err := flagValue(args, index, "--decisions")
			if err != nil {
				return answers, snapshot, err
			}
			answers.Decisions, index = value, next
		case matchesFlag(arg, "--specs"):
			value, next, err := flagValue(args, index, "--specs")
			if err != nil {
				return answers, snapshot, err
			}
			answers.Specs, index = value, next
		case matchesFlag(arg, "--changes"):
			value, next, err := flagValue(args, index, "--changes")
			if err != nil {
				return answers, snapshot, err
			}
			answers.Changes, index = value, next
		case matchesFlag(arg, "--bundle"):
			value, next, err := flagValue(args, index, "--bundle")
			if err != nil {
				return answers, snapshot, err
			}
			for _, item := range strings.Split(value, ",") {
				if item = strings.TrimSpace(item); item != "" {
					answers.Bundles = append(answers.Bundles, item)
				}
			}
			index = next
		case matchesFlag(arg, "--preset"):
			value, next, err := flagValue(args, index, "--preset")
			if err != nil {
				return answers, snapshot, err
			}
			answers.Preset, index = value, next
		case matchesFlag(arg, "--profile"):
			value, next, err := flagValue(args, index, "--profile")
			if err != nil {
				return answers, snapshot, err
			}
			answers.Profile, index = value, next
		case matchesFlag(arg, "--stack"):
			value, next, err := flagValue(args, index, "--stack")
			if err != nil {
				return answers, snapshot, err
			}
			id, path, ok := strings.Cut(value, "=")
			if !ok || strings.TrimSpace(id) == "" || strings.TrimSpace(path) == "" {
				return answers, snapshot, &usageError{id: MsgInvalidStackFlag, args: map[string]string{"value": value}}
			}
			answers.Stacks = append(answers.Stacks, setup.StackAnswer{ID: strings.TrimSpace(id), Path: strings.TrimSpace(path)})
			index = next
		case matchesFlag(arg, "--tool"):
			value, next, err := flagValue(args, index, "--tool")
			if err != nil {
				return answers, snapshot, err
			}
			slot, raw, ok := strings.Cut(value, "=")
			if !ok || strings.TrimSpace(slot) == "" {
				return answers, snapshot, &usageError{id: MsgInvalidToolFlag, args: map[string]string{"value": value}}
			}
			canonical, parseErr := state.ParseToolSlot(slot)
			if parseErr != nil {
				return answers, snapshot, &usageError{id: MsgUnknownToolSlot, args: map[string]string{
					"slot": strings.TrimSpace(slot), "slots": strings.Join(state.ToolSlots, ", "),
				}}
			}
			cleaned, cleanErr := state.CleanToolValue(raw)
			if cleanErr != nil {
				return answers, snapshot, &usageError{id: MsgInvalidToolValue, args: map[string]string{
					"slot": canonical, "error": cleanErr.Error(),
				}}
			}
			if answers.Tools == nil {
				answers.Tools = map[string]string{}
			}
			answers.Tools[canonical] = cleaned
			index = next
		case matchesFlag(arg, "--snapshot"):
			value, next, err := flagValue(args, index, "--snapshot")
			if err != nil {
				return answers, snapshot, err
			}
			snapshot, index = value, next
		case matchesFlag(arg, "--content-lang"):
			value, next, err := flagValue(args, index, "--content-lang")
			if err != nil {
				return answers, snapshot, err
			}
			if _, ok := i18n.Parse(value); !ok {
				return answers, snapshot, &usageError{id: MsgInvalidLanguageFlag, args: map[string]string{"value": value}}
			}
			answers.ContentLanguage, index = value, next
		default:
			return answers, snapshot, &usageError{id: MsgUnknownFlag, args: map[string]string{"flag": arg}}
		}
	}

	if answers.Docs != "" && answers.NoDocs {
		return answers, snapshot, &usageError{id: MsgConflictingFlags, args: map[string]string{
			"first": "--docs", "second": "--no-docs",
		}}
	}
	if answers.Decisions != "" && answers.NoDecisions {
		return answers, snapshot, &usageError{id: MsgConflictingFlags, args: map[string]string{
			"first": "--decisions", "second": "--no-decisions",
		}}
	}
	return answers, snapshot, nil
}

func matchesFlag(arg, name string) bool {
	return arg == name || strings.HasPrefix(arg, name+"=")
}

func flagValue(args []string, index int, name string) (string, int, *usageError) {
	arg := args[index]
	if strings.HasPrefix(arg, name+"=") {
		value := strings.TrimPrefix(arg, name+"=")
		if value == "" {
			return "", index, &usageError{id: MsgMissingFlagValue, args: map[string]string{"flag": name}}
		}
		return value, index, nil
	}
	if index+1 >= len(args) {
		return "", index, &usageError{id: MsgMissingFlagValue, args: map[string]string{"flag": name}}
	}
	return args[index+1], index + 1, nil
}
