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

package naming

import (
	"errors"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"golang.org/x/tools/go/analysis"

	"fillmore-labs.com/errortype/internal/errorlike"
	"fillmore-labs.com/errortype/internal/filemap"
	"fillmore-labs.com/errortype/internal/naming/diagnostic"
	"fillmore-labs.com/errortype/internal/naming/plan"
	"fillmore-labs.com/errortype/internal/naming/rules"
)

// ErrResultMissing is returned when the result from an analyzer is missing.
var ErrResultMissing = errors.New("analyzer result missing")

// Run flows through three main stages:
//
//   - [rules] discovers non-conforming error declarations and records their
//     doc-comment metadata.
//   - [plan] maps use sites, classifies embeddings, and resolves conflict-free
//     replacement names.
//   - [diagnostic] emits diagnostics and suggested fixes.
func (o *Options) Run(pass *analysis.Pass) (any, error) {
	fileMap, ok := pass.ResultOf[filemap.Analyzer].(filemap.Index)
	if !ok {
		return nil, fmt.Errorf("%s: %w", filemap.Analyzer.Name, ErrResultMissing)
	}

	linter := pass.Analyzer.Name

	violations := o.check(pass.TypesInfo, fileMap, pass.Files, linter)

	return nil, ReportViolations(pass, fileMap, violations, diagnostic.DefaultMessage)
}

// ReportViolations plans conflict-free renames for violations and emits one
// [analysis.Diagnostic] per rename.
func ReportViolations(pass *analysis.Pass, fileMap filemap.Index, violations []rules.Violation, makeMessage diagnostic.MessageFunc) error {
	if len(violations) == 0 {
		return nil
	}

	renames, err := plan.Plan(pass.TypesInfo, pass.Pkg.Scope(), pass.Files, fileMap, violations)
	if err != nil {
		return err
	}

	diagnostic.Report(pass, renames, makeMessage)

	return nil
}

// check walks the definitions in files and returns one entry per
// error-typed constant, variable, or named type whose name does not follow
// the [error naming] convention. The result is sorted by declaration position.
//
// [error naming]: https://go.dev/wiki/Errors#naming
func (o *Options) check(info *types.Info, fileMap filemap.Index, files []*ast.File, linter string) []rules.Violation {
	checker := rules.New(info, fileMap, linter, errorlike.IsErrorType)

	// Loop over all files
	for _, file := range files {
		if len(file.Decls) == 0 {
			continue
		}

		// Skip generated files
		if !o.Generated && fileMap.IsGenerated(file) {
			continue
		}

		// Skip files with a nolint comment
		if filemap.HasNoLint(file.Doc, linter) {
			continue
		}

		for _, decl := range file.Decls {
			decl, ok := decl.(*ast.GenDecl)
			if !ok {
				continue // *ast.FuncDecl
			}

			switch decl.Tok {
			case token.CONST, token.VAR:
				for _, spec := range decl.Specs {
					spec := spec.(*ast.ValueSpec)

					checker.CheckValueSpec(spec, decl)
				}

			case token.TYPE:
				for _, spec := range decl.Specs {
					spec := spec.(*ast.TypeSpec)

					checker.CheckTypeSpec(spec, decl)
				}

			default:
				continue // token.IMPORT
			}
		}
	}

	return checker.Violations()
}
