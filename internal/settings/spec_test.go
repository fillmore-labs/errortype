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
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	typesresult "fillmore-labs.com/errortype/internal/detecttypes/result"
	wrappersresult "fillmore-labs.com/errortype/internal/detectwrappers/result"
	detect "fillmore-labs.com/errortype/internal/detectwrappers/wrappers"
	"fillmore-labs.com/errortype/internal/qualname"
	. "fillmore-labs.com/errortype/internal/settings"
	"fillmore-labs.com/errortype/internal/settings/types"
	"fillmore-labs.com/errortype/internal/settings/wrappers"
)

//go:embed testdata/config.yaml
var sampleConfig string

func TestSpec_Decode(t *testing.T) {
	t.Parallel()

	sortWrappers := cmpopts.SortSlices(detect.ExplicitWrapper.Compare)

	tests := [...]struct {
		name          string
		yaml          string
		wantOptions   Options
		wantOverrides types.UsageOverrides
		wantWrappers  wrappers.WrapperOverrides
	}{
		{
			name: "full",
			yaml: sampleConfig,
			wantOptions: OptionNonComparable | OptionNaming | OptionLegacy | OptionStyleCheck |
				OptionStrictIsTarget | OptionStrictIsMethod | OptionUncheckedAssert,
			wantOverrides: types.UsageOverrides{
				{Path: "example.com/a", Name: "PointerError"}:  typesresult.Pointer,
				{Path: "example.com/a", Name: "ValueError"}:    typesresult.Value,
				{Path: "example.com/a", Name: "SuppressError"}: typesresult.Suppress,
			},
			wantWrappers: wrappers.WrapperOverrides{
				"example.com/a": {
					{LocalFunc: qualname.LocalFunc{Name: "Is"}, Type: wrappersresult.WrapperIs},
					{LocalFunc: qualname.LocalFunc{Receiver: "Suite", Name: "As"}, Type: wrappersresult.WrapperAs},
					{LocalFunc: qualname.LocalFunc{Name: "AsType"}, Type: wrappersresult.WrapperAsType},
					{LocalFunc: qualname.LocalFunc{Name: "Errorf"}, Type: wrappersresult.WrapperErrorf},
				},
			},
		},
		{
			name:        "recommended with disable",
			yaml:        "---\nrecommended: true\nnaming: false\n",
			wantOptions: DefaultOptions | (RecommendedOptions &^ OptionNaming),
		},
		{
			name:        "empty",
			yaml:        "",
			wantOptions: DefaultOptions,
		},
		{
			name: "inconsistent ignored",
			yaml: `---
overrides:
  pointer:
    - example.com/a.PointerError
inconsistent:
  - example.com/a.InconsistentError
`,
			wantOptions: DefaultOptions,
			wantOverrides: types.UsageOverrides{
				{Path: "example.com/a", Name: "PointerError"}: typesresult.Pointer,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var spec Spec
			if err := spec.Decode(strings.NewReader(tt.yaml)); err != nil {
				t.Fatalf("Decode() error = %v", err)
			}

			cfg := DefaultConfig()
			if err := spec.Apply(cfg); err != nil {
				t.Fatalf("Apply() error = %v", err)
			}

			if cfg.Options != tt.wantOptions {
				t.Errorf("Options = %v, want %v", cfg.Options, tt.wantOptions)
			}

			if diff := cmp.Diff(tt.wantOverrides, cfg.TypeConfig.UsageOverrides); diff != "" {
				t.Errorf("UsageOverrides mismatch (-want +got):\n%s", diff)
			}

			if diff := cmp.Diff(tt.wantWrappers, cfg.WrapperConfig.WrapperOverrides, sortWrappers); diff != "" {
				t.Errorf("WrapperOverrides mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestSpec_Decode_Invalid(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name string
		yaml string
	}{
		{name: "unknown field", yaml: "namming: true\n"},
		{name: "invalid override type", yaml: "overrides:\n  pointer:\n    - a.\n"},
		{name: "unknown override kind", yaml: "overrides:\n  inconsistent:\n    - a.Err\n"},
		{name: "override kind not configurable", yaml: "overrides:\n  undecided:\n    - a.Err\n"},
		{name: "unknown wrapper kind", yaml: "wrappers:\n  iss:\n    - a.Fn\n"},
		{name: "wrapper kind not configurable", yaml: "wrappers:\n  unwrap:\n    - a.Fn\n"},
		{name: "unknown kind without entries", yaml: "overrides:\n  pointers: []\n"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var spec Spec
			if err := spec.Decode(strings.NewReader(tt.yaml)); err == nil {
				t.Error("Decode() expected error, got nil")
			}
		})
	}
}

func TestReadSpec(t *testing.T) {
	t.Parallel()

	t.Run("valid file", func(t *testing.T) {
		t.Parallel()

		spec, err := ReadSpec(filepath.Join("testdata", "config.yaml"))
		if err != nil {
			t.Fatalf("ReadSpec() error = %v", err)
		}

		cfg := DefaultConfig()
		if err := spec.Apply(cfg); err != nil {
			t.Fatalf("Apply() error = %v", err)
		}

		if got, want := cfg.Options, OptionNonComparable|OptionNaming|OptionLegacy|OptionStyleCheck|
			OptionStrictIsTarget|OptionStrictIsMethod|OptionUncheckedAssert; got != want {
			t.Errorf("Options = %v, want %v", got, want)
		}
	})

	t.Run("empty filename", func(t *testing.T) {
		t.Parallel()

		spec, err := ReadSpec("")
		if err != nil {
			t.Fatalf(`ReadSpec("") error = %v`, err)
		}

		if !spec.IsZero() {
			t.Errorf(`ReadSpec("").IsZero() = false, want true`)
		}

		cfg := DefaultConfig()
		if err := spec.Apply(cfg); err != nil {
			t.Fatalf("Apply() error = %v", err)
		}

		if cfg.Options != DefaultOptions {
			t.Errorf("Options = %v, want %v", cfg.Options, DefaultOptions)
		}
	})

	t.Run("missing file", func(t *testing.T) {
		t.Parallel()

		path := filepath.Join(t.TempDir(), "missing.yaml")
		if _, err := ReadSpec(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("ReadSpec(%q) error = %v, want %v", path, err, os.ErrNotExist)
		}
	})
}

func TestSpec_RecommendedFalseNoOp(t *testing.T) {
	t.Parallel()

	var spec Spec
	if err := spec.Decode(strings.NewReader("---\nrecommended: false\n")); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	cfg := DefaultConfig()
	cfg.Options.Set(RecommendedOptions, true)

	if err := spec.Apply(cfg); err != nil {
		t.Fatalf("Apply() error = %v", err)
	}

	if got, want := cfg.Options, DefaultOptions|RecommendedOptions; got != want {
		t.Errorf("Options = %v, want %v", got, want)
	}
}

func TestSpec_AllBoolOptionsRoundTrip(t *testing.T) {
	t.Parallel()

	for i := range NumOptions {
		opt := Options(1 << i)
		name := opt.String()

		t.Run(name, func(t *testing.T) {
			t.Parallel()

			cfg := DefaultConfig()

			for _, val := range [...]bool{false, true} {
				yamlContent := fmt.Sprintf("---\n%s: %t\n", name, val)

				var spec Spec
				if err := spec.Decode(strings.NewReader(yamlContent)); err != nil {
					t.Fatalf("Decode(%t) error = %v", val, err)
				}

				cfg.Options.Set(opt, !val)

				if err := spec.Apply(cfg); err != nil {
					t.Fatalf("Apply(%t) error = %v", val, err)
				}

				if got, want := cfg.Options.Has(opt), val; got != want {
					t.Errorf("Apply(%t): Options.Has(%s) = %t, want %t", val, name, got, want)
				}
			}
		})
	}
}

func TestSpec_Encode(t *testing.T) {
	t.Parallel()

	in := Spec{
		Overrides: map[typesresult.ErrorType][]qualname.Type{
			typesresult.Pointer: {{Path: "my/pkg", Name: "PointerErr"}},
			typesresult.Value:   {{Path: "my/pkg", Name: "ValueErr"}},
		},
		Inconsistent: []qualname.Type{{Path: "my/pkg", Name: "InconsistentErr"}},
	}

	var buf bytes.Buffer
	if err := in.Encode(t.Context(), &buf, "Overrides for my/pkg"); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}

	const want = `---
# Overrides for my/pkg
overrides:
  pointer:
    - my/pkg.PointerErr
  value:
    - my/pkg.ValueErr
inconsistent:
  - my/pkg.InconsistentErr
`

	if got := buf.String(); got != want {
		t.Errorf("Encode() =\n%s\nwant:\n%s", got, want)
	}

	var decoded Spec
	if err := decoded.Decode(&buf); err != nil {
		t.Fatalf("Decode() round-trip error = %v", err)
	}

	cfg := DefaultConfig()
	if err := decoded.Apply(cfg); err != nil {
		t.Fatalf("Apply() round-trip error = %v", err)
	}

	if got := cfg.TypeConfig.UsageOverrides[qualname.Type{Path: "my/pkg", Name: "PointerErr"}]; got != typesresult.Pointer {
		t.Errorf("Round-trip Pointer = %v, want %v", got, typesresult.Pointer)
	}

	if got := cfg.TypeConfig.UsageOverrides[qualname.Type{Path: "my/pkg", Name: "ValueErr"}]; got != typesresult.Value {
		t.Errorf("Round-trip Value = %v, want %v", got, typesresult.Value)
	}

	if got, wantLen := len(cfg.TypeConfig.UsageOverrides), 2; got != wantLen {
		t.Errorf("Round-trip len(UsageOverrides) = %d, want %d: %v", got, wantLen, cfg.TypeConfig.UsageOverrides)
	}

	t.Run("inconsistent only omits overrides", func(t *testing.T) {
		t.Parallel()

		var incBuf bytes.Buffer
		if err := (Spec{
			Inconsistent: []qualname.Type{{Path: "my/pkg", Name: "InconsistentErr"}},
		}).Encode(t.Context(), &incBuf, "Overrides for my/pkg"); err != nil {
			t.Fatalf("Encode() error = %v", err)
		}

		const wantInc = `---
# Overrides for my/pkg
inconsistent:
  - my/pkg.InconsistentErr
`
		if got := incBuf.String(); got != wantInc {
			t.Errorf("Encode() =\n%s\nwant:\n%s", got, wantInc)
		}

		var incSpec Spec
		if err := incSpec.Decode(&incBuf); err != nil {
			t.Fatalf("Decode() round-trip error = %v", err)
		}

		incCfg := DefaultConfig()
		if err := incSpec.Apply(incCfg); err != nil {
			t.Fatalf("Apply() round-trip error = %v", err)
		}

		if got := len(incCfg.TypeConfig.UsageOverrides); got != 0 {
			t.Errorf("Round-trip len(UsageOverrides) = %d, want 0: %v", got, incCfg.TypeConfig.UsageOverrides)
		}
	})
}

func TestSpec_Empty(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name string
		spec Spec
		want bool
	}{
		{name: "zero", spec: Spec{}, want: true},
		{name: "recommended", spec: Spec{Recommended: true}, want: false},
		{name: "bool option false", spec: Spec{Naming: new(false)}, want: false},
		{
			name: "empty override slice",
			spec: Spec{Overrides: map[typesresult.ErrorType][]qualname.Type{typesresult.Pointer: nil}},
			want: true,
		},
		{
			name: "non-empty override",
			spec: Spec{Overrides: map[typesresult.ErrorType][]qualname.Type{typesresult.Pointer: {{Path: "a", Name: "E"}}}},
			want: false,
		},
		{
			name: "empty wrapper slice",
			spec: Spec{Wrappers: map[wrappersresult.WrapperType][]qualname.Func{wrappersresult.WrapperIs: nil}},
			want: true,
		},
		{
			name: "non-empty wrapper",
			spec: Spec{Wrappers: map[wrappersresult.WrapperType][]qualname.Func{wrappersresult.WrapperIs: {{Path: "a", LocalFunc: qualname.LocalFunc{Name: "Is"}}}}},
			want: false,
		},
		{
			name: "inconsistent",
			spec: Spec{Inconsistent: []qualname.Type{{Path: "a", Name: "E"}}},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.spec.IsZero(); got != tt.want {
				t.Errorf("IsZero() = %t, want %t", got, tt.want)
			}
		})
	}
}
