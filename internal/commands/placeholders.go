package commands

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/content"
	"github.com/cedaniel200/atlasctl/internal/placeholders"
	"github.com/cedaniel200/atlasctl/internal/plan"
	"github.com/cedaniel200/atlasctl/internal/profile"
	"github.com/cedaniel200/atlasctl/internal/setup"
	"github.com/cedaniel200/atlasctl/internal/state"
)

// resolvesPlaceholders lists the bundle content that carries project
// placeholders. Contract files, profile data, pack templates and documentation
// use their own syntax and are copied verbatim.
const projectContextPath = "docs/project-context.md"

func resolvesPlaceholders(path string) bool {
	switch path {
	case "AGENTS.md", "README.md", ".atlas/PROJECT-README.md", "openspec/config.yaml", projectContextPath:
		return true
	}
	for _, prefix := range []string{".atlas/agents/", ".agents/skills/", ".atlas/hosts/"} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return false
}

func resolvePlaceholders(project string, snapshot *content.Snapshot, st state.State) (*content.Snapshot, error) {
	context, err := placeholderContext(project, snapshot, st)
	if err != nil {
		return nil, err
	}
	return snapshot.Map(func(file content.File) (content.File, error) {
		if !resolvesPlaceholders(file.Path) {
			return file, nil
		}
		data, err := placeholders.Resolve(file.Data, file.Path, context)
		if err != nil {
			return content.File{}, err
		}
		file.Data = data
		return file, nil
	})
}

func placeholderContext(project string, snapshot *content.Snapshot, st state.State) (placeholders.Context, error) {
	context := placeholders.Context{
		Name:                st.Name,
		Description:         st.Description,
		Domain:              st.Domain,
		BasePackage:         st.BasePackage,
		LanguageUser:        st.Language.User,
		LanguageAgent:       st.Language.Agent,
		ArchitectureSummary: st.Architecture.Stance,
		ArchitectureNotes:   st.Architecture.Notes,
		Preferences:         st.Preferences,
		Stacks:              append([]string(nil), st.Stacks...),
		ProfileID:           st.Profile,
	}
	if st.Profile == "" {
		return context, nil
	}
	relative, err := ProfilePath(st.Profile)
	if err != nil {
		return placeholders.Context{}, err
	}
	loaded, exists, err := profile.Load(filepath.Join(project, filepath.FromSlash(relative)))
	if err != nil {
		return placeholders.Context{}, err
	}
	if !exists {
		for _, bundle := range snapshot.Bundles() {
			file, ok := snapshot.Read(bundle.ID, relative)
			if !ok {
				continue
			}
			loaded, err = profile.Parse(file.Data)
			if err != nil {
				return placeholders.Context{}, err
			}
			exists = true
			break
		}
	}
	if exists {
		context.Profile = loaded
		context.ProfileLoaded = true
	}
	return context, nil
}

// projectProfile reads the profile stored at the project's profile path.
func projectProfile(project, profileID string) (profile.Data, bool) {
	if profileID == "" {
		return profile.Data{}, false
	}
	relative, err := ProfilePath(profileID)
	if err != nil {
		return profile.Data{}, false
	}
	loaded, exists, err := profile.Load(filepath.Join(project, filepath.FromSlash(relative)))
	if err != nil || !exists {
		return profile.Data{}, false
	}
	return loaded, true
}

// stackValue renders the stack declared by the project profile for check. The
// pending fallback has language TBD, so it reports TBD instead of the profile
// id.
func stackValue(project string, st *state.State) string {
	loaded, ok := projectProfile(project, st.Profile)
	if !ok {
		return st.Profile
	}
	language := strings.TrimSpace(loaded.Stack["language"])
	if language == "" || language == "TBD" || language == "N/A" {
		return language
	}
	runtime := strings.TrimSpace(loaded.Stack["runtime"])
	if runtime == "" || runtime == "TBD" || runtime == "N/A" {
		return language
	}
	return language + " · " + runtime
}

// settleStackPending clears the stack pending flag when the project profile
// declares a real stack language. The fallback profile keeps it pending, so a
// later apply with a real profile is the exit path.
func settleStackPending(project string, st *state.State) {
	loaded, ok := projectProfile(project, st.Profile)
	if !ok {
		return
	}
	language := strings.TrimSpace(loaded.Stack["language"])
	if language == "" || language == "TBD" || language == "N/A" {
		return
	}
	pending := make([]string, 0, len(st.Setup.Pending))
	for _, id := range st.Setup.Pending {
		if id != setup.PendingStack {
			pending = append(pending, id)
		}
	}
	st.Setup.Pending = pending
	st.Setup.Complete = len(pending) == 0
}

// ownedContent extracts the project-context template from the snapshot. It is
// seeded only when seed is true; otherwise the plan only preserves an existing
// owned entry and never claims an untracked file.
func ownedContent(project string, snapshot *content.Snapshot, seed bool) ([]plan.Owned, string) {
	for _, bundle := range snapshot.Bundles() {
		file, ok := snapshot.Read(bundle.ID, projectContextPath)
		if !ok {
			continue
		}
		existing := false
		if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(projectContextPath))); err == nil {
			existing = true
		}
		status := ""
		if seed {
			status = "created"
			if existing {
				status = "preserved"
			}
		}
		return []plan.Owned{{
			Path: projectContextPath, Bundle: file.Bundle, Origin: "core",
			Data: file.Data, Seed: seed,
		}}, status
	}
	return nil, ""
}
