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
	"os"
	"path/filepath"
	"testing"
)

func TestFindConfigFileFrom(t *testing.T) {
	t.Parallel()

	t.Run("finds in cwd", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		cfg := filepath.Join(dir, defaultConfigName)

		if err := os.WriteFile(cfg, nil, 0o600); err != nil {
			t.Fatal(err)
		}

		if got := findConfigFileFrom(dir); got != cfg {
			t.Errorf("findConfigFileFrom(%q) = %q, want %q", dir, got, cfg)
		}
	})

	t.Run("walks up to go.mod directory", func(t *testing.T) {
		t.Parallel()

		root := t.TempDir()
		cfg := filepath.Join(root, defaultConfigName)
		sub := filepath.Join(root, "a", "b")

		if err := os.MkdirAll(sub, 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/m\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(cfg, nil, 0o600); err != nil {
			t.Fatal(err)
		}

		if got := findConfigFileFrom(sub); got != cfg {
			t.Errorf("findConfigFileFrom(%q) = %q, want %q", sub, got, cfg)
		}
	})

	t.Run("stops at go.mod boundary", func(t *testing.T) {
		t.Parallel()

		outer := t.TempDir()
		inner := filepath.Join(outer, "inner")
		sub := filepath.Join(inner, "sub")

		if err := os.MkdirAll(sub, 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(outer, defaultConfigName), nil, 0o600); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(inner, "go.mod"), []byte("module example.com/inner\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		if got := findConfigFileFrom(sub); got != "" {
			t.Errorf("findConfigFileFrom(%q) = %q, want empty", sub, got)
		}
	})

	t.Run("stops at .git boundary", func(t *testing.T) {
		t.Parallel()

		outer := t.TempDir()
		repo := filepath.Join(outer, "repo")
		sub := filepath.Join(repo, "sub")

		if err := os.MkdirAll(sub, 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.Mkdir(filepath.Join(repo, ".git"), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(outer, defaultConfigName), nil, 0o600); err != nil {
			t.Fatal(err)
		}

		if got := findConfigFileFrom(sub); got != "" {
			t.Errorf("findConfigFileFrom(%q) = %q, want empty", sub, got)
		}
	})

	t.Run("ignores directory named .errortype.yaml", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		if err := os.Mkdir(filepath.Join(dir, defaultConfigName), 0o750); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		if got := findConfigFileFrom(dir); got != "" {
			t.Errorf("findConfigFileFrom(%q) = %q, want empty", dir, got)
		}
	})

	t.Run("returns empty when absent", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/m\n"), 0o600); err != nil {
			t.Fatal(err)
		}

		if got := findConfigFileFrom(dir); got != "" {
			t.Errorf("findConfigFileFrom(%q) = %q, want empty", dir, got)
		}
	})
}

func TestResolveConfigFile(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfg := filepath.Join(dir, defaultConfigName)

	if err := os.WriteFile(cfg, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	getwd := func() (string, error) { return dir, nil }

	testCases := [...]struct {
		name   string
		envVal string
		envSet bool
		want   string
	}{
		{name: "unset falls back to discovery", want: cfg},
		{name: "explicit path overrides discovery", envVal: "custom.yaml", envSet: true, want: "custom.yaml"},
		{name: "empty disables discovery", envVal: "", envSet: true, want: ""},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			lookup := func(key string) (string, bool) {
				if key != configEnvVar || !tc.envSet {
					return "", false
				}

				return tc.envVal, true
			}

			if got := resolveConfigFileWith(lookup, getwd); got != tc.want {
				t.Errorf("resolveConfigFileWith() = %q, want %q", got, tc.want)
			}
		})
	}
}
