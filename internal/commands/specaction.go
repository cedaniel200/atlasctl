package commands

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/cedaniel200/atlasctl/internal/spec"
)

// ErrInvalidChange reports a change name the specification adapter cannot
// receive: it must be non-empty and must not start with a dash.
var ErrInvalidChange = errors.New("commands: invalid change name; it must be non-empty and must not start with -")

// SpecActionKind identifies an operation delegated to the specification
// adapter declared by the project state.
type SpecActionKind string

const (
	// SpecValidate validates a change through the declared adapter.
	SpecValidate SpecActionKind = "validate"
	// SpecArchive archives a change through the declared adapter.
	SpecArchive SpecActionKind = "archive"
	// SpecSync syncs a change through the declared adapter.
	SpecSync SpecActionKind = "sync"
)

// SpecActionRequest is the input of a specification-engine operation.
type SpecActionRequest struct {
	Project string
	Kind    SpecActionKind
	Change  string
}

// SpecAction delegates validate, archive or sync to the declared
// specification adapter. It only reads the state: it never writes the state,
// the manifest or project content. Adapters without an engine return
// spec.ErrNotApplicable so callers can inform the human without failing.
func SpecAction(request SpecActionRequest) error {
	if request.Project == "" {
		return errors.New("commands: project root is required")
	}
	if err := validateSpecChange(request.Change); err != nil {
		return err
	}
	apply, err := specActionApply(request.Kind)
	if err != nil {
		return err
	}
	existing, err := loadState(filepath.Join(request.Project, ".atlas", "state.json"))
	if err != nil {
		return err
	}
	if existing == nil {
		return ErrNotConfigured
	}
	adapter, err := spec.Resolve(existing.SpecEngine, request.Project)
	if err != nil {
		return err
	}
	return apply(adapter, request.Change)
}

func validateSpecChange(change string) error {
	if strings.TrimSpace(change) == "" {
		return ErrInvalidChange
	}
	if strings.HasPrefix(change, "-") {
		return fmt.Errorf("%w: %q", ErrInvalidChange, change)
	}
	return nil
}

func specActionApply(kind SpecActionKind) (func(spec.Adapter, string) error, error) {
	switch kind {
	case SpecValidate:
		return spec.Adapter.Validate, nil
	case SpecArchive:
		return spec.Adapter.Archive, nil
	case SpecSync:
		return spec.Adapter.Sync, nil
	default:
		return nil, fmt.Errorf("commands: unknown spec action %q", kind)
	}
}
