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

package result

import (
	"fmt"
	"strconv"
)

// ErrorType represents a detected usage type of an error.
type ErrorType uint8

// Constants defining the possible usages of an error type.
const (
	Pointer ErrorType = 1 << iota
	Value
	Undecided    ErrorType = 0
	Suppress               = Pointer | Value
	ExpectedMask ErrorType = 0b11
)

var errorTypes = [...]string{
	Undecided: "undecided",
	Pointer:   "pointer",
	Value:     "value",
	Suppress:  "suppress",
}

func (e ErrorType) String() string {
	if int(e) >= len(errorTypes) {
		return "ErrorType(" + strconv.FormatInt(int64(e), 10) + ")"
	}

	return errorTypes[e]
}

// configurableTypes are the error types that can be configured as explicit overrides.
var configurableTypes = [...]ErrorType{Pointer, Value, Suppress}

// UnmarshalText implements [encoding.TextUnmarshaler].
//
// It accepts only override kinds that can be configured: "pointer", "value" and "suppress".
func (e *ErrorType) UnmarshalText(text []byte) error {
	s := string(text)

	for _, t := range configurableTypes {
		if s != errorTypes[t] {
			continue
		}

		*e = t

		return nil
	}

	return fmt.Errorf(`unknown override kind %q, expected "pointer", "value" or "suppress"`, s)
}

// MarshalText implements [encoding.TextMarshaler].
func (e ErrorType) MarshalText() ([]byte, error) {
	return e.AppendText(nil)
}

// AppendText implements [encoding.TextAppender].
func (e ErrorType) AppendText(buf []byte) ([]byte, error) {
	if e == Undecided || int(e) >= len(errorTypes) {
		return nil, SerializationError(e)
	}

	buf = append(buf, errorTypes[e]...)

	return buf, nil
}

// SerializationError indicates that an ErrorType cannot be serialized to text.
type SerializationError ErrorType

func (e SerializationError) Error() string {
	return "cannot serialize " + ErrorType(e).String()
}

// AFact makes *ErrorType satisfy the [analysis.Fact] interface.
// [analysis.Fact]s must be pointers to be exported as a fact.
func (*ErrorType) AFact() {}

// Fact returns an [analysis.Fact], avoiding allocation.
func (e ErrorType) Fact() *ErrorType { return &typeFacts[e] }

// typeFacts is an array that avoids allocating facts.
var typeFacts = [...]ErrorType{Undecided, Pointer, Value, Suppress}
