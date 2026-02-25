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
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/goccy/go-yaml"

	typesresult "fillmore-labs.com/errortype/internal/detecttypes/result"
	wrappersresult "fillmore-labs.com/errortype/internal/detectwrappers/result"
	"fillmore-labs.com/errortype/internal/qualname"
)

// FileConfig defines configuration settings loaded from YAML.
type FileConfig struct {
	Recommended     *bool                                          `json:"recommended,omitzero"      yaml:"recommended,omitempty"`
	NonComparable   *bool                                          `json:"non-comparable,omitzero"   yaml:"non-comparable,omitempty"`
	Naming          *bool                                          `json:"naming,omitzero"           yaml:"naming,omitempty"`
	Legacy          *bool                                          `json:"legacy,omitzero"           yaml:"legacy,omitempty"`
	Receivers       *bool                                          `json:"receivers,omitzero"        yaml:"receivers,omitempty"`
	StyleCheck      *bool                                          `json:"style-check,omitzero"      yaml:"style-check,omitempty"`
	StrictIsTarget  *bool                                          `json:"strict-is-target,omitzero" yaml:"strict-is-target,omitempty"`
	StrictIsMethod  *bool                                          `json:"strict-is-method,omitzero" yaml:"strict-is-method,omitempty"`
	UncheckedAssert *bool                                          `json:"unchecked-assert,omitzero" yaml:"unchecked-assert,omitempty"`
	CheckUnused     *bool                                          `json:"check-unused,omitzero"     yaml:"check-unused,omitempty"`
	PrefixFilter    *bool                                          `json:"prefix-filter,omitzero"    yaml:"prefix-filter,omitempty"`
	Generated       *bool                                          `json:"generated,omitzero"        yaml:"generated,omitempty"`
	Overrides       Overrides                                      `json:"overrides,omitzero"        yaml:"overrides,omitempty"`
	Wrappers        map[wrappersresult.WrapperType][]qualname.Func `json:"wrappers,omitzero"         yaml:"wrappers,omitempty"`
}

// Overrides defines overrides for error types, given as fully qualified type names.
type Overrides struct {
	// Types that should be treated as pointer errors.
	Pointer []qualname.Type `json:"pointer,omitempty" yaml:"pointer,omitempty"`

	// Types that should be treated as value errors.
	Value []qualname.Type `json:"value,omitempty" yaml:"value,omitempty"`

	// Types for which error type checks should be suppressed.
	Suppress []qualname.Type `json:"suppress,omitempty" yaml:"suppress,omitempty"`
}

// ReadFileConfig reads analyzer configuration, overrides, and wrappers from the specified YAML file.
// If fileName is empty, an empty [FileConfig] is returned.
func ReadFileConfig(fileName string) (*FileConfig, error) {
	if fileName == "" {
		return &FileConfig{}, nil
	}

	f, err := os.Open(filepath.Clean(fileName))
	if err != nil {
		return nil, fmt.Errorf("can't open config file %s: %w", fileName, err)
	}
	defer f.Close()

	cfg, err := readFileConfig(context.Background(), f)
	if err != nil {
		return nil, fmt.Errorf("can't read config file %s: %w", fileName, err)
	}

	return cfg, nil
}

func readFileConfig(ctx context.Context, r io.Reader) (*FileConfig, error) {
	dec := yaml.NewDecoder(r, yaml.DisallowUnknownField())

	var cfg FileConfig
	if err := dec.DecodeContext(ctx, &cfg); err != nil {
		if errors.Is(err, io.EOF) {
			return &FileConfig{}, nil
		}

		return nil, fmt.Errorf("error parsing config file: %w", err)
	}

	return &cfg, nil
}

func (f *FileConfig) boolOptions() [11]struct {
	val  *bool
	mask Options
} {
	return [...]struct {
		val  *bool
		mask Options
	}{
		{val: f.NonComparable, mask: OptionNonComparable},
		{val: f.Naming, mask: OptionNaming},
		{val: f.Legacy, mask: OptionLegacy},
		{val: f.Receivers, mask: OptionReceivers},
		{val: f.StyleCheck, mask: OptionStyleCheck},
		{val: f.StrictIsTarget, mask: OptionStrictIsTarget},
		{val: f.StrictIsMethod, mask: OptionStrictIsMethod},
		{val: f.UncheckedAssert, mask: OptionUncheckedAssert},
		{val: f.CheckUnused, mask: OptionCheckUnused},
		{val: f.PrefixFilter, mask: OptionPrefixFilter},
		{val: f.Generated, mask: OptionGenerated},
	}
}

// Apply applies the file configuration to [Config].
func (f *FileConfig) Apply(o *Config) error {
	if f.Recommended != nil && *f.Recommended {
		o.Options.Set(RecommendedOptions, true)
	}

	for _, opt := range f.boolOptions() {
		if opt.val != nil {
			o.Options.Set(opt.mask, *opt.val)
		}
	}

	overrides := make(map[typesresult.ErrorType][]qualname.Type, 3)

	if len(f.Overrides.Pointer) > 0 {
		overrides[typesresult.Pointer] = f.Overrides.Pointer
	}

	if len(f.Overrides.Value) > 0 {
		overrides[typesresult.Value] = f.Overrides.Value
	}

	if len(f.Overrides.Suppress) > 0 {
		overrides[typesresult.Suppress] = f.Overrides.Suppress
	}

	o.TypeConfig.AddOverrides(overrides)
	o.WrapperConfig.AddWrappers(f.Wrappers)

	return nil
}

// LogAttr returns a [slog.Attr] describing the configured fields.
func (f *FileConfig) LogAttr() slog.Attr {
	var attrs []slog.Attr

	if f.Recommended != nil {
		attrs = append(attrs, slog.Bool("recommended", *f.Recommended))
	}

	for _, opt := range f.boolOptions() {
		if opt.val != nil {
			attrs = append(attrs, slog.Bool(opt.mask.String(), *opt.val))
		}
	}

	if ov := f.Overrides.logAttr(); ov.Key != "" {
		attrs = append(attrs, ov)
	}

	if len(f.Wrappers) > 0 {
		keys := slices.SortedFunc(maps.Keys(f.Wrappers), cmp.Compare)
		wAttrs := make([]slog.Attr, 0, len(keys))

		for _, key := range keys {
			if funcs := f.Wrappers[key]; len(funcs) > 0 {
				wAttrs = append(wAttrs, slog.String(key.String(), joinStringers(funcs)))
			}
		}

		if len(wAttrs) > 0 {
			attrs = append(attrs, slog.GroupAttrs("wrappers", wAttrs...))
		}
	}

	return slog.GroupAttrs("config", attrs...)
}

func (o Overrides) logAttr() slog.Attr {
	var attrs []slog.Attr

	for _, entry := range [...]struct {
		key   string
		types []qualname.Type
	}{
		{key: "pointer", types: o.Pointer},
		{key: "value", types: o.Value},
		{key: "suppress", types: o.Suppress},
	} {
		if len(entry.types) > 0 {
			attrs = append(attrs, slog.String(entry.key, joinStringers(entry.types)))
		}
	}

	if len(attrs) == 0 {
		return slog.Attr{}
	}

	return slog.GroupAttrs("overrides", attrs...)
}

func joinStringers[S fmt.Stringer](items []S) string {
	var sb strings.Builder

	for i, item := range items {
		if i > 0 {
			sb.WriteByte(',')
		}

		sb.WriteString(item.String())
	}

	return sb.String()
}
