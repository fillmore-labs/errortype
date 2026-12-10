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

package detectwrappers

import (
	"golang.org/x/tools/go/analysis"

	"fillmore-labs.com/errortype/internal/detectwrappers/result"
)

// WrapperFact is the serialized form of a [result.ErrorFunc], exported as an [analysis.Fact].
//
// It is a separate type because [result.WrapperType] has text marshaling methods for the
// configuration format. Drivers encode facts compactly and deterministically only when
// they are plain data without custom marshaling methods, see [issue 82778].
//
// [issue 82778]: https://go.dev/issue/82778
type WrapperFact struct {
	Type   uint8 // A [result.WrapperType], which can't be used directly, see above.
	Source int8
	Target int8
}

// AFact makes *WrapperFact satisfy the [analysis.Fact] interface.
// [analysis.Fact]s must be pointers to be exported as a fact.
func (*WrapperFact) AFact() {}

func (f *WrapperFact) String() string {
	return f.errorFunc().String()
}

// errorFunc returns the [result.ErrorFunc] represented by f.
func (f *WrapperFact) errorFunc() result.ErrorFunc {
	return result.ErrorFunc{
		Type:   result.WrapperType(f.Type),
		Source: f.Source,
		Target: f.Target,
	}
}

// toFact converts a [result.ErrorFunc] to an [analysis.Fact].
func toFact(e result.ErrorFunc) analysis.Fact {
	return &WrapperFact{
		Type:   uint8(e.Type),
		Source: e.Source,
		Target: e.Target,
	}
}

// fromFact extracts the [result.ErrorFunc] from an [analysis.Fact].
// It returns false for facts of other types.
func fromFact(f analysis.Fact) (result.ErrorFunc, bool) {
	if v, ok := f.(*WrapperFact); ok {
		return v.errorFunc(), true
	}

	return result.ErrorFunc{}, false
}
