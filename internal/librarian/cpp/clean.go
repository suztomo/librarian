// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package cpp

import (
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
)

// Clean performs scoped cleanup of generated C++ output directories before
// generation.
//
// Dedicated output directories (StagingClean == false) are cleaned of all
// files not matching library/module Keep patterns (including *_proto_export.h).
// Mixed veneer directories (StagingClean == true) are NOT directory-cleaned
// here; instead, Generate writes to a staging directory and copies generated
// files in place so handwritten files are preserved.
func Clean(library *config.Library) error {
	modules, err := resolveModules(library)
	if err != nil {
		return err
	}

	// Group non-staging modules by output directory so shared dedicated dirs
	// (e.g., google/cloud/spanner/admin) are cleaned once with the union of
	// their keep patterns.
	dirKeep := map[string][]string{}
	var dirs []string
	for _, mod := range modules {
		if mod.StagingClean || mod.Output == "" {
			continue
		}
		cleanOut := filepath.Clean(mod.Output)
		if _, seen := dirKeep[cleanOut]; !seen {
			dirs = append(dirs, cleanOut)
		}
		dirKeep[cleanOut] = append(dirKeep[cleanOut], library.Keep...)
		dirKeep[cleanOut] = append(dirKeep[cleanOut], mod.Keep...)
	}

	for _, dir := range dirs {
		if err := cleanDir(dir, dirKeep[dir]); err != nil {
			return err
		}
	}
	return nil
}

func cleanDir(root string, keep []string) error {
	info, err := os.Stat(root)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("stat %s: %w", root, err)
	}
	if !info.IsDir() {
		return fmt.Errorf("output path %s is not a directory", root)
	}

	var dirsToPrune []string
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == root {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if d.Name() == ".git" || shouldKeep(relSlash, keep) {
				return filepath.SkipDir
			}
			dirsToPrune = append(dirsToPrune, p)
			return nil
		}
		if shouldKeep(relSlash, keep) {
			return nil
		}
		if err := os.Remove(p); err != nil {
			return fmt.Errorf("remove %s: %w", p, err)
		}
		return nil
	})
	if err != nil {
		return err
	}

	// Remove empty subdirectories bottom-up.
	slices.Reverse(dirsToPrune)
	for _, dir := range dirsToPrune {
		entries, err := os.ReadDir(dir)
		if err == nil && len(entries) == 0 {
			_ = os.Remove(dir)
		}
	}
	return nil
}

// shouldKeep reports whether relPath (slash-separated, relative to module
// output directory) matches any pattern in keep.
//
// Patterns may be:
//   - exact relative paths (e.g., ".repo-metadata.json", "samples/BUILD.bazel")
//   - directory prefixes (e.g., "integration_tests" or "integration_tests/")
//   - glob patterns matched against either relPath or basename (e.g., "*_proto_export.h")
func shouldKeep(relPath string, keep []string) bool {
	base := path.Base(relPath)
	for _, pat := range keep {
		p := strings.TrimSuffix(filepath.ToSlash(pat), "/")
		if p == "" {
			continue
		}
		if relPath == p || strings.HasPrefix(relPath, p+"/") {
			return true
		}
		if matched, err := path.Match(p, relPath); err == nil && matched {
			return true
		}
		if !strings.Contains(p, "/") {
			if matched, err := path.Match(p, base); err == nil && matched {
				return true
			}
		}
	}
	return false
}
