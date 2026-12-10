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

package run

import (
	"context"
	"errors"
	"fmt"
	"runtime/trace"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"

	"fillmore-labs.com/errortype/internal/analyze"
	typesresult "fillmore-labs.com/errortype/internal/detecttypes/result"
	wrappersresult "fillmore-labs.com/errortype/internal/detectwrappers/result"
	"fillmore-labs.com/errortype/internal/filemap"
	"fillmore-labs.com/errortype/internal/settings"
	"fillmore-labs.com/errortype/internal/typeutil"
)

// ErrResultMissing is returned when the result from an analyzer is missing.
var ErrResultMissing = errors.New("analyzer result missing")

// Run executes the analysis pass using the provided options. It processes detected types,
// analyzes the abstract syntax tree (AST), and calculates the final result. If any step fails,
// an error is returned. Otherwise, the computed result is returned.
func Run(pass *analysis.Pass, o *settings.Config) (any, error) {
	in, ok := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	if !ok {
		return nil, fmt.Errorf("%s: %w", inspect.Analyzer.Name, ErrResultMissing)
	}

	detectedErrors, ok := pass.ResultOf[o.TypeAnalyzer].(typesresult.Result)
	if !ok {
		return nil, fmt.Errorf("%s: %w", o.TypeAnalyzer.Name, ErrResultMissing)
	}

	detectedWrappers, ok := pass.ResultOf[o.WrapperAnalyzer].(wrappersresult.Result)
	if !ok {
		return nil, fmt.Errorf("%s: %w", o.WrapperAnalyzer.Name, ErrResultMissing)
	}

	fileMap, ok := pass.ResultOf[filemap.Analyzer].(filemap.Index)
	if !ok {
		return nil, fmt.Errorf("%s: %w", filemap.Analyzer.Name, ErrResultMissing)
	}

	ctx := context.Background()

	ctx, task := trace.NewTask(ctx, "errortype")
	defer task.End()

	if trace.IsEnabled() {
		trace.Log(ctx, "pkg", typeutil.PkgPath(pass.Fset, pass.Pkg, pass.Files))
	}

	p := analyze.NewPass(pass, detectedErrors, detectedWrappers, o.Options)

	if len(detectedErrors.Issues) > 0 {
		analyze.ReportAssertionIssues(ctx, pass, fileMap, detectedErrors.Issues, o.Options)
	}

	if err := p.ProcessAST(ctx, in, fileMap); err != nil {
		return nil, err
	}

	if o.Suggest != "" {
		suggestions := p.Suggestions(ctx)

		pkgPath := typeutil.PkgPath(pass.Fset, pass.Pkg, pass.Files)
		if err := writeSuggestions(ctx, o, suggestions, pkgPath); err != nil {
			return nil, err
		}
	}

	return nil, nil
}
