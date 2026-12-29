package setup

import "strings"

// FallbackProfile is the profile identifier used when no supported stack
// marker exists. It is a pending profile, not a detected stack: its values are
// TBD until the adopter writes the real profile.
const FallbackProfile = "unknown"

// ProfileProposal is a detected stack profile and the evidence that justifies
// it. Unknown values are explicit TBD or N/A; detection never guesses commands.
type ProfileProposal struct {
	ID             string
	Evidence       []string
	Description    string
	Language       string
	Runtime        string
	PackageManager string
	Source         string
	Tests          string
}

// DetectProfile proposes a profile from the project markers. The order matches
// the setup heuristic: Node, Go, Python and Rust.
func DetectProfile(project string) (ProfileProposal, bool) {
	switch {
	case existsFile(project, "package.json"):
		return proposal("node-scripts", []string{"package.json"},
			"JavaScript/TypeScript", "TBD", "TBD"), true
	case existsFile(project, "go.mod"):
		return proposal("go", []string{"go.mod"},
			"Go", "TBD", "Go modules"), true
	case existsFile(project, "pyproject.toml"), existsFile(project, "requirements.txt"):
		var evidence []string
		if existsFile(project, "pyproject.toml") {
			evidence = append(evidence, "pyproject.toml")
		}
		if existsFile(project, "requirements.txt") {
			evidence = append(evidence, "requirements.txt")
		}
		return proposal("python", evidence, "Python", "TBD", "TBD"), true
	case existsFile(project, "Cargo.toml"):
		return proposal("rust", []string{"Cargo.toml"},
			"Rust", "N/A", "Cargo"), true
	default:
		return ProfileProposal{}, false
	}
}

func proposal(id string, evidence []string, language, runtime, packageManager string) ProfileProposal {
	return ProfileProposal{
		ID:             id,
		Evidence:       evidence,
		Description:    "Profile proposed from " + strings.Join(evidence, ", ") + ". Commands and paths are TBD until validated.",
		Language:       language,
		Runtime:        runtime,
		PackageManager: packageManager,
		Source:         "TBD",
		Tests:          "TBD",
	}
}

// FallbackProposal is the pending profile for a project without a supported
// stack marker. It never names a language or a toolchain: every value is TBD
// so the harness can start and the adopter can fill it in.
func FallbackProposal() ProfileProposal {
	return ProfileProposal{
		ID:             FallbackProfile,
		Evidence:       []string{"no supported stack marker"},
		Description:    "Profile pending: no supported stack marker was found. Fill stack, structure and commands before relying on them.",
		Language:       "TBD",
		Runtime:        "TBD",
		PackageManager: "TBD",
		Source:         "TBD",
		Tests:          "TBD",
	}
}
