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

// Package filemap indexes the AST files of an analysis pass by their
// [*token.File] and provides position-based queries along with comment and
// directive parsing helpers.
//
// [Analyzer] produces an [Index] that caches which files are generated and
// answers lookups such as [Index.File], [Index.IsGenerated], and
// [Index.HasLineNoLint].
//
// Alongside the index, the package provides helpers for inspecting Go comments
// and directives: [AnalyzeComments] and [Index.CheckSpecComments] detect
// deprecation notices, matching //nolint directives, and standalone mentions
// of a declared identifier; [HasNoLint] checks a comment group for //nolint
// directives; and [Directive] returns the first directive matching a tool on a
// declaration.
package filemap
