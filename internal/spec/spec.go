package spec

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/state"
)

// Adapter resolves the specification engine of a project. Root is the declared
// project-relative directory (empty for none); the operations delegate to the
// engine and never touch the network.
type Adapter interface {
	ID() string
	Root() string
	Validate(change string) error
	Archive(change string) error
	Sync(change string) error
}

// ErrNotApplicable reports that the project has no specification engine for
// this operation. Callers must treat it as information, not as a failure.
var ErrNotApplicable = errors.New("spec: operation not applicable")

// Resolve returns the adapter declared by the state. The command layer calls it
// immediately after loading the state, before any write: an unknown adapter is
// rejected here and nothing is created.
func Resolve(engine state.SpecEngine, project string) (Adapter, error) {
	switch engine.ID {
	case openSpecID:
		return resolveOpenSpec(engine, project)
	case noneID:
		return noneAdapter{}, nil
	default:
		return nil, fmt.Errorf(
			"spec: unknown spec engine %q; supported: %s, %s", engine.ID, openSpecID, noneID,
		)
	}
}

// Binary returns the external CLI an adapter delegates to, or the empty string
// when the adapter needs none. Doctor uses it to report availability without
// executing anything.
func Binary(adapter Adapter) string {
	if adapter.ID() == openSpecID {
		return "openspec"
	}
	return ""
}

// FindOnPath resolves binary against the PATH returned by getenv so callers
// can check availability without touching or depending on the host process
// environment. It never executes the binary.
func FindOnPath(binary string, getenv func(string) string) (string, bool) {
	if binary == "" || getenv == nil {
		return "", false
	}
	names := []string{binary}
	if runtime.GOOS == "windows" && filepath.Ext(binary) == "" {
		extensions := getenv("PATHEXT")
		if extensions == "" {
			extensions = ".COM;.EXE;.BAT;.CMD"
		}
		names = names[:0]
		for _, extension := range strings.Split(extensions, ";") {
			if extension != "" {
				names = append(names, binary+extension)
			}
		}
	}
	for _, directory := range filepath.SplitList(getenv("PATH")) {
		if directory == "" {
			directory = "."
		}
		for _, name := range names {
			candidate := filepath.Join(directory, name)
			info, err := os.Stat(candidate)
			if err != nil || info.IsDir() {
				continue
			}
			if runtime.GOOS == "windows" {
				return candidate, true
			}
			if info.Mode().IsRegular() && info.Mode().Perm()&0o111 != 0 {
				return candidate, true
			}
		}
	}
	return "", false
}
