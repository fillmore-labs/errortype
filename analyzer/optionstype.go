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

package analyzer

import (
	"fmt"
	"log/slog"
	"strings"

	"fillmore-labs.com/errortype/internal/detecttypes/result"
	"fillmore-labs.com/errortype/internal/qualname"
	"fillmore-labs.com/errortype/internal/settings"
	"fillmore-labs.com/errortype/internal/settings/types"
)

// WithOverrides returns an [Option] that overrides the detected usage of error types,
// like an override file does (see [WithOverrideFile]).
//
// The keys are "pointer", "value" or "suppress", the values are fully qualified type names:
//
//	analyzer.WithOverrides(map[string][]string{
//		"pointer": {"example.com/pkg.PointerError"},
//		"value":   {"example.com/pkg.ValueError"},
//	})
//
// Invalid keys or type names are reported by [New].
func WithOverrides(overrides map[string][]string) Option {
	return overridesOption{overrides: overrides}
}

type overridesOption struct {
	overrides map[string][]string
}

func (o overridesOption) Apply(cfg *settings.Config) error {
	overrides, err := parseNames[result.ErrorType, qualname.Type](o.overrides, parseOverrideKind)
	if err != nil {
		return fmt.Errorf("overrides: %w", err)
	}

	cfg.TypeConfig.AddOverrides(overrides)

	return nil
}

func parseOverrideKind(kind string) (result.ErrorType, error) {
	var e result.ErrorType
	err := e.UnmarshalText([]byte(kind))

	return e, err
}

func (o overridesOption) LogAttr() slog.Attr {
	return logAttrMap("overrides", o.overrides)
}

// WithHeuristics is an [Option] to configure heuristic passes.
func WithHeuristics(heuristics ...Heuristic) Option {
	return heuristicsOption{heuristics: heuristics}
}

// Heuristic represent a heuristic flag used to control various passes in the analysis process.
type Heuristic = types.Heuristic

const (
	// HeuristicVar represents a heuristic pass for variable declarations.
	HeuristicVar = types.HeuristicVar

	// HeuristicUsage represents a heuristic pass for general usage.
	HeuristicUsage = types.HeuristicUsage

	// HeuristicReceivers represents a heuristic pass for consistent method receivers.
	HeuristicReceivers = types.HeuristicReceivers

	// HeuristicAll combines all available heuristic passes into a single constant, encompassing all analysis strategies.
	HeuristicAll = types.HeuristicAll

	// HeuristicOff turns off all heuristic passes.
	HeuristicOff = types.HeuristicOff
)

type heuristicsOption struct{ heuristics []Heuristic }

func (o heuristicsOption) Apply(cfg *settings.Config) error {
	var combined types.Heuristic

	for _, heuristic := range o.heuristics {
		switch heuristic {
		case HeuristicOff:
			combined = types.HeuristicOff

		case HeuristicVar:
			combined |= types.HeuristicVar

		case HeuristicUsage:
			combined |= types.HeuristicUsage

		case HeuristicReceivers:
			combined |= types.HeuristicReceivers

		case HeuristicAll:
			combined |= types.HeuristicAll

		default:
			return fmt.Errorf("unknown heurisitc %s", heuristic)
		}
	}

	cfg.TypeConfig.Heuristics = combined

	return nil
}

func (o heuristicsOption) LogAttr() slog.Attr {
	heuristics := make([]string, 0, len(o.heuristics))
	for _, h := range o.heuristics {
		heuristics = append(heuristics, h.String())
	}

	return slog.String("heuristics", strings.Join(heuristics, ","))
}
