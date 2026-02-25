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

func TestResolveConfigFile(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	t.Chdir(root)

	for _, d := range []string{"a/b", "inner/sub", "ws/sub", filepath.Join("dirconfig", configName)} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}

	for _, f := range []string{configName, "go.mod", "inner/go.mod", "ws/go.work", "dirconfig/go.mod"} {
		if err := os.WriteFile(f, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	rootCfg := filepath.Join(root, configName)

	tests := []struct {
		name  string
		env   *string
		start string
		want  string
	}{
		{
			name: "finds in cwd",
			want: rootCfg,
		},
		{
			name:  "walks up to go.mod directory",
			start: "a/b",
			want:  rootCfg,
		},
		{
			name:  "stops at go.mod boundary",
			start: "inner/sub",
		},
		{
			name:  "stops at go.work boundary",
			start: "ws/sub",
		},
		{
			name:  "ignores directory named .errortype.yaml",
			start: "dirconfig",
		},
		{
			name: "explicit env path overrides discovery",
			env:  new("custom.yaml"),
			want: "custom.yaml",
		},
		{
			name: "empty env disables discovery",
			env:  new(""),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Chdir(filepath.Join(root, tt.start))

			if tt.env == nil {
				unsetEnv(t, configEnv)
			} else {
				t.Setenv(configEnv, *tt.env)
			}

			if got := resolveConfigFile(); got != tt.want {
				t.Errorf("resolveConfigFile() got %q, want %q", got, tt.want)
			}
		})
	}
}

func unsetEnv(tb testing.TB, key string) {
	tb.Helper()

	prevValue, ok := os.LookupEnv(key)
	if !ok {
		return
	}

	if err := os.Unsetenv(key); err != nil {
		tb.Fatal(err)
	}

	tb.Cleanup(func() {
		_ = os.Setenv(key, prevValue) //nolint:usetesting
	})
}
