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
	"regexp"
	"sync"

	"golang.org/x/tools/go/analysis"

	"fillmore-labs.com/errortype/internal/settings/types"
	"fillmore-labs.com/errortype/internal/settings/wrappers"
)

// Config provides configurations for analysis passes, including type detection and AST-related behavior customization.
type Config struct {
	TypeConfig    types.Config
	WrapperConfig wrappers.Config

	TypeAnalyzer    *analysis.Analyzer
	WrapperAnalyzer *analysis.Analyzer

	// Suggest appends suggestions to a file
	Suggest      string
	SuggestWrite sync.Mutex
	Options      Options
}

// RegisterFlags binds the [analyze.RunOptions] values to command line flag values.
func (c *Config) RegisterFlags(fs *flag.FlagSet) {
	for _, flag := range [...]struct {
		usage string
		mask  Options
	}{
		{usage: `analyze generated files`, mask: OptionGenerated},
		{usage: `extended checks for non-comparable error types`, mask: OptionNonComparable},
		{usage: `check error sentinel and type names`, mask: OptionNaming},
		{usage: `check for pre-Go1.13 error query helpers`, mask: OptionLegacy},
		{usage: `check receivers: Error of pointer errors and exported methods of value errors should match their form`, mask: OptionReceivers},
		{usage: `check for confusing uses of errors.As`, mask: OptionStyleCheck},
		{usage: `report unused results of errors.Is/As/AsType, fmt.Errorf and their wrappers`, mask: OptionCheckUnused},
		{usage: `report errors.Is with a new address even when an "Is(error) bool" or "Unwrap() error" method could match it`, mask: OptionStrictIsTarget},
		{usage: `diagnose all unwrapping calls in "Is" methods, not only those on target`, mask: OptionStrictIsMethod},
		{usage: `report unchecked type asserts on errors`, mask: OptionUncheckedAssert},
		{usage: `restrict variable analysis to variables named like errors ("err…", "…Err" or exported "Err…")`, mask: OptionPrefixFilter},
	} {
		usage, mask := flag.usage, flag.mask
		fs.Var(c.Options.BoolFlag(mask), mask.String(), usage)
	}

	fs.BoolFunc("recommended", "enable the recommended checks: "+RecommendedOptions.String(), c.Options.Recommended)

	fs.StringVar(&c.Suggest, "suggest", c.Suggest, "append suggestions to this `file`, \"-\" for standard output")

	fs.Func("overrides", "read error type overrides from this `file`", c.ReadSpec)
	fs.Func("tracetypes", "information of error type detection in packages matching this `regex`", c.SetTrace)

	c.TypeConfig.RegisterFlags(fs)
	c.WrapperConfig.RegisterFlags(fs)
}

// ReadSpec reads configuration options, error type overrides, and wrapper usage overrides
// from the specified file. If fileName is empty, no action is taken.
func (c *Config) ReadSpec(fileName string) error {
	spec, err := ReadSpec(fileName)
	if err != nil {
		return err
	}

	return spec.Apply(c)
}

// SetTrace sets the Trace field to a compiled regular expression based on the provided regex string.
func (c *Config) SetTrace(regex string) error {
	if regex == "" {
		c.WrapperConfig.Trace = nil
		c.TypeConfig.Trace = nil

		return nil
	}

	re, err := regexp.Compile(regex)
	if err != nil {
		return err
	}

	c.WrapperConfig.Trace = re
	c.TypeConfig.Trace = re

	return nil
}

// DefaultConfig returns a [Config] struct initialized with default values.
func DefaultConfig() *Config {
	return &Config{ // Default options
		Suggest:       "",
		Options:       DefaultOptions,
		TypeConfig:    types.DefaultConfig(),
		WrapperConfig: wrappers.DefaultConfig(),
	}
}
