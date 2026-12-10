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

package filemap_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"strings"
	"testing"

	. "fillmore-labs.com/errortype/internal/filemap"
)

func TestAnalyzeComments(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name        string
		src         string
		declName    string
		linter      string
		wantNameSub string
		wantSuppr   bool
	}{
		{
			name:      "leading deprecated",
			src:       "// Deprecated: gone.\ntype Foo int",
			declName:  "Foo",
			linter:    "errorname",
			wantSuppr: true,
		},
		{
			name:      "deprecated after paragraph",
			src:       "// Foo does things.\n//\n// Deprecated: gone.\ntype Foo int",
			declName:  "Foo",
			linter:    "errorname",
			wantSuppr: true,
		},
		{
			name:        "deprecated mid-line ignored",
			src:         "// Foo is not Deprecated: here.\ntype Foo int",
			declName:    "Foo",
			linter:      "errorname",
			wantNameSub: "Foo is not",
		},
		{
			name:      "nolint exact linter",
			src:       "//nolint:errorname\ntype Foo int",
			declName:  "Foo",
			linter:    "errorname",
			wantSuppr: true,
		},
		{
			name:      "nolint linter list head",
			src:       "//nolint:errorname,foo\ntype Foo int",
			declName:  "Foo",
			linter:    "errorname",
			wantSuppr: true,
		},
		{
			name:      "nolint linter list tail",
			src:       "//nolint:foo,errorname\ntype Foo int",
			declName:  "Foo",
			linter:    "errorname",
			wantSuppr: true,
		},
		{
			name:      "nolint all",
			src:       "//nolint:all\ntype Foo int",
			declName:  "Foo",
			linter:    "errorname",
			wantSuppr: true,
		},
		{
			name:     "nolint other linter",
			src:      "//nolint:gocyclo\ntype Foo int",
			declName: "Foo",
			linter:   "errorname",
		},
		{
			name:      "nolint with trailing comment",
			src:       "//nolint:errorname // explanation\ntype Foo int",
			declName:  "Foo",
			linter:    "errorname",
			wantSuppr: true,
		},
		{
			name:      "nolint mixed with text",
			src:       "// Foo does things.\n//nolint:errorname\ntype Foo int",
			declName:  "Foo",
			linter:    "errorname",
			wantSuppr: true,
		},
		{
			name:        "name prefix simple",
			src:         "// FooError wraps things.\ntype FooError int",
			declName:    "FooError",
			linter:      "errorname",
			wantNameSub: "FooError wraps",
		},
		{
			name:        "name prefix with period",
			src:         "// FooError.\n//\n// Details.\ntype FooError int",
			declName:    "FooError",
			linter:      "errorname",
			wantNameSub: "FooError.",
		},
		{
			name:        "name prefix with comma",
			src:         "// FooError, the canonical one.\ntype FooError int",
			declName:    "FooError",
			linter:      "errorname",
			wantNameSub: "FooError, the",
		},
		{
			name:     "name prefix word boundary",
			src:      "// FooErrorX does things.\ntype FooError int",
			declName: "FooError",
			linter:   "errorname",
		},
		{
			name:     "name prefix case sensitive",
			src:      "// fooError does things.\ntype FooError int",
			declName: "FooError",
			linter:   "errorname",
		},
		{
			name:        "unicode name matches",
			src:         "// ÄErr is a thing.\ntype ÄErr int",
			declName:    "ÄErr",
			linter:      "errorname",
			wantNameSub: "ÄErr is",
		},
		{
			name:     "unicode name word boundary",
			src:      "// ÄErrX is a thing.\ntype ÄErr int",
			declName: "ÄErr",
			linter:   "errorname",
		},
		{
			name:     "directive only doc",
			src:      "//go:generate stringer\ntype Foo int",
			declName: "Foo",
			linter:   "errorname",
		},
		{
			name:      "block comment with name",
			src:       "/* FooError is a thing.\n\nDeprecated: gone. */\ntype FooError int",
			declName:  "FooError",
			linter:    "errorname",
			wantSuppr: true,
		},
		{
			name:        "block comment with star markers",
			src:         "/*\n * FooError is a thing.\n */\ntype FooError int",
			declName:    "FooError",
			linter:      "errorname",
			wantNameSub: "FooError is",
		},
		{
			name:      "block comment with star markers and deprecation",
			src:       "/*\n * FooError is a thing.\n *\n * Deprecated: gone.\n */\ntype FooError int",
			declName:  "FooError",
			linter:    "errorname",
			wantSuppr: true,
		},
		{
			name:     "block comment with bare star prefix",
			src:      "/*\n*foo\n*/\ntype FooError int",
			declName: "FooError",
			linter:   "errorname",
		},
		{
			name:        "block comment with tab after star",
			src:         "/*\n *\tFooError is a thing.\n */\ntype FooError int",
			declName:    "FooError",
			linter:      "errorname",
			wantNameSub: "FooError is",
		},
		{
			name:        "empty name skips prefix check",
			src:         "// Foo does things.\ntype Foo int",
			declName:    "",
			linter:      "errorname",
			wantNameSub: "",
		},
		{
			name:        "leading blank lines",
			src:         "//\n//\n// FooError is a thing.\ntype FooError int",
			declName:    "FooError",
			linter:      "errorname",
			wantNameSub: "FooError is",
		},
		{
			name:     "different linter not suppressed",
			src:      "//nolint:errortype\ntype Foo int",
			declName: "Foo",
			linter:   "errorname",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			src := "package p\n\n" + tt.src

			doc, fileStart := parseDoc(t, src)
			mentions, suppressed := AnalyzeComments(doc, tt.linter, tt.declName)

			if suppressed != tt.wantSuppr {
				t.Errorf("suppressed = %v, want %v", suppressed, tt.wantSuppr)
			}

			if tt.wantNameSub == "" {
				if len(mentions) > 0 {
					offset := int(mentions[0] - fileStart)
					t.Errorf("mentions = %v (offset %d, %q), want empty",
						mentions, offset, srcAround(src, offset))
				}

				return
			}

			wantOffset := strings.Index(src, tt.wantNameSub)
			if wantOffset < 0 || len(mentions) == 0 {
				t.Fatalf("substring %q not found in src or mentions empty (%v)", tt.wantNameSub, mentions)
			}

			if wantPos := fileStart + token.Pos(wantOffset); mentions[0] != wantPos {
				gotOffset := int(mentions[0] - fileStart)
				t.Errorf("mentions[0] offset = %d (%q), want %d (%q)",
					gotOffset, srcAround(src, gotOffset), wantOffset, tt.wantNameSub)
			}
		})
	}
}

func TestAnalyzeComments_Nil(t *testing.T) {
	t.Parallel()

	mentions, suppressed := AnalyzeComments(nil, "errorname", "Foo")

	if suppressed {
		t.Errorf("suppressed = true, want false")
	}

	if len(mentions) > 0 {
		t.Errorf("mentions = %v, want empty", mentions)
	}
}

func TestAnalyzeComments_MalformedShortBlockComment(t *testing.T) {
	t.Parallel()

	doc := &ast.CommentGroup{
		List: []*ast.Comment{
			{Slash: 1, Text: "/*"},
			{Slash: 4, Text: "/*/"},
		},
	}

	mentions, suppressed := AnalyzeComments(doc, "errorname", "Foo")
	if suppressed {
		t.Errorf("suppressed = true, want false")
	}

	if len(mentions) > 0 {
		t.Errorf("mentions = %v, want empty", mentions)
	}
}

func TestAnalyzeComments_MultipleMentions(t *testing.T) {
	t.Parallel()

	const src = `package p

// FooError wraps things. Use FooError when failing.
type FooError int`

	doc, fileStart := parseDoc(t, src)

	mentions, suppressed := AnalyzeComments(doc, "errorname", "FooError")
	if suppressed {
		t.Fatalf("suppressed = true, want false")
	}

	wantFirst := fileStart + token.Pos(strings.Index(src, "FooError wraps"))
	wantSecond := fileStart + token.Pos(strings.Index(src, "FooError when"))

	if len(mentions) != 2 || mentions[0] != wantFirst || mentions[1] != wantSecond {
		t.Fatalf("mentions = %v, want [%d %d]", mentions, wantFirst, wantSecond)
	}
}

func TestHasNoLint(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name   string
		doc    *ast.CommentGroup
		linter string
		want   bool
	}{
		{
			name:   "nil comment group",
			doc:    nil,
			linter: "errorname",
			want:   false,
		},
		{
			name: "matching directive",
			doc: &ast.CommentGroup{
				List: []*ast.Comment{{Slash: 1, Text: "//nolint:errorname"}},
			},
			linter: "errorname",
			want:   true,
		},
		{
			name: "comma-separated match",
			doc: &ast.CommentGroup{
				List: []*ast.Comment{{Slash: 1, Text: "//nolint:foo,errorname"}},
			},
			linter: "errorname",
			want:   true,
		},
		{
			name: "all directive",
			doc: &ast.CommentGroup{
				List: []*ast.Comment{{Slash: 1, Text: "//nolint:all"}},
			},
			linter: "errorname",
			want:   true,
		},
		{
			name: "different linter",
			doc: &ast.CommentGroup{
				List: []*ast.Comment{{Slash: 1, Text: "//nolint:errortype"}},
			},
			linter: "errorname",
			want:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := HasNoLint(tt.doc, tt.linter); got != tt.want {
				t.Errorf("HasNoLint() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestAnalyzeComments_Qualified verifies that a qualified reference such as
// "pkg.FooError" is not mistaken for a standalone mention: only the bare
// occurrence is reported, even when it is not on the leading line.
func TestAnalyzeComments_Qualified(t *testing.T) {
	t.Parallel()

	const src = `package p

// FooError does things.
// It mirrors errpkg.FooError but is local.
type FooError int`

	doc, fileStart := parseDoc(t, src)

	mentions, suppressed := AnalyzeComments(doc, "errorname", "FooError")
	if suppressed {
		t.Fatalf("suppressed = true, want false")
	}

	wantOffset := strings.Index(src, "FooError does")

	if len(mentions) != 1 {
		got := make([]int, len(mentions))
		for i, p := range mentions {
			got[i] = int(p - fileStart)
		}

		t.Fatalf("got %d mentions at offsets %v, want 1 (the bare FooError only)", len(mentions), got)
	}

	if wantPos := fileStart + token.Pos(wantOffset); mentions[0] != wantPos {
		t.Errorf("mention offset = %d, want %d", int(mentions[0]-fileStart), wantOffset)
	}
}

func TestDirective(t *testing.T) {
	t.Parallel()

	tests := [...]struct {
		name     string
		src      string
		wantName string
		wantOK   bool
	}{
		{
			name:     "standalone decl doc",
			src:      "//errortype:pointer\nvar _ error = (*E)(nil)",
			wantName: "pointer",
			wantOK:   true,
		},
		{
			name:     "trailing spec comment",
			src:      "var _ error = E{} //errortype:value",
			wantName: "value",
			wantOK:   true,
		},
		{
			name:     "grouped spec doc",
			src:      "var (\n\t//errortype:suppress\n\t_ error = E{}\n)",
			wantName: "suppress",
			wantOK:   true,
		},
		{
			name:     "grouped decl doc fallback",
			src:      "//errortype:pointer\nvar (\n\t_ error = (*E)(nil)\n)",
			wantName: "pointer",
			wantOK:   true,
		},
		{
			name:     "spec comment overrides decl doc",
			src:      "//errortype:pointer\nvar _ error = E{} //errortype:value",
			wantName: "value",
			wantOK:   true,
		},
		{
			name:   "space after slashes is not directive",
			src:    "// errortype:pointer\nvar _ error = (*E)(nil)",
			wantOK: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fset := token.NewFileSet()

			f, err := parser.ParseFile(fset, "p.go", "package p\n\n"+tt.src, parser.ParseComments|parser.SkipObjectResolution)
			if err != nil {
				t.Fatalf("parse: %v", err)
			}

			decl := f.Decls[0].(*ast.GenDecl)
			spec := decl.Specs[0].(*ast.ValueSpec)

			if got, ok := Directive(decl, spec.Doc, spec.Comment, "errortype"); ok != tt.wantOK || got.Name != tt.wantName {
				t.Errorf("Directive() = (%q, %v), want (%q, %v)", got.Name, ok, tt.wantName, tt.wantOK)
			}
		})
	}
}

// parseDoc parses src and returns the doc comment of the first top-level
// declaration. The returned offset is the start position of src in the file's
// token.Pos space, useful to translate absolute positions back to offsets.
func parseDoc(t *testing.T, src string) (*ast.CommentGroup, token.Pos) {
	t.Helper()

	fset := token.NewFileSet()

	f, err := parser.ParseFile(fset, "p.go", src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}

	if len(f.Decls) == 0 {
		t.Fatalf("no declarations parsed")
	}

	gdec, ok := f.Decls[0].(*ast.GenDecl)
	if !ok {
		t.Fatalf("first declaration is %T, want *ast.GenDecl", f.Decls[0])
	}

	return gdec.Doc, f.FileStart
}

func srcAround(src string, offset int) string {
	if offset < 0 || offset >= len(src) {
		return "<out of range>"
	}

	end := min(offset+10, len(src))

	return src[offset:end]
}
