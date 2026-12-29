package setup

import (
	"fmt"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/fsutil"
	"github.com/cedaniel200/atlasctl/internal/state"
)

var docsCandidates = []string{"docs", "documentation"}
var decisionsCandidates = []string{"adr", "decisions"}

func resolveDocs(request Request, resolved *state.State, pending map[string]bool) error {
	switch {
	case request.Answers.NoDocs:
		resolved.Layout.Docs = ""
		delete(pending, PendingDocs)
		return nil
	case request.Answers.Docs != "":
		resolved.Layout.Docs = request.Answers.Docs
		delete(pending, PendingDocs)
		return nil
	case request.Existing != nil && !pending[PendingDocs]:
		resolved.Layout.Docs = request.Existing.Layout.Docs
		return nil
	}

	candidates := existingDirs(request.Project, docsCandidates)
	if len(candidates) == 1 {
		resolved.Layout.Docs = candidates[0]
		delete(pending, PendingDocs)
		return nil
	}

	if request.Interactive && request.Prompter != nil {
		answer, err := ask(request, "setup.prompt.docs", map[string]string{
			"choices": joinChoices(candidates),
			"default": "none",
		}, "none")
		if err != nil {
			return err
		}
		if answer == "" || answer == "none" {
			resolved.Layout.Docs = ""
		} else {
			resolved.Layout.Docs = answer
		}
		delete(pending, PendingDocs)
		return nil
	}

	resolved.Layout.Docs = ""
	pending[PendingDocs] = true
	return nil
}

func resolveDecisions(request Request, resolved *state.State, pending map[string]bool) error {
	switch {
	case request.Answers.NoDecisions:
		resolved.Layout.Decisions = nil
		delete(pending, PendingDecisions)
		return nil
	case request.Answers.Decisions != "":
		value := request.Answers.Decisions
		resolved.Layout.Decisions = &value
		delete(pending, PendingDecisions)
		return nil
	case request.Existing != nil && !pending[PendingDecisions]:
		resolved.Layout.Decisions = request.Existing.Layout.Decisions
		return nil
	}

	candidates := existingDirs(request.Project, decisionsCandidates)
	if len(candidates) == 1 {
		value := candidates[0]
		resolved.Layout.Decisions = &value
		delete(pending, PendingDecisions)
		return nil
	}

	if request.Interactive && request.Prompter != nil {
		answer, err := ask(request, "setup.prompt.decisions", map[string]string{
			"choices": joinChoices(candidates),
			"default": "none",
		}, "none")
		if err != nil {
			return err
		}
		if answer == "" || answer == "none" {
			resolved.Layout.Decisions = nil
		} else {
			value := answer
			resolved.Layout.Decisions = &value
		}
		delete(pending, PendingDecisions)
		return nil
	}

	resolved.Layout.Decisions = nil
	pending[PendingDecisions] = true
	return nil
}

// resolveSpecLayout derives the specification-engine paths from the declared
// engine. It never adds a pending question: the paths follow the engine rather
// than the interview. An explicit flag or a previously declared path wins while
// the engine stays openspec; the none engine never declares a specs directory.
func resolveSpecLayout(request Request, resolved *state.State) error {
	specs := existingLayoutPath(request.Existing, func(layout state.Layout) *string { return layout.Specs })
	changes := existingLayoutPath(request.Existing, func(layout state.Layout) *string { return layout.Changes })

	if request.Answers.Specs != "" {
		value, err := declaredLayoutPath("specs", request.Answers.Specs)
		if err != nil {
			return err
		}
		specs = &value
	}
	if request.Answers.Changes != "" {
		value, err := declaredLayoutPath("changes", request.Answers.Changes)
		if err != nil {
			return err
		}
		changes = &value
	}

	switch resolved.SpecEngine.ID {
	case "none":
		specs = nil
		if changes == nil {
			value := "changes"
			changes = &value
		}
	case "openspec":
		root := strings.TrimSuffix(strings.TrimSpace(resolved.SpecEngine.Root), "/")
		if root != "" {
			if specs == nil {
				value := root + "/specs"
				specs = &value
			}
			if changes == nil {
				value := root + "/changes"
				changes = &value
			}
		}
	}
	resolved.Layout.Specs = specs
	resolved.Layout.Changes = changes
	return nil
}

func existingLayoutPath(existing *state.State, pick func(state.Layout) *string) *string {
	if existing == nil {
		return nil
	}
	value := pick(existing.Layout)
	if value == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*value)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

func declaredLayoutPath(name, value string) (string, error) {
	trimmed := strings.TrimSpace(value)
	cleaned := strings.TrimSuffix(trimmed, "/")
	if err := fsutil.ValidateRelative(cleaned); err != nil {
		return "", fmt.Errorf("setup: invalid %s path %q: %w", name, value, err)
	}
	return cleaned, nil
}

func joinChoices(values []string) string {
	if len(values) == 0 {
		return "none"
	}
	return strings.Join(values, ", ")
}
