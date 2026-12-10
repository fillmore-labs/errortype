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

package analyzer

import (
	"fmt"

	"golang.org/x/tools/go/analysis"

	"fillmore-labs.com/errortype/internal/detecttypes"
	"fillmore-labs.com/errortype/internal/detectwrappers"
	"fillmore-labs.com/errortype/internal/run"
	"fillmore-labs.com/errortype/internal/settings"
)

// New creates a new instance of the errortype analyzer.
// It allows for programmatic configuration using [options], which is useful
// for integrating the analyzer into other tools. For command-line use, the
// pre-configured [Analyzer] variable is typically sufficient.
func New(opts ...Option) (*analysis.Analyzer, error) {
	cfg := settings.DefaultConfig()
	if err := Join(opts...).Apply(cfg); err != nil {
		return nil, err
	}

	cfg.WrapperAnalyzer = detectwrappers.NewAnalyzer(&cfg.WrapperConfig)

	cfg.TypeConfig.WrapperAnalyzer = cfg.WrapperAnalyzer

	cfg.TypeAnalyzer = detecttypes.NewAnalyzer(&cfg.TypeConfig)

	a := run.NewAnalyzer(cfg, doc)

	return a, nil
}

// Must creates a new instance of the errortype analyzer with [New].
// It panics on configuration errors.
func Must(opts ...Option) *analysis.Analyzer {
	a, err := New(opts...)
	if err != nil {
		panic(fmt.Sprintf("Error configuring errortype analyzer: %v", err))
	}

	return a
}

// Analyzer is a pre-configured *[analysis.Analyzer] for detecting and enforcing consistent error type usage in Go programs.
var Analyzer = Must()
