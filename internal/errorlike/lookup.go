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

package errorlike

import (
	"go/types"

	"golang.org/x/tools/go/types/typeutil"
)

// IsError checks if the provided type is the built-in `error` interface.
func IsError(typ types.Type) bool {
	return typ == errorType
}

// IsInterface checks if the provided type is an error-like interface.
func IsInterface(typ types.Type) bool {
	if IsError(typ) {
		return true
	}

	iface, ok := typ.Underlying().(*types.Interface)

	return ok && ErrorMethod.HasMethod(iface, false)
}

// Implements checks if a given type directly implements the standard `error` interface.
// Note that when a pointer receiver *T implements `error`, the value type T does not necessarily implement it.
func Implements(typ types.Type) bool {
	if IsError(typ) {
		return true
	}

	return ErrorMethod.HasMethod(typ, false)
}

// ImplementsCached checks if a given type directly implements the standard `error` interface.
func ImplementsCached(cache *typeutil.Map, typ types.Type) bool {
	if IsError(typ) {
		return true
	}

	if v, ok := cache.At(typ).(bool); ok {
		return v
	}

	v := ErrorMethod.HasMethod(typ, false)
	cache.Set(typ, v)

	return v
}

// IsErrorType reports whether tn (as a value or pointer, i.e., T or *T) has an
// `Error() string` method implementing the standard `error` interface.
// Unlike [Implements], it treats pointer-receiver types as error types, and it
// also returns true for error interfaces.
func IsErrorType(tn *types.TypeName) bool {
	return ErrorMethod.HasMethod(tn.Type(), true)
}

// Method represents a specific error-related method type, defining its name and
// signature validation function.
type Method struct {
	matchSig func(*types.Signature) bool
	name     string
}

// MatchSig matches the signature of sig.
func (m Method) MatchSig(sig *types.Signature) bool {
	return m.matchSig(sig)
}

// Name returns the name of the method.
func (m Method) Name() string {
	return m.name
}

// HasMethod checks if a given type implements a method.
//
// If addressable is set, typ is the type of an addressable variable.
func (m Method) HasMethod(typ types.Type, addressable bool) bool {
	obj, _, _ := types.LookupFieldOrMethod(typ, addressable, nil, m.name)
	fun, ok := obj.(*types.Func)

	return ok && m.matchSig(fun.Signature())
}

// LookupResult is the result of a [Method.Lookup] on a type.
type LookupResult struct {
	Recv     *types.Var // Recv is the receiver variable of the resolved method.
	Indirect bool       // Indirect indicates if the method was looked up via pointer indirection.
	Embedded bool       // Embedded indicates if the method is promoted from an embedded field.
}

// Lookup finds a method with the specified name in a type, checking its signature and accounting for embedding.
// Returns the method if found, whether it was found via indirection, and a boolean indicating success.
func (m Method) Lookup(typ types.Type) (LookupResult, bool) {
	obj, index, indirect := types.LookupFieldOrMethod(typ, true, nil, m.name)

	fun, ok := obj.(*types.Func)
	if !ok {
		return LookupResult{}, false // *types.Var
	}

	sig := fun.Signature()
	if !m.matchSig(sig) {
		return LookupResult{}, false // wrong signature
	}

	return LookupResult{Recv: sig.Recv(), Indirect: indirect, Embedded: len(index) > 1}, true
}
