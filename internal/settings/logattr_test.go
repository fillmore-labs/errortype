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

package settings_test

import (
	"log/slog"
	"strings"
	"testing"

	. "fillmore-labs.com/errortype/internal/settings"
)

func TestSpec_LogAttr(t *testing.T) {
	t.Parallel()

	const yamlContent = `---
recommended: true
naming: false
overrides:
  pointer:
    - example.com/a.PointerError
wrappers:
  is:
    - example.com/a.Is
inconsistent:
  - example.com/a.InconsistentError
`

	var spec Spec
	if err := spec.Decode(strings.NewReader(yamlContent)); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	var sb strings.Builder
	logger := slog.New(slog.NewJSONHandler(&sb, nil))
	logger.LogAttrs(t.Context(), slog.LevelInfo, "test", spec.LogAttr())

	got := sb.String()
	for _, want := range []string{`"recommended":true`, `"naming":false`, `"pointer":"example.com/a.PointerError"`, `"is":"example.com/a.Is"`} {
		if !strings.Contains(got, want) {
			t.Errorf("LogAttr() = %s, want to contain %s", got, want)
		}
	}

	if strings.Contains(got, "InconsistentError") {
		t.Errorf("LogAttr() = %s, must omit inconsistent entries", got)
	}
}
