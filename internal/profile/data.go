// Package profile reads stack profile data. Profiles are project data, not
// procedure: the engine uses their fields to resolve placeholders.
package profile

import (
	"os"
	"strconv"
	"strings"
)

// Data is the subset of a profile the placeholder resolver needs.
type Data struct {
	Name        string
	Description string
	Stack       map[string]string
	Structure   map[string]string
	Commands    map[string]string
	Quality     map[string]string
	QA          map[string]string
}

// Load reads a profile file. The second result is false when the file does not
// exist; any other read error is returned.
func Load(path string) (Data, bool, error) {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Data{}, false, nil
	}
	if err != nil {
		return Data{}, false, err
	}
	profile, err := Parse(data)
	return profile, true, err
}

// Parse reads the flat fields used by profile.yaml. It deliberately ignores
// nested arrays and block notes: they are not placeholder sources.
func Parse(data []byte) (Data, error) {
	result := Data{
		Stack:     map[string]string{},
		Structure: map[string]string{},
		Commands:  map[string]string{},
		Quality:   map[string]string{},
		QA:        map[string]string{},
	}
	section := ""
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimRight(raw, "\r")
		if strings.TrimSpace(line) == "" || strings.HasPrefix(strings.TrimSpace(line), "#") {
			continue
		}
		indented := strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
		if !indented {
			key, value, ok := splitField(line)
			if !ok {
				section = ""
				continue
			}
			switch key {
			case "name":
				result.Name = parseValue(value)
				section = ""
			case "description":
				result.Description = parseValue(value)
				section = ""
			case "stack", "structure", "commands", "quality", "qa":
				section = key
			default:
				section = ""
			}
			continue
		}
		if section == "" {
			continue
		}
		key, value, ok := splitField(strings.TrimSpace(line))
		if !ok {
			continue
		}
		target := result.section(section)
		target[key] = parseValue(value)
	}
	return result, nil
}

func (d *Data) section(name string) map[string]string {
	switch name {
	case "stack":
		return d.Stack
	case "structure":
		return d.Structure
	case "commands":
		return d.Commands
	case "quality":
		return d.Quality
	default:
		return d.QA
	}
}

func splitField(line string) (string, string, bool) {
	index := strings.Index(line, ":")
	if index < 0 {
		return "", "", false
	}
	return strings.TrimSpace(line[:index]), strings.TrimSpace(line[index+1:]), true
}

func parseValue(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value == "null" || value == "~" {
		return ""
	}
	if value == "|" || value == ">" {
		return ""
	}
	if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
		if unquoted, err := strconv.Unquote(value); err == nil {
			return unquoted
		}
		return value[1 : len(value)-1]
	}
	if len(value) >= 2 && value[0] == '\'' && value[len(value)-1] == '\'' {
		return strings.ReplaceAll(value[1:len(value)-1], "''", "'")
	}
	return value
}
