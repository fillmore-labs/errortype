// Copyright 2025 Oliver Eikemeier. All Rights Reserved.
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

package analyzer_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/analysistest"

	. "fillmore-labs.com/errortype/analyzer"
	"fillmore-labs.com/errortype/internal/settings"
)

func TestAnalyzer(t *testing.T) {
	t.Parallel()

	testdata, err := testDir()
	if err != nil {
		t.Fatal(err)
	}

	overrides := filepath.Join(testdata, "overrides.yaml")

	tests := [...]struct {
		name     string
		flags    map[string]string
		options  []Option
		patterns []string
	}{
		{
			name: "a",
			options: []Option{
				WithOverrideFile(overrides),
				WithNaming(true),
				WithStyleCheck(true),
			},
			patterns: []string{"test/a"},
		},
		{
			name: "a with flags",
			flags: map[string]string{
				"overrides":   overrides,
				"naming":      "true",
				"style-check": "true",
			},
			patterns: []string{"test/a"},
		},
		{
			name: "b",
			options: []Option{
				WithNaming(true),
				WithStrictIsTarget(true),
				WithStrictIsMethod(true),
				WithUncheckedAssert(true),
				WithCheckUnused(true),
				WithStyleCheck(true),
			},
			patterns: []string{"test/b", "test/style", "test/main", "test/alias"},
		},
		{
			name: "b with flags",
			flags: map[string]string{
				"naming":           "true",
				"strict-is-target": "true",
				"strict-is-method": "true",
				"unchecked-assert": "true",
				"check-unused":     "true",
				"style-check":      "true",
			},
			patterns: []string{"test/b", "test/style", "test/main", "test/alias"},
		},
		{
			name:     "c",
			options:  []Option{WithStyleCheck(false), WithNaming(true)},
			patterns: []string{"test/c"},
		},
		{
			name: "c with flags",
			flags: map[string]string{
				"style-check": "false",
				"naming":      "true",
			},
			patterns: []string{"test/c"},
		},
		{
			name:     "comparable",
			options:  []Option{WithNonComparable(true), WithNaming(true)},
			patterns: []string{"test/comparable"},
		},
		{
			name: "comparable with flags",
			flags: map[string]string{
				"non-comparable": "true",
				"naming":         "true",
			},
			patterns: []string{"test/comparable"},
		},
		{
			name:     "wrappers",
			options:  []Option{WithOverrideFile(overrides)},
			patterns: []string{"test/wrappers"},
		},
		{
			name:     "wrap",
			patterns: []string{"test/wrap"},
		},
		{
			name:     "receivers",
			patterns: []string{"test/receivers"},
		},
		{
			name:     "go1.27",
			patterns: []string{"test/go127"},
		},
		{
			name:     "forms",
			patterns: []string{"test/forms"},
		},
		{
			name:     "receivers all",
			options:  []Option{WithReceivers(true)},
			patterns: []string{"test/receiversall"},
		},
		{
			name:     "receivers all with flags",
			flags:    map[string]string{"receivers": "true"},
			patterns: []string{"test/receiversall"},
		},
		{
			name: "a with override options",
			options: []Option{
				WithOverrides(map[string][]string{
					"pointer":  {"test/a.PointerOverrideError"},
					"value":    {"test/a.ValueOverrideError"},
					"suppress": {"test/a.SuppressOverrideError"},
				}),
				WithNaming(true),
				WithStyleCheck(true),
			},
			patterns: []string{"test/a"},
		},
		{
			name: "wrappers with options",
			options: []Option{
				WithWrappers(map[string][]string{
					"is": {"test/wrappers/vars.Is", "(test/wrappers/iface.Suite).Is"},
					"as": {"test/wrappers/vars.As", "(test/wrappers/iface.Suite).As"},
				}),
			},
			patterns: []string{"test/wrappers"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a, err := New(tt.options...)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			setFlags(t, a, tt.flags)

			analysistest.Run(t, testdata, a, tt.patterns...)
		})
	}
}

func TestOverrides(t *testing.T) {
	t.Parallel()

	testdata, err := testDir()
	if err != nil {
		t.Fatal(err)
	}

	config := filepath.Join(testdata, "config.yaml")

	spec, err := settings.ReadSpec(config)
	if err != nil {
		t.Fatalf("ReadSpec(%q) error = %v", config, err)
	}

	f, err := os.Open(config)
	if err != nil {
		t.Fatalf("Open(%q) error = %v", config, err)
	}

	configOpt := WithConfig(f)
	_ = f.Close()

	tests := [...]struct {
		name      string
		options   []Option
		wantFlags map[string]string
		flags     map[string]string
	}{
		{
			name:    "spec option",
			options: []Option{spec},
		},
		{
			name:    "override file",
			options: []Option{WithOverrideFile(config)},
		},
		{
			name:    "config reader after close",
			options: []Option{configOpt},
		},
		{
			name:      "option overrides config",
			options:   []Option{configOpt, WithNaming(false), WithStyleCheck(false)},
			wantFlags: map[string]string{"naming": "false", "style-check": "false"},
			flags:     map[string]string{"naming": "true", "style-check": "true"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a, err := New(tt.options...)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			for name, want := range tt.wantFlags {
				fl := a.Flags.Lookup(name)
				if fl == nil {
					t.Fatalf("Flags.Lookup(%q) = nil, want %q", name, want)
				}

				if got := fl.Value.String(); got != want {
					t.Errorf("flag %q = %q, want %q", name, got, want)
				}
			}

			setFlags(t, a, tt.flags)

			analysistest.Run(t, testdata, a, "test/a")
		})
	}
}

func TestWithOverrideFile_Missing(t *testing.T) {
	t.Parallel()

	missing := filepath.Join(t.TempDir(), "does_not_exist.yaml")
	if _, err := New(WithOverrideFile(missing)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("New(WithOverrideFile(%q)) error = %v, want %v", missing, err, os.ErrNotExist)
	}
}

func TestAnalyzerFix(t *testing.T) {
	t.Parallel()

	testdata, err := testDir()
	if err != nil {
		t.Fatal(err)
	}

	tests := [...]struct {
		name     string
		flags    map[string]string
		options  []Option
		patterns []string
	}{
		{
			name:     "naming",
			options:  []Option{WithStyleCheck(false), WithNaming(true)},
			patterns: []string{"test/naming"},
		},
		{
			name: "naming with flags",
			flags: map[string]string{
				"style-check": "false",
				"naming":      "true",
			},
			patterns: []string{"test/naming"},
		},
		{
			name:     "legacy",
			options:  []Option{WithLegacy(true)},
			patterns: []string{"test/legacy"},
		},
		{
			name:     "legacy with flags",
			flags:    map[string]string{"legacy": "true"},
			patterns: []string{"test/legacy"},
		},
		{
			name:     "ismethod",
			options:  []Option{WithLegacy(true)},
			patterns: []string{"test/ismethod"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a, err := New(tt.options...)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}

			setFlags(t, a, tt.flags)

			analysistest.RunWithSuggestedFixes(t, testdata, a, tt.patterns...)
		})
	}
}

func TestAssertionsRelated(t *testing.T) {
	t.Parallel()

	testdata, err := testDir()
	if err != nil {
		t.Fatal(err)
	}

	a, err := New()
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	results := analysistest.Run(t, testdata, a, "test/assertions")

	var found int

	for _, r := range results {
		for _, d := range r.Diagnostics {
			if !strings.Contains(d.Message, "(et:cfl)") {
				continue
			}

			found++

			if len(d.Related) != 1 || !d.Related[0].Pos.IsValid() || d.Related[0].Pos == d.Pos {
				t.Errorf("Related = %+v for %q (pos %v), want single valid related pos != %v",
					d.Related, d.Message, d.Pos, d.Pos)
			}
		}
	}

	if found == 0 {
		t.Error("expected at least one (et:cfl) diagnostic")
	}
}

func setFlags(tb testing.TB, a *analysis.Analyzer, flags map[string]string) {
	tb.Helper()

	for name, value := range flags {
		if err := a.Flags.Set(name, value); err != nil {
			tb.Fatalf("Flags.Set(%q, %q) error = %v", name, value, err)
		}
	}
}

var testDir = sync.OnceValues(func() (string, error) {
	testdata := analysistest.TestData()

	cmd := exec.Command("go", "mod", "download")
	cmd.Dir = testdata

	err := cmd.Run()

	return testdata, err
})
