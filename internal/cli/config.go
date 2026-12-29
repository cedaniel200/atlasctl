package cli

import (
	"fmt"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/commands"
	"github.com/cedaniel200/atlasctl/internal/i18n"
)

func printConfigNotes(catalog i18n.Catalog, env Env, notes []commands.ConfigNote) {
	for _, note := range notes {
		switch note.Status {
		case "created":
			fmt.Fprintln(env.Stdout, catalog.T(MsgSetupConfigCreated, map[string]string{"path": note.Path}))
		case "preserved":
			fmt.Fprintln(env.Stdout, catalog.T(MsgSetupConfigPreserved, map[string]string{"path": note.Path}))
		case "missing_template":
			fmt.Fprintln(env.Stdout, catalog.T(MsgSetupConfigMissingTemplate, map[string]string{"path": note.Path}))
		default:
			continue
		}
		if len(note.Missing) > 0 {
			fmt.Fprintln(env.Stdout, catalog.T(MsgSetupConfigMissing, map[string]string{
				"path": note.Path, "keys": strings.Join(note.Missing, ", "),
			}))
		}
		if note.Error != "" {
			fmt.Fprintln(env.Stdout, catalog.T(MsgSetupConfigUnreadable, map[string]string{
				"path": note.Path, "error": note.Error,
			}))
		}
	}
}
