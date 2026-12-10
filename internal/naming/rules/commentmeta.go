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

package rules

import (
	"go/ast"
	"go/token"
	"go/types"
)

// DocCommentMetadata describes the doc comment of a declaration that is about to be
// renamed: where to insert a deprecation notice, and where its name is
// mentioned, so they can be rewritten alongside the declaration.
type DocCommentMetadata struct {
	// Mentions holds the positions of every standalone mention of the declared
	// name inside the doc comment, so they can be renamed too, or is empty.
	Mentions []token.Pos

	// DeprecationPos is the insertion point for a "Deprecated:" alias
	// to preserve the old name for not renamed usage sites, or [token.NoPos].
	DeprecationPos token.Pos

	// InGroup reports whether a deprecation alias can be inserted inside the
	// enclosing parenthesized "( ... )" group, which determines the indentation
	// and placement of the alias. It is false for standalone declarations and
	// for const groups that use iota or omitted values.
	InGroup bool
}

// checkValueSpecComments inspects the enclosing declaration's doc comments.
// It returns:
//   - (info, true) with the [DocCommentMetadata] for the declaration.
//   - (DocCommentMetadata{}, false) when the diagnostic should be suppressed
//     because the declaration is already deprecated or carries a matching nolint
//     directive.
func (c *Checker) checkValueSpecComments(spec *ast.ValueSpec, decl *ast.GenDecl, id *ast.Ident) (DocCommentMetadata, bool) {
	mentions, suppressed := c.fileMap.CheckSpecComments(spec.Doc, spec.Comment, decl.Doc, id.Pos(), id.Name, c.linter)
	if suppressed {
		return DocCommentMetadata{}, false
	}

	inGroup := decl.Lparen.IsValid()
	if inGroup && decl.Tok == token.CONST {
		// For const declarations, inserting values will change iota order
		// or break omitted-value inheritance.
		inGroup = !hasIotaOrOmittedValues(c.info, decl)
	}

	deprecationPos := preComments(decl.Doc, decl.Pos())
	if inGroup {
		deprecationPos = preComments(spec.Doc, spec.Pos())
	}

	return DocCommentMetadata{
		DeprecationPos: deprecationPos,
		Mentions:       mentions,
		InGroup:        inGroup,
	}, true
}

// checkTypeSpecComments inspects the enclosing declaration's doc comments.
// It returns:
//   - (info, true) with the [DocCommentMetadata] for the declaration.
//   - (DocCommentMetadata{}, false) when the diagnostic should be suppressed
//     because the declaration is already deprecated or carries a matching nolint
//     directive.
func (c *Checker) checkTypeSpecComments(spec *ast.TypeSpec, decl *ast.GenDecl) (DocCommentMetadata, bool) {
	id := spec.Name

	mentions, suppressed := c.fileMap.CheckSpecComments(spec.Doc, spec.Comment, decl.Doc, id.Pos(), id.Name, c.linter)
	if suppressed {
		return DocCommentMetadata{}, false
	}

	inGroup := decl.Lparen.IsValid()

	deprecationPos := preComments(decl.Doc, decl.Pos())
	if inGroup {
		deprecationPos = preComments(spec.Doc, spec.Pos())
	}

	return DocCommentMetadata{
		DeprecationPos: deprecationPos,
		Mentions:       mentions,
		InGroup:        inGroup,
	}, true
}

func preComments(specDoc *ast.CommentGroup, fallbackPos token.Pos) token.Pos {
	if specDoc != nil {
		return specDoc.Pos()
	}

	return fallbackPos
}

var universeIota = types.Universe.Lookup("iota").(*types.Const)

func hasIotaOrOmittedValues(info *types.Info, decl *ast.GenDecl) bool {
	for _, s := range decl.Specs {
		if vs, ok := s.(*ast.ValueSpec); ok && len(vs.Values) == 0 {
			return true
		}
	}

	for n := range ast.Preorder(decl) {
		id, ok := n.(*ast.Ident)
		if !ok {
			continue
		}

		if use, ok := info.Uses[id]; ok && use == universeIota {
			return true
		}
	}

	return false
}
