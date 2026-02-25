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
	"slices"
	"strings"

	"github.com/goccy/go-yaml"

	typesresult "fillmore-labs.com/errortype/internal/detecttypes/result"
	wrappersresult "fillmore-labs.com/errortype/internal/detectwrappers/result"
	"fillmore-labs.com/errortype/internal/qualname"
)

// Spec holds declarative analyzer settings decoded from YAML config or override files
// or JSON plugin settings (such as golangci-lint), and encoded for -suggest output.
// It can be applied to a [Config] and logs lazily via [slog.LogValuer].
type Spec struct {
	// Recommended enables [RecommendedOptions] when true; false is a no-op.
	Recommended bool `json:"recommended,omitzero" yaml:"recommended,omitzero"`

	NonComparable   *bool `json:"non-comparable,omitzero"   yaml:"non-comparable,omitzero"`
	Naming          *bool `json:"naming,omitzero"           yaml:"naming,omitzero"`
	Legacy          *bool `json:"legacy,omitzero"           yaml:"legacy,omitzero"`
	Receivers       *bool `json:"receivers,omitzero"        yaml:"receivers,omitzero"`
	StyleCheck      *bool `json:"style-check,omitzero"      yaml:"style-check,omitzero"`
	StrictIsTarget  *bool `json:"strict-is-target,omitzero" yaml:"strict-is-target,omitzero"`
	StrictIsMethod  *bool `json:"strict-is-method,omitzero" yaml:"strict-is-method,omitzero"`
	UncheckedAssert *bool `json:"unchecked-assert,omitzero" yaml:"unchecked-assert,omitzero"`
	CheckUnused     *bool `json:"check-unused,omitzero"     yaml:"check-unused,omitzero"`
	PrefixFilter    *bool `json:"prefix-filter,omitzero"    yaml:"prefix-filter,omitzero"`
	Generated       *bool `json:"generated,omitzero"        yaml:"generated,omitzero"`

	Overrides map[typesresult.ErrorType][]qualname.Type      `json:"overrides,omitempty" yaml:"overrides,omitempty"`
	Wrappers  map[wrappersresult.WrapperType][]qualname.Func `json:"wrappers,omitempty"  yaml:"wrappers,omitempty"`

	// Inconsistent holds mixed-usage types emitted by -suggest; ignored during analysis.
	Inconsistent []qualname.Type `json:"inconsistent,omitempty" yaml:"inconsistent,omitempty"`
}

// ReadSpec reads analyzer configuration, overrides, and wrappers from the specified YAML file.
// If fileName is empty, an empty [Spec] is returned.
func ReadSpec(fileName string) (Spec, error) {
	if fileName == "" {
		return Spec{}, nil
	}

	f, err := os.Open(fileName)
	if err != nil {
		return Spec{}, fmt.Errorf("open config file: %w", err)
	}
	defer f.Close()

	var spec Spec
	if err := spec.Decode(f); err != nil {
		return Spec{}, fmt.Errorf("read config file %q: %w", fileName, err)
	}

	return spec, nil
}

// Decode decodes YAML-formatted analyzer settings from a reader.
func (s *Spec) Decode(r io.Reader) error {
	dec := yaml.NewDecoder(r, yaml.DisallowUnknownField())
	if err := dec.Decode(s); err != nil && !errors.Is(err, io.EOF) {
		return err
	}

	return nil
}

// Encode serializes the settings into YAML format and writes them to w.
// If comment is non-empty, it is written as a YAML header comment line after the document marker.
func (s Spec) Encode(ctx context.Context, w io.Writer, comment string) error {
	if _, err := io.WriteString(w, "---\n"); err != nil {
		return err
	}

	if comment != "" {
		for _, part := range [...]string{"# ", comment, "\n"} {
			if _, err := io.WriteString(w, part); err != nil {
				return err
			}
		}
	}

	enc := yaml.NewEncoder(w, yaml.IndentSequence(true))
	defer enc.Close() // ignore error

	return enc.EncodeContext(ctx, s)
}

// IsZero reports whether no settings, overrides, wrappers, or inconsistent entries are present.
func (s Spec) IsZero() bool {
	if s.Recommended || len(s.Inconsistent) > 0 {
		return false
	}

	for range s.boolOptions {
		return false
	}

	for _, types := range s.Overrides {
		if len(types) > 0 {
			return false
		}
	}

	for _, funcs := range s.Wrappers {
		if len(funcs) > 0 {
			return false
		}
	}

	return true
}

// boolOptions yields configured individual boolean options (excluding the Recommended preset).
func (s Spec) boolOptions(yield func(Options, bool) bool) {
	for _, opt := range [...]struct {
		val  *bool
		mask Options
	}{
		{val: s.NonComparable, mask: OptionNonComparable},
		{val: s.Naming, mask: OptionNaming},
		{val: s.Legacy, mask: OptionLegacy},
		{val: s.Receivers, mask: OptionReceivers},
		{val: s.StyleCheck, mask: OptionStyleCheck},
		{val: s.StrictIsTarget, mask: OptionStrictIsTarget},
		{val: s.StrictIsMethod, mask: OptionStrictIsMethod},
		{val: s.UncheckedAssert, mask: OptionUncheckedAssert},
		{val: s.CheckUnused, mask: OptionCheckUnused},
		{val: s.PrefixFilter, mask: OptionPrefixFilter},
		{val: s.Generated, mask: OptionGenerated},
	} {
		if opt.val != nil && !yield(opt.mask, *opt.val) {
			return
		}
	}
}

// Apply applies the declarative settings to [Config].
//
// Recommended (when true) is applied before individual boolean options so explicit flags
// can override the preset. Overrides and Wrappers are merged, and Inconsistent is ignored.
func (s Spec) Apply(cfg *Config) error {
	if s.Recommended {
		cfg.Options.Set(RecommendedOptions, true)
	}

	for opt, val := range s.boolOptions {
		cfg.Options.Set(opt, val)
	}

	cfg.TypeConfig.AddOverrides(s.Overrides)
	cfg.WrapperConfig.AddWrappers(s.Wrappers)

	return nil
}

// LogAttr returns a lazy [slog.Attr] describing the configured fields.
func (s Spec) LogAttr() slog.Attr {
	return slog.Any("config", s)
}

// LogValue implements [slog.LogValuer].
func (s Spec) LogValue() slog.Value {
	var attrs []slog.Attr

	if s.Recommended {
		attrs = append(attrs, slog.Bool("recommended", s.Recommended))
	}

	for opt, val := range s.boolOptions {
		attrs = append(attrs, slog.Bool(opt.String(), val))
	}

	if ov, ok := logAttrMap("overrides", s.Overrides); ok {
		attrs = append(attrs, ov)
	}

	if wr, ok := logAttrMap("wrappers", s.Wrappers); ok {
		attrs = append(attrs, wr)
	}

	return slog.GroupValue(attrs...)
}

func logAttrMap[K interface {
	cmp.Ordered
	fmt.Stringer
}, V fmt.Stringer](group string, m map[K][]V) (slog.Attr, bool) {
	if len(m) == 0 {
		return slog.Attr{}, false
	}

	keys := slices.Sorted(maps.Keys(m))
	attrs := make([]slog.Attr, 0, len(keys))

	for _, key := range keys {
		vals := m[key]
		if len(vals) == 0 {
			continue
		}

		var sb strings.Builder

		for i, item := range vals {
			if i > 0 {
				sb.WriteByte(',')
			}

			sb.WriteString(item.String())
		}

		attrs = append(attrs, slog.String(key.String(), sb.String()))
	}

	if len(attrs) == 0 {
		return slog.Attr{}, false
	}

	return slog.GroupAttrs(group, attrs...), true
}
