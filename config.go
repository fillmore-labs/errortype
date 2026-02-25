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

package main

import (
	"os"
	"path/filepath"
)

const (
	configEnv  = "ERRORTYPE_CONFIG"
	configName = ".errortype.yaml"
)

func resolveConfigFile() string {
	if path, ok := os.LookupEnv(configEnv); ok {
		return path
	}

	dir, err := os.Getwd()
	if err != nil {
		return ""
	}

	dir = filepath.Clean(dir)

	for {
		if cfgPath := filepath.Join(dir, configName); isFile(cfgPath) {
			return cfgPath
		}

		if hasBoundary(dir) {
			return ""
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}

		dir = parent
	}
}

func hasBoundary(dir string) bool {
	for _, marker := range [...]string{"go.mod", "go.work"} {
		if isFile(filepath.Join(dir, marker)) {
			return true
		}
	}

	return false
}

func isFile(path string) bool {
	info, err := os.Stat(path)

	return err == nil && info.Mode().IsRegular()
}
