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

package usage_test

import (
	"go/token"
	"go/types"
	"testing"

	"fillmore-labs.com/errortype/internal/analyze/usage"
	"fillmore-labs.com/errortype/internal/detecttypes/result"
)

func TestErrorUsage_ProcessDetectedTypes(t *testing.T) {
	t.Parallel()

	pkg := types.NewPackage("example.com/p", "p")
	ptrErr := types.NewTypeName(token.NoPos, pkg, "PtrError", types.Typ[types.Int])
	valErr := types.NewTypeName(token.NoPos, pkg, "ValError", types.Typ[types.Int])
	supErr := types.NewTypeName(token.NoPos, pkg, "SupError", types.Typ[types.Int])
	undErr := types.NewTypeName(token.NoPos, pkg, "UndError", types.Typ[types.Int])
	unknown := types.NewTypeName(token.NoPos, pkg, "Unknown", types.Typ[types.Int])

	eu := make(usage.ErrorUsage)
	eu.ProcessDetectedTypes(result.ErrorTypes{
		ptrErr: result.Pointer,
		valErr: result.Value,
		supErr: result.Suppress,
		undErr: result.Undecided,
	})

	tests := [...]struct {
		name            string
		tn              *types.TypeName
		wantIsErrorType bool
		wantIsValue     bool
	}{
		{name: "pointer", tn: ptrErr, wantIsErrorType: true, wantIsValue: false},
		{name: "value", tn: valErr, wantIsErrorType: true, wantIsValue: true},
		{name: "suppress", tn: supErr, wantIsErrorType: true, wantIsValue: false},
		{name: "undecided", tn: undErr, wantIsErrorType: true, wantIsValue: false},
		{name: "unknown", tn: unknown, wantIsErrorType: false, wantIsValue: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got, want := eu.IsErrorType(tt.tn), tt.wantIsErrorType; got != want {
				t.Errorf("IsErrorType(%s) = %t, want %t", tt.tn.Name(), got, want)
			}

			if got, want := eu.IsValueError(tt.tn), tt.wantIsValue; got != want {
				t.Errorf("IsValueError(%s) = %t, want %t", tt.tn.Name(), got, want)
			}
		})
	}
}
