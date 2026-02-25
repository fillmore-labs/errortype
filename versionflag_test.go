// Copyright 2026 Oliver Eikemeier. All Rights Reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFormatVersion_Short(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	exePath := filepath.Join(dir, "errortype")
	missingCfg := filepath.Join(dir, defaultConfigName)

	got, err := formatVersion("true", exePath, "(devel)", "go1.27.4", missingCfg)
	if err != nil {
		t.Fatalf("formatVersion(\"true\", %q, ...) unexpected error: %v", missingCfg, err)
	}

	if want := "errortype version (devel) built with go1.27.4"; got != want {
		t.Errorf("formatVersion(\"true\", ...) got %q, want %q", got, want)
	}
}

func TestFormatVersion_FullErrors(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	exePath := writeTestFile(t, dir, "errortype", "fake-binary")

	tests := []struct {
		name    string
		exePath string
		cfgPath string
		wantErr error
	}{
		{
			name:    "missing config",
			exePath: exePath,
			cfgPath: filepath.Join(dir, defaultConfigName),
			wantErr: os.ErrNotExist,
		},
		{
			name:    "missing executable",
			exePath: filepath.Join(dir, "nonexistent"),
			cfgPath: "",
			wantErr: os.ErrNotExist,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got, err := formatVersion("full", tt.exePath, "(devel)", "go1.27.4", tt.cfgPath); !errors.Is(err, tt.wantErr) {
				t.Fatalf("formatVersion(\"full\", %q, %q) error got %v, want %v (output %q)",
					tt.exePath, tt.cfgPath, err, tt.wantErr, got)
			}
		})
	}
}

func TestFormatVersion_FullBuildID(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	exePath := writeTestFile(t, dir, "errortype", "fake-binary")

	tests := []struct {
		name    string
		cfgPath string
	}{
		{name: "no config", cfgPath: ""},
		{name: "empty config", cfgPath: writeTestFile(t, dir, "empty.yaml", "")},
		{name: "naming true", cfgPath: writeTestFile(t, dir, "true.yaml", "naming: true\n")},
		{name: "naming false", cfgPath: writeTestFile(t, dir, "false.yaml", "naming: false\n")},
	}

	const wantPrefix = "errortype version (devel) built with go1.27.4 buildID="

	seen := make(map[string]string, len(tests))

	for _, tt := range tests {

		got, err := formatVersion("full", exePath, "(devel)", "go1.27.4", tt.cfgPath)
		if err != nil {
			t.Fatalf("%s: formatVersion(\"full\", %q, ...) unexpected error: %v", tt.name, tt.cfgPath, err)
		}

		id, ok := strings.CutPrefix(got, wantPrefix)
		if !ok || id == "" || strings.ContainsAny(id, " \t\n/") {
			t.Errorf("%s: formatVersion(\"full\", %q, ...) got %q, want prefix %q with non-empty single-token buildID",
				tt.name, tt.cfgPath, got, wantPrefix)

			continue
		}

		if prev, dup := seen[id]; dup {
			t.Errorf("%s: buildID %q collides with %q", tt.name, id, prev)
		}

		seen[id] = tt.name
	}
}

func writeTestFile(t *testing.T, dir, name, content string) string {
	t.Helper()

	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile(%q) failed: %v", p, err)
	}

	return p
}
