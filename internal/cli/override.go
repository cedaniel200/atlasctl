package cli

import (
	"errors"
	"fmt"

	"github.com/cedaniel200/atlasctl/internal/commands"
	"github.com/cedaniel200/atlasctl/internal/i18n"
)

func runOverride(options options, env Env, catalog i18n.Catalog) int {
	if len(options.args) != 1 {
		fmt.Fprintln(env.Stderr, catalog.T(MsgOverrideUsage, nil))
		return ExitUsage
	}
	result, err := commands.Override(commands.OverrideRequest{
		Project: env.Project,
		Path:    options.args[0],
	})
	if err != nil {
		if errors.Is(err, commands.ErrNotConfigured) {
			fmt.Fprintln(env.Stderr, catalog.T(MsgOverrideNotConfigured, nil))
			return ExitUsage
		}
		fmt.Fprintln(env.Stderr, catalog.T(MsgOverrideFailed, map[string]string{"error": err.Error()}))
		return ExitError
	}
	fmt.Fprintln(env.Stdout, catalog.T(MsgOverrideDone, map[string]string{
		"path": result.Path, "sha": result.BaseSHA,
	}))
	return ExitOK
}
