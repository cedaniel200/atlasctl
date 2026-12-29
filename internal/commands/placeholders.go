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
		Tools:               st.Tools.SlotValues(),
		Layout: placeholders.Layout{
			Docs:       st.Layout.Docs,
			Decisions:  optionalPath(st.Layout.Decisions),
			Specs:      optionalPath(st.Layout.Specs),
			Changes:    optionalPath(st.Layout.Changes),
			SpecEngine: st.SpecEngine.ID,
		},
		ProfileID: st.Profile,
		Stacks:    make([]placeholders.Stack, 0, len(st.Stacks)),
	}
	for _, stack := range st.Stacks {
		entry := placeholders.Stack{
			ID: stack.ID, ProfileID: stack.Profile,
			Paths: append([]string(nil), stack.Paths...),
		}
		loaded, ok, err := loadProfile(project, snapshot, stack.Profile)
		if err != nil {
			return placeholders.Context{}, err
		}
		if ok {
			entry.Profile = loaded
			entry.Loaded = true
		}
		context.Stacks = append(context.Stacks, entry)
	}
	if st.Profile != "" {
		loaded, ok, err := loadProfile(project, snapshot, st.Profile)
		if err != nil {
			return placeholders.Context{}, err
		}
		if ok {
			context.Profile = loaded
			context.ProfileLoaded = true
		}
	}
	if len(context.Stacks) > 0 {
		context.ProfileID = context.Stacks[0].ProfileID
		context.Profile = context.Stacks[0].Profile
		context.ProfileLoaded = context.Stacks[0].Loaded
	}
	return context, nil
}

func optionalPath(value *string) string {
	if value == nil {
		return ""
	}
	return strings.TrimSpace(*value)
}

func loadProfile(project string, snapshot *content.Snapshot, profileID string) (profile.Data, bool, error) {
	if profileID == "" {
		return profile.Data{}, false, nil
	}
	relative, err := ProfilePath(profileID)
	if err != nil {
		return profile.Data{}, false, err
	}
	loaded, exists, err := profile.Load(filepath.Join(project, filepath.FromSlash(relative)))
	if err != nil {
		return profile.Data{}, false, err
	}
	if exists {
		return loaded, true, nil
	}
	for _, bundle := range snapshot.Bundles() {
		file, ok := snapshot.Read(bundle.ID, relative)
		if !ok {
			continue
		}
		loaded, err = profile.Parse(file.Data)
		if err != nil {
			return profile.Data{}, false, err
		}
		return loaded, true, nil
	}
	return profile.Data{}, false, nil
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

// stackValue renders the declared stacks for check. Missing or TBD profiles
// are shown as TBD instead of the profile id.
func stackValue(project string, st *state.State) string {
	if len(st.Stacks) > 0 {
		parts := make([]string, 0, len(st.Stacks))
		for _, stack := range st.Stacks {
			value := "TBD"
			if loaded, ok := projectProfile(project, stack.Profile); ok {
				if summary := profileStackText(loaded); summary != "" {
					value = summary
				}
			}
			parts = append(parts, stack.ID+": "+value)
		}
		return strings.Join(parts, " · ")
	}
	loaded, ok := projectProfile(project, st.Profile)
	if !ok {
		return st.Profile
	}
	if summary := profileStackText(loaded); summary != "" {
		return summary
	}
	return st.Profile
}

func profileStackText(loaded profile.Data) string {
	language := strings.TrimSpace(loaded.Stack["language"])
	if language == "" || language == "TBD" || language == "N/A" {
		return ""
	}
	runtime := strings.TrimSpace(loaded.Stack["runtime"])
	if runtime == "" || runtime == "TBD" || runtime == "N/A" {
		return language
	}
	return language + " · " + runtime
}

// settleStackPending clears the stack pending flag when every declared stack
// has a profile with a real language. The fallback or a missing profile keeps
// it pending.
func settleStackPending(project string, st *state.State) {
	if len(st.Stacks) == 0 {
		loaded, ok := projectProfile(project, st.Profile)
		if !ok || profileStackText(loaded) == "" {
			return
		}
	} else {
		for _, stack := range st.Stacks {
			loaded, ok := projectProfile(project, stack.Profile)
			if !ok || profileStackText(loaded) == "" {
				return
			}
		}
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
func ownedContent(project string, snapshot *content.Snapshot, docsRoot string, seed bool) ([]plan.Owned, string) {
	docsRoot = strings.TrimSuffix(strings.TrimSpace(docsRoot), "/")
	if docsRoot == "" {
		return nil, ""
	}
	target := docsRoot + "/project-context.md"
	for _, bundle := range snapshot.Bundles() {
		file, ok := snapshot.Read(bundle.ID, target)
		if !ok {
			continue
		}
		existing := false
		if _, err := os.Stat(filepath.Join(project, filepath.FromSlash(target))); err == nil {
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
			Path: target, Bundle: file.Bundle, Origin: "core",
			Data: file.Data, Seed: seed,
		}}, status
	}
	return nil, ""
}
