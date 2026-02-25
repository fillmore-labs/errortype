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

package run

import (
	"context"
	"errors"
	"fmt"
	"os"

	"fillmore-labs.com/errortype/internal/settings"
)

func writeSuggestions(ctx context.Context, o *settings.Config, suggestions settings.Spec, pkgPath string) (err error) {
	if o.Suggest == "" || suggestions.IsZero() {
		return nil
	}

	o.SuggestWrite.Lock()
	defer o.SuggestWrite.Unlock()

	var out *os.File
	if o.Suggest == "-" {
		out = os.Stdout
	} else {
		out, err = os.OpenFile(o.Suggest, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644) // #nosec G302 -- no sensitive data.
		if err != nil {
			return fmt.Errorf("can't write suggestion file: %w", err)
		}

		defer func() {
			if closeErr := out.Close(); closeErr != nil {
				err = errors.Join(err, closeErr)
			}
		}()
	}

	var comment string
	if pkgPath != "" {
		comment = "Overrides for " + pkgPath
	}

	return suggestions.Encode(ctx, out, comment)
}
