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

package main

import (
	"flag"
	"fmt"
	"os"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/singlechecker"

	errortype "fillmore-labs.com/errortype/analyzer"
	"fillmore-labs.com/errortype/internal/settings"
)

func main() {
	a := errortype.Analyzer

	if cfgPath := resolveConfigFile(); cfgPath != "" {
		et, err := newFromConfig(cfgPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", a.Name, err)
			os.Exit(1)
		}

		a = et
	}

	if flag.Lookup("V") == nil {
		flag.BoolFunc("V", "print version and exit", version)
	}

	singlechecker.Main(a)
}

func newFromConfig(cfgPath string) (*analysis.Analyzer, error) {
	cfg, err := settings.ReadFileConfig(cfgPath)
	if err != nil {
		return nil, err
	}

	return errortype.New(cfg)
}
