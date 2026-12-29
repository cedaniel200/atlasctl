package commands

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/state"
)

type engineVersion struct {
	major int
	minor int
	patch int
}

// ensureWritableVersion refuses a project whose recorded engine version in the
// state or the manifest is newer than this binary. It runs before any planning
// or write, so an older binary never downgrades a project. Both records are
// checked because a manifest can advance while the state is stale.
func ensureWritableVersion(existing *state.State, manifest *state.Manifest) error {
	current, err := parseEngineVersion(EngineVersion)
	if err != nil {
		return fmt.Errorf("commands: binary engine version %q is not comparable: %w", EngineVersion, err)
	}
	checks := []struct {
		source  string
		version string
	}{
		{"state", ""},
		{"manifest", ""},
	}
	if existing != nil {
		checks[0].version = existing.EngineVersion
	}
	if manifest != nil {
		checks[1].version = manifest.EngineVersion
	}
	for _, check := range checks {
		if strings.TrimSpace(check.version) == "" {
			continue
		}
		required, err := parseEngineVersion(check.version)
		if err != nil {
			return fmt.Errorf("commands: project %s engine version %q is not comparable: %w", check.source, check.version, err)
		}
		if compareEngineVersions(current, required) < 0 {
			return fmt.Errorf("commands: project %s requires atlasctl >= %s; this binary is %s", check.source, check.version, EngineVersion)
		}
	}
	return nil
}

func parseEngineVersion(value string) (engineVersion, error) {
	value = strings.TrimPrefix(strings.TrimSpace(value), "v")
	if value == "" {
		return engineVersion{}, errors.New("empty version")
	}
	if index := strings.IndexAny(value, "-+"); index >= 0 {
		value = value[:index]
	}
	parts := strings.Split(value, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return engineVersion{}, fmt.Errorf("expected major.minor[.patch]")
	}
	numbers := make([]int, 3)
	for index, part := range parts {
		number, err := strconv.Atoi(part)
		if err != nil || number < 0 {
			return engineVersion{}, fmt.Errorf("invalid segment %q", part)
		}
		numbers[index] = number
	}
	return engineVersion{major: numbers[0], minor: numbers[1], patch: numbers[2]}, nil
}

func compareEngineVersions(left, right engineVersion) int {
	switch {
	case left.major != right.major:
		return compareInt(left.major, right.major)
	case left.minor != right.minor:
		return compareInt(left.minor, right.minor)
	default:
		return compareInt(left.patch, right.patch)
	}
}

func compareInt(left, right int) int {
	switch {
	case left < right:
		return -1
	case left > right:
		return 1
	default:
		return 0
	}
}
