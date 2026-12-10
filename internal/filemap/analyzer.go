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

package filemap

import (
	"reflect"

	"golang.org/x/tools/go/analysis"
)

// Documentation constants.
const (
	name = "filemap"
	url  = "https://pkg.go.dev/fillmore-labs.com/errortype/internal/filemap"
	doc  = "Indexes AST files by token.File and caches generated-file metadata for use by other analyzers."
)

// Analyzer indexes the pass's AST files by their [*token.File] and returns an [Index].
var Analyzer = &analysis.Analyzer{
	Name:       name,
	Doc:        doc,
	URL:        url,
	Run:        func(p *analysis.Pass) (any, error) { return New(p.Fset, p.Files), nil },
	ResultType: reflect.TypeFor[Index](),
}
