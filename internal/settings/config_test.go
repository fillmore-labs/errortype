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

package settings_test

import (
	"flag"
	"path/filepath"
	"strings"
	"testing"

	. "fillmore-labs.com/errortype/internal/settings"
)

func TestConfig_ReadSpec(t *testing.T) {
	t.Parallel()

	cfg := DefaultConfig()
	if err := cfg.ReadSpec(filepath.Join("testdata", "config.yaml")); err != nil {
		t.Fatalf("ReadSpec() error = %v", err)
	}

	if want := OptionNonComparable | OptionNaming | OptionLegacy | OptionStyleCheck |
		OptionStrictIsTarget | OptionStrictIsMethod | OptionUncheckedAssert; cfg.Options != want {
		t.Errorf("Options = %v, want %v", cfg.Options, want)
	}

	if got, want := len(cfg.TypeConfig.UsageOverrides), 3; got != want {
		t.Errorf("UsageOverrides count = %d, want %d", got, want)
	}

	if got, want := len(cfg.WrapperConfig.WrapperOverrides["example.com/a"]), 4; got != want {
		t.Errorf("WrapperOverrides count = %d, want %d", got, want)
	}
}

func TestConfig_CLIFlagOverride(t *testing.T) {
	t.Parallel()

	const yamlContent = `---
naming: true
receivers: false
`

	testCases := [...]struct {
		name string
		args []string
		want Options
	}{
		{
			name: "flag overrides config",
			args: []string{"-naming=false"},
			want: DefaultOptions,
		},
		{
			name: "recommended overrides config",
			args: []string{"-recommended"},
			want: DefaultOptions | RecommendedOptions,
		},
		{
			name: "recommended then flag off",
			args: []string{"-recommended", "-receivers=false"},
			want: DefaultOptions | (RecommendedOptions &^ OptionReceivers),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var spec Spec
			if err := spec.Decode(strings.NewReader(yamlContent)); err != nil {
				t.Fatalf("Decode() error = %v", err)
			}

			cfg := DefaultConfig()
			if err := spec.Apply(cfg); err != nil {
				t.Fatalf("Apply() error = %v", err)
			}

			fs := flag.NewFlagSet("errortype", flag.ContinueOnError)
			cfg.RegisterFlags(fs)

			if err := fs.Parse(tc.args); err != nil {
				t.Fatalf("Parse(%v) error = %v", tc.args, err)
			}

			if cfg.Options != tc.want {
				t.Errorf("Options = %v, want %v", cfg.Options, tc.want)
			}
		})
	}
}
