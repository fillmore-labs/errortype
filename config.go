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
	configEnvVar      = "ERRORTYPE_CONFIG"
	defaultConfigName = ".errortype.yaml"
)

func resolveConfigFile() string {
	return resolveConfigFileWith(os.LookupEnv, os.Getwd)
}

func resolveConfigFileWith(lookup func(string) (string, bool), getwd func() (string, error)) string {
	if path, ok := lookup(configEnvVar); ok {
		return path
	}

	wd, err := getwd()
	if err != nil {
		return ""
	}

	return findConfigFileFrom(wd)
}

func findConfigFileFrom(dir string) string {
	dir = filepath.Clean(dir)

	for {
		cfgPath := filepath.Join(dir, defaultConfigName)
		if info, err := os.Stat(cfgPath); err == nil && !info.IsDir() {
			return cfgPath
		}

		if hasRepoBoundary(dir) {
			return ""
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return ""
		}

		dir = parent
	}
}

func hasRepoBoundary(dir string) bool {
	for _, marker := range [...]string{"go.mod", ".git"} {
		if _, err := os.Stat(filepath.Join(dir, marker)); err == nil {
			return true
		}
	}

	return false
}
