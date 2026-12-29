package cli

import (
	"errors"
	"fmt"

	"github.com/cedaniel200/atlasctl/internal/commands"
	"github.com/cedaniel200/atlasctl/internal/i18n"
	"github.com/cedaniel200/atlasctl/internal/spec"
)

func runValidate(options options, env Env, catalog i18n.Catalog) int {
	return runSpec(options, env, catalog, commands.SpecValidate)
}

func runArchive(options options, env Env, catalog i18n.Catalog) int {
	return runSpec(options, env, catalog, commands.SpecArchive)
}

func runSync(options options, env Env, catalog i18n.Catalog) int {
	return runSpec(options, env, catalog, commands.SpecSync)
}

// runSpec implements the validate, archive and sync commands: one change name,
// delegated to the declared specification adapter.
func runSpec(options options, env Env, catalog i18n.Catalog, kind commands.SpecActionKind) int {
	if len(options.args) != 1 {
		return reportSpecUsage(env, catalog, kind)
	}
	change := options.args[0]
	err := commands.SpecAction(commands.SpecActionRequest{
		Project: env.Project,
		Kind:    kind,
		Change:  change,
	})
	if err != nil {
		switch {
		case errors.Is(err, spec.ErrNotApplicable):
			fmt.Fprintln(env.Stdout, catalog.T(MsgSpecNotApplicable, map[string]string{"command": string(kind)}))
			return ExitOK
		case errors.Is(err, commands.ErrNotConfigured):
			fmt.Fprintln(env.Stderr, catalog.T(MsgSpecNotConfigured, nil))
			return ExitUsage
		case errors.Is(err, commands.ErrInvalidChange):
			return reportSpecUsage(env, catalog, kind)
		}
		fmt.Fprintln(env.Stderr, catalog.T(MsgSpecFailed, map[string]string{
			"command": string(kind), "error": err.Error(),
		}))
		return ExitError
	}
	fmt.Fprintln(env.Stdout, catalog.T(specDoneMessage(kind), map[string]string{"change": change}))
	return ExitOK
}

func reportSpecUsage(env Env, catalog i18n.Catalog, kind commands.SpecActionKind) int {
	fmt.Fprintln(env.Stderr, catalog.T(MsgSpecUsage, map[string]string{"command": string(kind)}))
	return ExitUsage
}

func specDoneMessage(kind commands.SpecActionKind) string {
	switch kind {
	case commands.SpecArchive:
		return MsgArchiveDone
	case commands.SpecSync:
		return MsgSyncDone
	default:
		return MsgValidateDone
	}
}
