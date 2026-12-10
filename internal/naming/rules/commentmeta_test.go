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

package rules_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"

	"fillmore-labs.com/errortype/internal/errorlike"
	"fillmore-labs.com/errortype/internal/filemap"
	"fillmore-labs.com/errortype/internal/naming/rules"
)

func TestCheckComments_ValueSpec(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name        string
		src         string
		wantCount   int
		wantInGroup bool
		wantDepSub  string
	}{
		{
			name:        "standalone var",
			src:         "package p\n\n// Bad is an error.\nvar Bad error\n",
			wantCount:   1,
			wantInGroup: false,
			wantDepSub:  "// Bad is an error.",
		},
		{
			name:        "grouped var",
			src:         "package p\n\nvar (\n\t// Bad is an error.\n\tBad error\n)\n",
			wantCount:   1,
			wantInGroup: true,
			wantDepSub:  "// Bad is an error.",
		},
		{
			name:        "grouped const with explicit values",
			src:         "package p\n\ntype myErr int\nfunc (myErr) Error() string { return \"\" }\n\nconst (\n\tBad myErr = 1\n)\n",
			wantCount:   1,
			wantInGroup: true,
			wantDepSub:  "Bad myErr = 1",
		},
		{
			name:        "grouped const with iota",
			src:         "package p\n\ntype myErr int\nfunc (myErr) Error() string { return \"\" }\n\nconst (\n\tBad myErr = iota\n)\n",
			wantCount:   1,
			wantInGroup: false,
			wantDepSub:  "const (",
		},
		{
			name:        "grouped const with omitted value",
			src:         "package p\n\ntype myErr int\nfunc (myErr) Error() string { return \"\" }\n\nconst (\n\tErrFirst myErr = 1\n\tBad\n)\n",
			wantCount:   1,
			wantInGroup: false,
			wantDepSub:  "const (",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fset, f, info := typeCheck(t, tt.src)
			checker := rules.New(info, filemap.New(fset, []*ast.File{f}), "errorname", errorlike.IsErrorType)

			for _, decl := range f.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || (gd.Tok != token.VAR && gd.Tok != token.CONST) {
					continue
				}

				for _, spec := range gd.Specs {
					checker.CheckValueSpec(spec.(*ast.ValueSpec), gd)
				}
			}

			violations := checker.Violations()
			if len(violations) != tt.wantCount {
				t.Fatalf("got %d violations, want %d", len(violations), tt.wantCount)
			}

			doc := violations[0].DocComment
			if doc.InGroup != tt.wantInGroup {
				t.Errorf("InGroup = %v, want %v", doc.InGroup, tt.wantInGroup)
			}

			wantDepPos := f.FileStart + token.Pos(strings.Index(tt.src, tt.wantDepSub))
			if doc.DeprecationPos != wantDepPos {
				t.Errorf("DeprecationPos = %d, want %d (%q)", doc.DeprecationPos, wantDepPos, tt.wantDepSub)
			}
		})
	}
}

func TestCheckComments_TypeSpec(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name        string
		src         string
		wantCount   int
		wantInGroup bool
		wantDepSub  string
	}{
		{
			name:        "standalone type",
			src:         "package p\n\n// Bad is a type.\ntype Bad int\nfunc (Bad) Error() string { return \"\" }\n",
			wantCount:   1,
			wantInGroup: false,
			wantDepSub:  "// Bad is a type.",
		},
		{
			name:        "grouped type",
			src:         "package p\n\ntype (\n\t// Bad is a type.\n\tBad int\n)\nfunc (Bad) Error() string { return \"\" }\n",
			wantCount:   1,
			wantInGroup: true,
			wantDepSub:  "// Bad is a type.",
		},
		{
			name:      "multiline struct nolint on opening line",
			src:       "package p\n\ntype Bad struct { //nolint:errorname\n\tmsg string\n}\nfunc (Bad) Error() string { return \"\" }\n",
			wantCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fset, f, info := typeCheck(t, tt.src)
			checker := rules.New(info, filemap.New(fset, []*ast.File{f}), "errorname", errorlike.IsErrorType)

			for _, decl := range f.Decls {
				gd, ok := decl.(*ast.GenDecl)
				if !ok || gd.Tok != token.TYPE {
					continue
				}

				for _, spec := range gd.Specs {
					spec := spec.(*ast.TypeSpec)

					checker.CheckTypeSpec(spec, gd)
				}
			}

			violations := checker.Violations()
			if len(violations) != tt.wantCount {
				t.Fatalf("got %d violations, want %d", len(violations), tt.wantCount)
			}

			if tt.wantCount == 0 {
				return
			}

			doc := violations[0].DocComment
			if doc.InGroup != tt.wantInGroup {
				t.Errorf("InGroup = %v, want %v", doc.InGroup, tt.wantInGroup)
			}

			wantDepPos := f.FileStart + token.Pos(strings.Index(tt.src, tt.wantDepSub))
			if doc.DeprecationPos != wantDepPos {
				t.Errorf("DeprecationPos = %d, want %d (%q)", doc.DeprecationPos, wantDepPos, tt.wantDepSub)
			}
		})
	}
}

func typeCheck(t *testing.T, src string) (*token.FileSet, *ast.File, *types.Info) {
	t.Helper()

	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, "p.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	info := &types.Info{
		Defs: make(map[*ast.Ident]types.Object),
		Uses: make(map[*ast.Ident]types.Object),
	}

	var cfg types.Config
	if _, err := cfg.Check("p", fset, []*ast.File{f}, info); err != nil {
		t.Fatalf("typecheck: %v", err)
	}

	return fset, f, info
}
