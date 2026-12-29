// Package projectlock serializes applications over one project with an
// exclusive lock file under .atlas/.
package projectlock

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

// FileName is the lock file inside .atlas/.
const FileName = "lock"

// StaleAfter is the age after which a lock without a live owner is treated as
// stale. Application is short; a longer lock is almost certainly an
// interruption.
const StaleAfter = 10 * time.Minute

// ErrLocked reports that another process holds the project lock.
var ErrLocked = errors.New("project is locked by another atlasctl")

type metadata struct {
	PID       int       `json:"pid"`
	StartedAt time.Time `json:"started_at"`
	Token     string    `json:"token"`
}

// Lock is an acquired project lock.
type Lock struct {
	path  string
	token string
	file  *os.File
}

// Status describes the current lock file without acquiring it.
type Status struct {
	Path      string
	Exists    bool
	PID       int
	StartedAt time.Time
	Stale     bool
	Detail    string
}

// Acquire creates the lock exclusively. A stale lock is removed and retried
// once; an active lock returns ErrLocked with the owner and the release hint.
func Acquire(project string) (*Lock, error) {
	if project == "" {
		return nil, errors.New("projectlock: project root is required")
	}
	directory := filepath.Join(project, ".atlas")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		return nil, fmt.Errorf("projectlock: create %s: %w", directory, err)
	}
	path := filepath.Join(directory, FileName)
	for attempt := 0; attempt < 2; attempt++ {
		file, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			token := fmt.Sprintf("%d-%d", os.Getpid(), time.Now().UnixNano())
			entry := metadata{PID: os.Getpid(), StartedAt: time.Now().UTC(), Token: token}
			data, marshalErr := json.Marshal(entry)
			if marshalErr != nil {
				_ = file.Close()
				_ = os.Remove(path)
				return nil, fmt.Errorf("projectlock: encode metadata: %w", marshalErr)
			}
			if _, writeErr := file.Write(data); writeErr != nil {
				_ = file.Close()
				_ = os.Remove(path)
				return nil, fmt.Errorf("projectlock: write metadata: %w", writeErr)
			}
			return &Lock{path: path, token: token, file: file}, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, fmt.Errorf("projectlock: acquire %s: %w", path, err)
		}
		status, statusErr := Inspect(project)
		if statusErr == nil && status.Stale {
			if removeErr := os.Remove(path); removeErr != nil && !errors.Is(removeErr, fs.ErrNotExist) {
				return nil, fmt.Errorf("projectlock: remove stale lock: %w", removeErr)
			}
			continue
		}
		owner := "unknown owner"
		if statusErr == nil && status.PID != 0 {
			owner = fmt.Sprintf("pid %d, started %s", status.PID, status.StartedAt.Format(time.RFC3339))
		}
		return nil, fmt.Errorf("%w: %s (%s); if no atlasctl is running, remove it", ErrLocked, path, owner)
	}
	return nil, fmt.Errorf("%w: %s; if no atlasctl is running, remove it", ErrLocked, path)
}

// Release closes and removes the lock. It is safe to call more than once and
// never removes a lock that another process replaced.
func (l *Lock) Release() error {
	if l == nil || l.file == nil {
		return nil
	}
	closeErr := l.file.Close()
	l.file = nil
	data, readErr := os.ReadFile(l.path)
	if readErr == nil {
		var entry metadata
		if json.Unmarshal(data, &entry) == nil && entry.Token != "" && entry.Token != l.token {
			if closeErr != nil {
				return closeErr
			}
			return nil
		}
	} else if !errors.Is(readErr, fs.ErrNotExist) {
		if closeErr != nil {
			return closeErr
		}
		return nil
	}
	removeErr := os.Remove(l.path)
	if errors.Is(removeErr, fs.ErrNotExist) {
		removeErr = nil
	}
	if closeErr != nil {
		return closeErr
	}
	return removeErr
}

// Status reads the lock file without modifying it. A missing or unreadable
// metadata file is still reported; an old file is stale.
func Inspect(project string) (Status, error) {
	if project == "" {
		return Status{}, errors.New("projectlock: project root is required")
	}
	path := filepath.Join(project, ".atlas", FileName)
	info, err := os.Stat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return Status{Path: path}, nil
	}
	if err != nil {
		return Status{Path: path}, err
	}
	status := Status{
		Path: path, Exists: true,
		StartedAt: info.ModTime().UTC(),
	}
	data, readErr := os.ReadFile(path)
	if readErr == nil {
		var entry metadata
		if json.Unmarshal(data, &entry) == nil {
			status.PID = entry.PID
			if !entry.StartedAt.IsZero() {
				status.StartedAt = entry.StartedAt.UTC()
			}
		} else {
			status.Detail = "unreadable metadata"
		}
	} else {
		status.Detail = "unreadable metadata"
	}
	status.Stale = time.Since(status.StartedAt) > StaleAfter
	return status, nil
}
