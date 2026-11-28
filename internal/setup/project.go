package setup

import (
	"path/filepath"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/state"
)

// resolveProjectData fills the identity fields used by the contract
// placeholders. The name defaults to the project directory; description and
// domain are required and stay pending when no answer is available. The base
// package is optional and accepts an explicit N/A.
func resolveProjectData(request Request, resolved *state.State, pending map[string]bool) error {
	directory := filepath.Base(filepath.Clean(request.Project))
	if err := resolveName(request, resolved, pending, directory); err != nil {
		return err
	}
	if err := resolveRequiredText(request, resolved, pending, &resolved.Description, request.Answers.Description, PendingDescription, "setup.prompt.description", "none"); err != nil {
		return err
	}
	if err := resolveRequiredText(request, resolved, pending, &resolved.Domain, request.Answers.Domain, PendingDomain, "setup.prompt.domain", "none"); err != nil {
		return err
	}
	return resolvePackage(request, resolved, pending)
}

func resolveName(request Request, resolved *state.State, pending map[string]bool, directory string) error {
	switch {
	case request.Answers.Name != "":
		resolved.Name = request.Answers.Name
		delete(pending, PendingName)
	case request.Existing != nil && request.Existing.Name != "" && !pending[PendingName]:
		resolved.Name = request.Existing.Name
	case request.Interactive && request.Prompter != nil:
		answer, err := ask(request, "setup.prompt.name", map[string]string{"default": directory}, directory)
		if err != nil {
			return err
		}
		answer = strings.TrimSpace(answer)
		if answer == "" || answer == "none" {
			answer = directory
		}
		resolved.Name = answer
		delete(pending, PendingName)
	default:
		resolved.Name = directory
		delete(pending, PendingName)
	}
	return nil
}

func resolveRequiredText(request Request, resolved *state.State, pending map[string]bool, target *string, flag, id, prompt, defaultAnswer string) error {
	switch {
	case flag != "":
		*target = flag
		delete(pending, id)
	case request.Existing != nil && *target != "" && !pending[id]:
		// Keep the stored answer.
	case request.Interactive && request.Prompter != nil:
		answer, err := ask(request, prompt, map[string]string{"default": defaultAnswer}, defaultAnswer)
		if err != nil {
			return err
		}
		answer = strings.TrimSpace(answer)
		if answer == "" || answer == "none" {
			*target = ""
			pending[id] = true
			return nil
		}
		*target = answer
		delete(pending, id)
	default:
		*target = ""
		pending[id] = true
	}
	return nil
}

func resolvePackage(request Request, resolved *state.State, pending map[string]bool) error {
	switch {
	case request.Answers.BasePackage != "":
		resolved.BasePackage = request.Answers.BasePackage
		delete(pending, PendingPackage)
	case request.Existing != nil && request.Existing.BasePackage != "" && !pending[PendingPackage]:
		resolved.BasePackage = request.Existing.BasePackage
	case request.Interactive && request.Prompter != nil:
		answer, err := ask(request, "setup.prompt.package", map[string]string{"default": "N/A"}, "N/A")
		if err != nil {
			return err
		}
		answer = strings.TrimSpace(answer)
		if answer == "" || answer == "none" {
			answer = "N/A"
		}
		resolved.BasePackage = answer
		delete(pending, PendingPackage)
	default:
		resolved.BasePackage = ""
		pending[PendingPackage] = true
	}
	return nil
}
