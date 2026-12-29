package commands

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/cedaniel200/atlasctl/internal/fsutil"
	"github.com/cedaniel200/atlasctl/internal/projectlock"
	"github.com/cedaniel200/atlasctl/internal/state"
)

// ErrNotPublished reports a path the harness does not manage.
var ErrNotPublished = errors.New("commands: path is not published by the harness")

// OverrideRequest marks one published path as adopter overrides.
type OverrideRequest struct {
	Project string
	Path    string
}

// OverrideResult records the path and the base hash kept for staleness checks.
type OverrideResult struct {
	Path    string
	BaseSHA string
}

// Override converts a base or generated manifest entry to the overrides layer.
// The entry keeps the hash of the base it was written on, so a later base
// change can be reported without reading the adopter file as base content.
func Override(request OverrideRequest) (OverrideResult, error) {
	if request.Project == "" {
		return OverrideResult{}, errors.New("commands: project root is required")
	}
	lock, err := projectlock.Acquire(request.Project)
	if err != nil {
		return OverrideResult{}, err
	}
	defer func() { _ = lock.Release() }()
	existing, manifest, err := loadExisting(request.Project)
	if err != nil {
		return OverrideResult{}, err
	}
	if existing == nil {
		return OverrideResult{}, ErrNotConfigured
	}
	if manifest == nil {
		return OverrideResult{}, errors.New("commands: manifest is missing; run apply first")
	}
	filePath := request.Path
	if err := fsutil.ValidateRelative(filePath); err != nil {
		return OverrideResult{}, fmt.Errorf("commands: override %q: %w", filePath, err)
	}
	if err := fsutil.CheckNoSymlinks(request.Project, filePath); err != nil {
		return OverrideResult{}, fmt.Errorf("commands: %w", err)
	}
	entry, ok := manifest.Files[filePath]
	if !ok {
		return OverrideResult{}, fmt.Errorf("%w: %s", ErrNotPublished, filePath)
	}
	switch entry.Layer {
	case state.LayerOwned:
		return OverrideResult{}, fmt.Errorf("commands: %s is owned; it is already never rewritten", filePath)
	case state.LayerOverrides:
		return OverrideResult{}, fmt.Errorf("commands: %s is already an override", filePath)
	case state.LayerBase, state.LayerGenerated:
	default:
		return OverrideResult{}, fmt.Errorf("commands: %s has unsupported layer %q", filePath, entry.Layer)
	}
	absolute, err := fsutil.SafeJoin(request.Project, filePath)
	if err != nil {
		return OverrideResult{}, fmt.Errorf("commands: %w", err)
	}
	if _, err := os.Lstat(absolute); err != nil {
		return OverrideResult{}, fmt.Errorf("commands: override %s: %w", filePath, err)
	}
	entry.Layer = state.LayerOverrides
	manifest.Files[filePath] = entry
	if err := state.SaveManifest(filepath.Join(request.Project, ".atlas", "manifest.json"), manifest); err != nil {
		return OverrideResult{}, err
	}
	return OverrideResult{Path: filePath, BaseSHA: entry.SHA256}, nil
}
