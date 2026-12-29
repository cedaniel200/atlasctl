package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"

	"github.com/cedaniel200/atlasctl/internal/content"
	"github.com/cedaniel200/atlasctl/internal/host"
	"github.com/cedaniel200/atlasctl/internal/plan"
)

// ConfigNote reports what happened to one host configuration file.
type ConfigNote struct {
	Path    string
	Status  string
	Missing []string
	Error   string
}

// integrateHostConfig creates missing host configuration from the bundle
// template and registers it as owned. An existing file is never rewritten; it
// is compared with the template and the missing keys are reported.
func integrateHostConfig(project string, snapshot *content.Snapshot, strategy host.Strategy, bundles []string, owned *[]plan.Owned) ([]ConfigNote, error) {
	if strategy == nil {
		return nil, nil
	}
	var notes []ConfigNote
	for _, target := range strategy.ConfigFiles() {
		templatePath := path.Join(".atlas", "hosts", strategy.ID(), path.Base(target))
		template, templateBundle, found := readSnapshotFile(snapshot, bundles, templatePath)
		absolute := filepath.Join(project, filepath.FromSlash(target))
		existing, err := os.ReadFile(absolute)
		exists := err == nil
		if err != nil && !os.IsNotExist(err) {
			return nil, err
		}
		note := ConfigNote{Path: target}
		if exists {
			note.Status = "preserved"
			if !found {
				note.Error = "no template in the bundle"
			} else {
				missing, compareErr := missingJSONKeys(template, existing)
				if compareErr != nil {
					note.Error = compareErr.Error()
				} else {
					note.Missing = missing
				}
			}
			*owned = append(*owned, plan.Owned{
				Path: target, Bundle: templateBundle, Origin: "host:" + strategy.ID(),
				Data: existing, Seed: true,
			})
			notes = append(notes, note)
			continue
		}
		if !found {
			note.Status = "missing_template"
			notes = append(notes, note)
			continue
		}
		note.Status = "created"
		*owned = append(*owned, plan.Owned{
			Path: target, Bundle: templateBundle, Origin: "host:" + strategy.ID(),
			Data: template, Seed: true,
		})
		notes = append(notes, note)
	}
	sort.Slice(notes, func(i, j int) bool { return notes[i].Path < notes[j].Path })
	return notes, nil
}

func readSnapshotFile(snapshot *content.Snapshot, bundles []string, filePath string) ([]byte, string, bool) {
	for _, id := range bundles {
		if file, ok := snapshot.Read(id, filePath); ok {
			return file.Data, id, true
		}
	}
	for _, bundle := range snapshot.Bundles() {
		if file, ok := snapshot.Read(bundle.ID, filePath); ok {
			return file.Data, bundle.ID, true
		}
	}
	return nil, "", false
}

func missingJSONKeys(template, existing []byte) ([]string, error) {
	var wanted map[string]any
	if err := json.Unmarshal(template, &wanted); err != nil {
		return nil, fmt.Errorf("template is not valid JSON")
	}
	var current map[string]any
	if err := json.Unmarshal(existing, &current); err != nil {
		return nil, fmt.Errorf("existing configuration is not valid JSON")
	}
	var missing []string
	collectMissingKeys("", wanted, current, &missing)
	sort.Strings(missing)
	return missing, nil
}

func collectMissingKeys(prefix string, wanted, current map[string]any, missing *[]string) {
	for key, value := range wanted {
		keyPath := key
		if prefix != "" {
			keyPath = prefix + "." + key
		}
		currentValue, ok := current[key]
		if !ok {
			*missing = append(*missing, keyPath)
			continue
		}
		wantedMap, wantedIsMap := value.(map[string]any)
		currentMap, currentIsMap := currentValue.(map[string]any)
		if wantedIsMap {
			if !currentIsMap {
				*missing = append(*missing, keyPath)
				continue
			}
			collectMissingKeys(keyPath, wantedMap, currentMap, missing)
		}
	}
}
