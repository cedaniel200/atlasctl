package setup

import (
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/state"
)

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

// DetectedStack is a stack found at the project root or in a first-level
// directory, with the profile proposed by its markers.
type DetectedStack struct {
	Stack    state.Stack
	Proposal ProfileProposal
}

// DetectStacks finds supported markers at the root and in first-level
// directories. It never recurses and never invents a marker for an unsupported
// stack.
func DetectStacks(project string) []DetectedStack {
	var detected []DetectedStack
	if proposal, ok := DetectProfile(project); ok {
		detected = append(detected, DetectedStack{
			Stack:    state.Stack{ID: ProjectStackID(project), Profile: proposal.ID, Paths: []string{"."}},
			Proposal: proposal,
		})
	}
	entries, err := os.ReadDir(project)
	if err != nil {
		return detected
	}
	for _, entry := range entries {
		if !entry.IsDir() || skipStackDir(entry.Name()) {
			continue
		}
		directory := filepath.Join(project, entry.Name())
		proposal, ok := DetectProfile(directory)
		if !ok {
			continue
		}
		detected = append(detected, DetectedStack{
			Stack:    state.Stack{ID: entry.Name(), Profile: proposal.ID, Paths: []string{entry.Name()}},
			Proposal: proposal,
		})
	}
	sort.Slice(detected, func(i, j int) bool {
		if detected[i].Stack.PrimaryPath() != detected[j].Stack.PrimaryPath() {
			return detected[i].Stack.PrimaryPath() < detected[j].Stack.PrimaryPath()
		}
		return detected[i].Stack.ID < detected[j].Stack.ID
	})
	return detected
}

// ProjectStackID is the default stack id for a stack at the project root.
func ProjectStackID(project string) string {
	base := filepath.Base(filepath.Clean(project))
	if base == "." || base == string(filepath.Separator) || base == "" {
		return "root"
	}
	return base
}

func skipStackDir(name string) bool {
	if strings.HasPrefix(name, ".") {
		return true
	}
	switch name {
	case "node_modules", "vendor":
		return true
	default:
		return false
	}
}
