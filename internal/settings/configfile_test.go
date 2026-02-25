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

package settings

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	typesresult "fillmore-labs.com/errortype/internal/detecttypes/result"
	"fillmore-labs.com/errortype/internal/qualname"
)

func TestReadConfig_Full(t *testing.T) {
	t.Parallel()

	const yamlContent = `---
recommended: true
non-comparable: true
naming: true
legacy: true
receivers: false
style-check: true
strict-is-target: true
strict-is-method: true
unchecked-assert: true
check-unused: false
prefix-filter: false
generated: false
overrides:
  pointer:
    - example.com/a.PointerError
  value:
    - example.com/a.ValueError
  suppress:
    - example.com/a.SuppressError
wrappers:
  is:
    - example.com/a.Is
  as:
    - (example.com/a.Suite).As
  astype:
    - example.com/a.AsType
  errorf:
    - example.com/a.Errorf
`

	fc, err := readFileConfig(t.Context(), strings.NewReader(yamlContent))
	if err != nil {
		t.Fatalf("readFileConfig() error = %v", err)
	}

	cfg := DefaultConfig()
	if err := fc.Apply(cfg); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}

	if wantOptions := OptionNonComparable | OptionNaming | OptionLegacy | OptionStyleCheck |
		OptionStrictIsTarget | OptionStrictIsMethod | OptionUncheckedAssert; cfg.Options != wantOptions {
		t.Errorf("Options = %v, want %v", cfg.Options, wantOptions)
	}

	ptrKey := qualname.Type{Path: "example.com/a", Name: "PointerError"}
	if got := cfg.TypeConfig.UsageOverrides[ptrKey]; got != typesresult.Pointer {
		t.Errorf("Pointer override = %v, want %v", got, typesresult.Pointer)
	}

	valKey := qualname.Type{Path: "example.com/a", Name: "ValueError"}
	if got := cfg.TypeConfig.UsageOverrides[valKey]; got != typesresult.Value {
		t.Errorf("Value override = %v, want %v", got, typesresult.Value)
	}

	supKey := qualname.Type{Path: "example.com/a", Name: "SuppressError"}
	if got := cfg.TypeConfig.UsageOverrides[supKey]; got != typesresult.Suppress {
		t.Errorf("Suppress override = %v, want %v", got, typesresult.Suppress)
	}

	if got := cfg.WrapperConfig.WrapperOverrides["example.com/a"]; len(got) != 4 {
		t.Errorf("WrapperOverrides count = %d, want 4", len(got))
	}
}

func TestReadConfig_RecommendedWithDisable(t *testing.T) {
	t.Parallel()

	const yamlContent = `---
recommended: true
naming: false
`

	fc, err := readFileConfig(t.Context(), strings.NewReader(yamlContent))
	if err != nil {
		t.Fatalf("readFileConfig() error = %v", err)
	}

	cfg := DefaultConfig()
	if err := fc.Apply(cfg); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}

	if want := DefaultOptions | (RecommendedOptions &^ OptionNaming); cfg.Options != want {
		t.Errorf("Options = %v, want %v", cfg.Options, want)
	}
}

func TestReadConfig_EmptyAndErrors(t *testing.T) {
	t.Parallel()

	t.Run("empty reader", func(t *testing.T) {
		t.Parallel()

		fc, err := readFileConfig(t.Context(), strings.NewReader(""))
		if err != nil {
			t.Fatalf("readFileConfig() on empty reader error = %v", err)
		}

		cfg := DefaultConfig()
		if err := fc.Apply(cfg); err != nil {
			t.Fatalf("Apply() error = %v", err)
		}

		if cfg.Options != DefaultOptions {
			t.Errorf("Options = %v, want %v", cfg.Options, DefaultOptions)
		}
	})

	t.Run("empty filename", func(t *testing.T) {
		t.Parallel()

		fc, err := ReadFileConfig("")
		if err != nil {
			t.Fatalf("ReadFileConfig(\"\") error = %v", err)
		}

		cfg := DefaultConfig()
		if err := fc.Apply(cfg); err != nil {
			t.Fatalf("Apply() error = %v", err)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		t.Parallel()

		if _, err := ReadFileConfig(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
			t.Error("ReadFileConfig() on missing file expected error, got nil")
		}
	})

	t.Run("unknown field", func(t *testing.T) {
		t.Parallel()

		if _, err := readFileConfig(t.Context(), strings.NewReader("namming: true\n")); err == nil {
			t.Error("readFileConfig() on unknown field expected error, got nil")
		}
	})

	t.Run("invalid override type", func(t *testing.T) {
		t.Parallel()

		if _, err := readFileConfig(t.Context(), strings.NewReader("overrides:\n  pointer:\n    - a.\n")); err == nil {
			t.Error("readFileConfig() on invalid type name expected error, got nil")
		}
	})

	t.Run("invalid wrapper type", func(t *testing.T) {
		t.Parallel()

		if _, err := readFileConfig(t.Context(), strings.NewReader("wrappers:\n  unknown:\n    - a.Fn\n")); err == nil {
			t.Error("readFileConfig() on invalid wrapper type expected error, got nil")
		}
	})
}

func TestReadConfig_CLIFlagOverride(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	cfgPath := filepath.Join(dir, ".errortype.yaml")

	const yamlContent = `---
naming: true
receivers: false
`

	if err := os.WriteFile(cfgPath, []byte(yamlContent), 0o600); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}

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

			fc, err := ReadFileConfig(cfgPath)
			if err != nil {
				t.Fatalf("ReadFileConfig() error = %v", err)
			}

			cfg := DefaultConfig()
			if err := fc.Apply(cfg); err != nil {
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
