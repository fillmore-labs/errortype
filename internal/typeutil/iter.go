// Copyright 2025-2026 Oliver Eikemeier. All Rights Reserved.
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

package typeutil

import (
	"go/ast"
	"go/token"
	"iter"
)

// AllFuncDecls is an iterator over all function declarations (*[ast.FuncDecl]) in the files.
func AllFuncDecls(files []*ast.File) iter.Seq[*ast.FuncDecl] {
	return func(yield func(*ast.FuncDecl) bool) {
		for _, f := range files {
			for _, decl := range f.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}

				if !yield(fn) {
					return
				}
			}
		}
	}
}

// AllTypeDecls is an iterator over all type declarations (*[ast.TypeSpec]) in the files,
// yielding each spec together with its enclosing *[ast.GenDecl].
func AllTypeDecls(files []*ast.File) iter.Seq2[*ast.TypeSpec, *ast.GenDecl] {
	return allSpecs[*ast.TypeSpec](files, token.TYPE, token.TYPE)
}

// AllValueDecls is an iterator over all variable and constant declarations (*[ast.ValueSpec])
// in the files, yielding each spec together with its enclosing *[ast.GenDecl].
func AllValueDecls(files []*ast.File) iter.Seq2[*ast.ValueSpec, *ast.GenDecl] {
	return allSpecs[*ast.ValueSpec](files, token.VAR, token.CONST)
}

// AllConstDecls is an iterator over all constant declarations (*[ast.ValueSpec]) in the files,
// yielding each spec together with its enclosing *[ast.GenDecl].
func AllConstDecls(files []*ast.File) iter.Seq2[*ast.ValueSpec, *ast.GenDecl] {
	return allSpecs[*ast.ValueSpec](files, token.CONST, token.CONST)
}

// allSpecs iterates over specifications of type S in general declarations matching tok1 or tok2.
func allSpecs[S ast.Spec](files []*ast.File, tok1, tok2 token.Token) iter.Seq2[S, *ast.GenDecl] {
	return func(yield func(S, *ast.GenDecl) bool) {
		for _, f := range files {
			for _, decl := range f.Decls {
				g, ok := decl.(*ast.GenDecl)
				// This could be a simple condition function, but tok1/tok2 inlines better.
				if !ok || (g.Tok != tok1 && g.Tok != tok2) {
					continue
				}

				for _, spec := range g.Specs {
					s, ok := spec.(S)
					if !ok { // should not happen
						continue
					}

					if !yield(s, g) {
						return
					}
				}
			}
		}
	}
}
