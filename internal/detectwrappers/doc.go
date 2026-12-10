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

// Package detectwrappers finds functions that behave like the standard error functions
// [errors.Is], [errors.As], [errors.AsType] and [fmt.Errorf], so that calls to them can
// be checked the same way.
//
// Functions are classified in this order:
//  1. Functions from dependencies, imported as facts.
//  2. Known functions of the current package, such as the standard error functions and
//     type assertion helpers of some test libraries.
//  3. Wrappers from the configuration, which replace the classification of known functions.
//  4. Autodetection: a function with a matching signature that passes its parameters
//     unmodified to an already classified function, directly or through other functions
//     of the package.
//
// For each function, the kind and the positions of the source and target arguments are
// exported as facts for dependent packages and returned as a result for the detecttypes
// and errortype analyzers.
package detectwrappers
