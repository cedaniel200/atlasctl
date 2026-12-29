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
	name := strings.TrimSpace(request.Answers.Name)
	switch {
	case name != "":
		resolved.Name = name
		delete(pending, PendingName)
	case request.Existing != nil && strings.TrimSpace(request.Existing.Name) != "" && !pending[PendingName]:
		resolved.Name = strings.TrimSpace(request.Existing.Name)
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
	flag = strings.TrimSpace(flag)
	switch {
	case flag != "":
		*target = flag
		delete(pending, id)
	case request.Existing != nil && strings.TrimSpace(*target) != "" && !pending[id]:
		*target = strings.TrimSpace(*target)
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
	basePackage := strings.TrimSpace(request.Answers.BasePackage)
	switch {
	case basePackage != "":
		resolved.BasePackage = basePackage
		delete(pending, PendingPackage)
	case request.Existing != nil && strings.TrimSpace(request.Existing.BasePackage) != "" && !pending[PendingPackage]:
		resolved.BasePackage = strings.TrimSpace(request.Existing.BasePackage)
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
