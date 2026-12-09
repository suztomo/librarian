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
	"bytes"
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"golang.org/x/sync/errgroup"
)

const (
	// doublePassFile triggers a second clang-format pass to work around
	// google-cloud-cpp#12621 where clang-format does not reach a fixed point
	// in a single pass.
	doublePassFile = "firewall_policies_rest_connection_impl.cc"

	// clangFormatBatchSize bounds the number of file arguments per clang-format
	// invocation to balance parallelism and process spawn overhead.
	clangFormatBatchSize = 32
)

// Format formats generated C++ files across all non-staging modules of library.
// Staging modules are formatted inside their staging directory during Generate
// before copying into the mixed output directory.
func Format(ctx context.Context, library *config.Library) error {
	modules, err := resolveModules(library)
	if err != nil {
		return err
	}
	clangFormat := clangFormatBinary(library)
	seen := map[string]bool{}
	var files []string
	for _, mod := range modules {
		if mod.StagingClean || mod.Output == "" {
			continue
		}
		keep := append(append([]string(nil), library.Keep...), mod.Keep...)
		modFiles, err := collectCppFiles(mod.Output, keep)
		if err != nil {
			return err
		}
		for _, f := range modFiles {
			if !seen[f] {
				seen[f] = true
				files = append(files, f)
			}
		}
	}
	return formatFiles(ctx, clangFormat, files)
}

func clangFormatBinary(library *config.Library) string {
	if library != nil && library.Cpp != nil && library.Cpp.ClangFormat != "" {
		return library.Cpp.ClangFormat
	}
	return "clang-format"
}

// formatStagingDir copies the repository .clang-format (if present) into
// stageDir, runs clang-format -i on all generated C++ files inside stageDir,
// strips trailing whitespace, and removes the temporary .clang-format copy.
func formatStagingDir(ctx context.Context, clangFormat, repoRoot, stageDir string) error {
	srcCfg := filepath.Join(repoRoot, ".clang-format")
	dstCfg := filepath.Join(stageDir, ".clang-format")
	if data, err := os.ReadFile(srcCfg); err == nil {
		if err := os.WriteFile(dstCfg, data, 0o644); err != nil {
			return fmt.Errorf("copy .clang-format into staging dir: %w", err)
		}
		defer func() { _ = os.Remove(dstCfg) }()
	}
	files, err := collectCppFiles(stageDir, nil)
	if err != nil {
		return err
	}
	return formatFiles(ctx, clangFormat, files)
}

func collectCppFiles(root string, keep []string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, walkErr error) error {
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
			return nil
		}
		if shouldKeep(relSlash, keep) {
			return nil
		}
		ext := filepath.Ext(d.Name())
		if ext == ".h" || ext == ".cc" {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

// formatFiles runs clang-format -i on files in batches, runs the #12621
// double-pass on firewall_policies_rest_connection_impl.cc, and strips
// trailing whitespace from every formatted file.
func formatFiles(ctx context.Context, clangFormat string, files []string) error {
	if len(files) == 0 {
		return nil
	}
	if _, err := exec.LookPath(clangFormat); err != nil {
		return fmt.Errorf("clang-format binary %q not found: %w", clangFormat, err)
	}

	var doublePass []string
	for _, f := range files {
		if filepath.Base(f) == doublePassFile {
			doublePass = append(doublePass, f)
		}
	}

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(runtime.NumCPU())
	for i := 0; i < len(files); i += clangFormatBatchSize {
		batch := files[i:min(i+clangFormatBatchSize, len(files))]
		g.Go(func() error {
			return runClangFormat(gctx, clangFormat, batch)
		})
	}
	if err := g.Wait(); err != nil {
		return err
	}

	if len(doublePass) > 0 {
		if err := runClangFormat(ctx, clangFormat, doublePass); err != nil {
			return err
		}
	}

	g, _ = errgroup.WithContext(ctx)
	g.SetLimit(runtime.NumCPU())
	for i := 0; i < len(files); i += clangFormatBatchSize {
		batch := files[i:min(i+clangFormatBatchSize, len(files))]
		g.Go(func() error {
			for _, f := range batch {
				if err := stripTrailingWhitespace(f); err != nil {
					return err
				}
			}
			return nil
		})
	}
	return g.Wait()
}

func runClangFormat(ctx context.Context, clangFormat string, files []string) error {
	args := make([]string, 0, len(files)+1)
	args = append(args, "-i")
	args = append(args, files...)
	cmd := exec.CommandContext(ctx, clangFormat, args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("clang-format failed: %w\n%s", err, stderr.String())
	}
	return nil
}

func stripTrailingWhitespace(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	lines := strings.Split(string(data), "\n")
	changed := false
	for i, line := range lines {
		trimmed := strings.TrimRight(line, " \t")
		if len(trimmed) != len(line) {
			lines[i] = trimmed
			changed = true
		}
	}
	if !changed {
		return nil
	}
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
