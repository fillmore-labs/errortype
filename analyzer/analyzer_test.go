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
	"os/exec"
	"path"
	"strings"
	"sync"
	"testing"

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
	overrides := path.Join(testdata, "overrides.yaml")

	tests := [...]struct {
		name     string
		flags    map[string]string
		options  []Option
		patterns []string
	}{
		{"a", nil, []Option{
			WithOverrideFile(overrides),
			WithNaming(true),
			WithStyleCheck(true),
		}, []string{"test/a"}},
		{"a with flags", map[string]string{
			"overrides":   overrides,
			"naming":      "true",
			"style-check": "true",
		}, nil, []string{"test/a"}},
		{"b", nil, []Option{
			WithNaming(true),
			WithStrictIsTarget(true),
			WithStrictIsMethod(true),
			WithUncheckedAssert(true),
			WithCheckUnused(true),
			WithStyleCheck(true),
		}, []string{"test/b", "test/style", "test/main", "test/alias"}},
		{"b with flags", map[string]string{
			"naming":           "true",
			"strict-is-target": "true",
			"strict-is-method": "true",
			"unchecked-assert": "true",
			"check-unused":     "true",
			"style-check":      "true",
		}, nil, []string{"test/b", "test/style", "test/main", "test/alias"}},
		{"c", nil, []Option{WithStyleCheck(false), WithNaming(true)}, []string{"test/c"}},
		{"c with flags", map[string]string{
			"style-check": "false",
			"naming":      "true",
		}, nil, []string{"test/c"}},
		{"comparable", nil, []Option{WithNonComparable(true), WithNaming(true)}, []string{"test/comparable"}},
		{"comparable with flags", map[string]string{
			"non-comparable": "true",
			"naming":         "true",
		}, nil, []string{"test/comparable"}},
		{"wrappers", nil, []Option{WithOverrideFile(overrides)}, []string{"test/wrappers"}},
		{"wrap", nil, nil, []string{"test/wrap"}},
		{"receivers", nil, nil, []string{"test/receivers"}},
		{"go1.27", nil, nil, []string{"test/go127"}},
		{"forms", nil, nil, []string{"test/forms"}},
		{"receivers all", nil, []Option{WithReceivers(true)}, []string{"test/receiversall"}},
		{"receivers all with flags", map[string]string{"receivers": "true"}, nil, []string{"test/receiversall"}},
		{"a with override options", nil, []Option{
			WithOverrides(map[string][]string{
				"pointer":  {"test/a.PointerOverrideError"},
				"value":    {"test/a.ValueOverrideError"},
				"suppress": {"test/a.SuppressOverrideError"},
			}),
			WithNaming(true),
			WithStyleCheck(true),
		}, []string{"test/a"}},
		{"wrappers with options", nil, []Option{
			WithWrappers(map[string][]string{
				"is": {"test/wrappers/vars.Is", "(test/wrappers/iface.Suite).Is"},
				"as": {"test/wrappers/vars.As", "(test/wrappers/iface.Suite).As"},
			}),
		}, []string{"test/wrappers"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a, err := New(tt.options...)
			if err != nil {
				t.Fatalf("Can't build analyzer: %v", err)
			}

			for name, value := range tt.flags {
				if err := a.Flags.Set(name, value); err != nil {
					t.Fatalf("can't set %s to %s: %v", name, value, err)
				}
			}

			analysistest.Run(t, testdata, a, tt.patterns...)
		})
	}
}

func TestFileConfig(t *testing.T) {
	t.Parallel()

	testdata, err := testDir()
	if err != nil {
		t.Fatal(err)
	}

	config := path.Join(testdata, "config.yaml")

	t.Run("config baseline", func(t *testing.T) {
		t.Parallel()

		cfg, err := settings.ReadFileConfig(config)
		if err != nil {
			t.Fatalf("Can't read config: %v", err)
		}

		a, err := New(cfg)
		if err != nil {
			t.Fatalf("Can't build analyzer: %v", err)
		}

		analysistest.Run(t, testdata, a, "test/a")
	})

	t.Run("option overrides config", func(t *testing.T) {
		t.Parallel()

		cfg, err := settings.ReadFileConfig(config)
		if err != nil {
			t.Fatalf("Can't read config: %v", err)
		}

		a, err := New(cfg, WithNaming(false), WithStyleCheck(false))
		if err != nil {
			t.Fatalf("Can't build analyzer: %v", err)
		}

		if err := a.Flags.Set("naming", "true"); err != nil {
			t.Fatalf("can't set naming: %v", err)
		}

		if err := a.Flags.Set("style-check", "true"); err != nil {
			t.Fatalf("can't set style-check: %v", err)
		}

		analysistest.Run(t, testdata, a, "test/a")
	})

	t.Run("missing config returns error", func(t *testing.T) {
		t.Parallel()

		if _, err := settings.ReadFileConfig(path.Join(testdata, "does_not_exist.yaml")); err == nil {
			t.Error("ReadFileConfig() on missing file expected error, got nil")
		}
	})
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
		{"naming", nil, []Option{WithStyleCheck(false), WithNaming(true)}, []string{"test/naming"}},
		{"naming with flags", map[string]string{
			"style-check": "false",
			"naming":      "true",
		}, nil, []string{"test/naming"}},
		{"legacy", nil, []Option{WithLegacy(true)}, []string{"test/legacy"}},
		{"legacy with flags", map[string]string{"legacy": "true"}, nil, []string{"test/legacy"}},
		{"ismethod", nil, []Option{WithLegacy(true)}, []string{"test/ismethod"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a, err := New(tt.options...)
			if err != nil {
				t.Fatalf("Can't build analyzer: %v", err)
			}

			for name, value := range tt.flags {
				if err := a.Flags.Set(name, value); err != nil {
					t.Fatalf("can't set %s to %s: %v", name, value, err)
				}
			}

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
		t.Fatalf("Can't build analyzer: %v", err)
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

var testDir = sync.OnceValues(func() (string, error) {
	testdata := analysistest.TestData()

	cmd := exec.Command("go", "mod", "download")
	cmd.Dir = testdata

	err := cmd.Run()

	return testdata, err
})
