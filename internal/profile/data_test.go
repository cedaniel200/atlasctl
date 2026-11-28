package profile

import "testing"

func TestParseProfileFields(t *testing.T) {
	data := []byte(`name: go
description: "Go project"
stack:
  language: "Go"
  runtime: "TBD"
  package_manager: "Go modules"
structure:
  source: "cmd/"
  tests: "."
commands:
  install: "N/A"
  build: "go build ./..."
  run: ""
quality:
  crap_threshold: 6
qa:
  service_name: "N/A"
  app_port: ""
  health_path: ""
  metrics_path: ""
notes: |
  This block is not a field.
`)
	profile, err := Parse(data)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if profile.Name != "go" || profile.Description != "Go project" {
		t.Errorf("name/description = %q/%q", profile.Name, profile.Description)
	}
	if profile.Stack["language"] != "Go" || profile.Stack["package_manager"] != "Go modules" {
		t.Errorf("stack = %v", profile.Stack)
	}
	if profile.Structure["source"] != "cmd/" || profile.Structure["tests"] != "." {
		t.Errorf("structure = %v", profile.Structure)
	}
	if profile.Commands["install"] != "N/A" || profile.Commands["build"] != "go build ./..." {
		t.Errorf("commands = %v", profile.Commands)
	}
	if profile.Quality["crap_threshold"] != "6" {
		t.Errorf("quality = %v", profile.Quality)
	}
	if profile.QA["service_name"] != "N/A" || profile.QA["app_port"] != "" {
		t.Errorf("qa = %v", profile.QA)
	}
}

func TestLoadReportsMissingFile(t *testing.T) {
	if _, exists, err := Load(t.TempDir() + "/missing.yaml"); err != nil || exists {
		t.Errorf("Load(missing) = exists %t, err %v", exists, err)
	}
}
