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

package analyze

import (
	"context"
	"runtime/trace"
	"slices"

	"fillmore-labs.com/errortype/internal/analyze/usage"
	"fillmore-labs.com/errortype/internal/detecttypes/result"
	"fillmore-labs.com/errortype/internal/qualname"
	"fillmore-labs.com/errortype/internal/settings"
)

// Suggestions generates suggested overrides and inconsistent error types based on observed usage.
func (p Pass) Suggestions(ctx context.Context) settings.Spec {
	defer trace.StartRegion(ctx, "suggestions").End()

	var pointer, value, inconsistent []qualname.Type

	for tn, u := range p.ErrorUsage {
		switch u & usage.ObservedMask {
		case usage.PointerObserved:
			if u&usage.ExpectedMask != usage.PointerExpected {
				pointer = append(pointer, qualname.NewType(tn))
			}

		case usage.ValueObserved:
			if u&usage.ExpectedMask != usage.ValueExpected {
				value = append(value, qualname.NewType(tn))
			}

		case usage.PointerObserved | usage.ValueObserved:
			if u&usage.ExpectedMask != usage.SuppressExpected {
				inconsistent = append(inconsistent, qualname.NewType(tn))
			}
		}
	}

	var overrides map[result.ErrorType][]qualname.Type
	if len(pointer) > 0 || len(value) > 0 {
		overrides = make(map[result.ErrorType][]qualname.Type, 2)

		if len(pointer) > 0 {
			slices.SortFunc(pointer, qualname.Type.Compare)
			overrides[result.Pointer] = pointer
		}

		if len(value) > 0 {
			slices.SortFunc(value, qualname.Type.Compare)
			overrides[result.Value] = value
		}
	}

	slices.SortFunc(inconsistent, qualname.Type.Compare)

	return settings.Spec{
		Overrides:    overrides,
		Inconsistent: inconsistent,
	}
}
