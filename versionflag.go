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

package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
)

// version represents a [flag.BoolFunc] to print version information and exit the program.
func version(val string) error {
	progname, err := os.Executable()
	if err != nil {
		return err
	}

	mainVersion, goVersion := "unknown", "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		mainVersion = info.Main.Version
		goVersion = info.GoVersion
	}

	var cfgPath string
	if val == "full" {
		cfgPath = resolveConfigFile()
	}

	out, err := formatVersion(val, progname, mainVersion, goVersion, cfgPath)
	if err != nil {
		return err
	}

	fmt.Println(out)

	os.Exit(0)

	return nil
}

func formatVersion(val, progname, mainVersion, goVersion, cfgPath string) (string, error) {
	if val != "full" {
		return fmt.Sprintf("%s version %s built with %s", filepath.Base(progname), mainVersion, goVersion), nil
	}

	buildID, err := computeBuildID(progname, cfgPath)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%s version %s built with %s buildID=%x", filepath.Base(progname), mainVersion, goVersion, buildID), nil
}

func computeBuildID(exePath, cfgPath string) ([]byte, error) {
	h := sha256.New()

	if err := hashFile(h, exePath); err != nil {
		return nil, err
	}

	if cfgPath != "" {
		if err := hashConfigFile(h, cfgPath); err != nil {
			return nil, err
		}
	}

	var sum [sha256.Size]byte

	return h.Sum(sum[:0]), nil
}

func hashConfigFile(w io.Writer, cfgPath string) error {
	_, _ = w.Write([]byte{0, 'c', 'o', 'n', 'f', 'i', 'g', 0})

	return hashFile(w, cfgPath)
}

func hashFile(w io.Writer, path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(w, f)

	return err
}
