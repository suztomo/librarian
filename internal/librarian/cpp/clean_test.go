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
	"os"
	"path/filepath"
	"testing"

	"github.com/googleapis/librarian/internal/config"
)

func TestClean_DedicatedDirPreservesKeepAndDeletesStale(t *testing.T) {
	dir := t.TempDir()
	mustWrite := func(rel string) {
		t.Helper()
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("test\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustWrite("secret_manager_client.h")
	mustWrite("stale_generated_file.cc")
	mustWrite(".repo-metadata.json")
	mustWrite("addresses_proto_export.h")
	mustWrite("integration_tests/handwritten_test.cc")
	mustWrite("samples/BUILD.bazel")
	mustWrite("internal/old_stub.h")

	lib := &config.Library{
		Name: "secretmanager",
		Keep: []string{".repo-metadata.json"},
		Cpp: &config.CppLibrary{
			Modules: []*config.CppModule{
				{
					Output: dir,
					Keep:   []string{"*_proto_export.h", "integration_tests", "samples/BUILD.bazel"},
				},
			},
		},
	}

	if err := Clean(lib); err != nil {
		t.Fatalf("Clean() failed: %v", err)
	}

	for _, deleted := range []string{"secret_manager_client.h", "stale_generated_file.cc", "internal/old_stub.h"} {
		if _, err := os.Stat(filepath.Join(dir, deleted)); !os.IsNotExist(err) {
			t.Errorf("expected %s to be deleted, stat err = %v", deleted, err)
		}
	}
	for _, kept := range []string{".repo-metadata.json", "addresses_proto_export.h", "integration_tests/handwritten_test.cc", "samples/BUILD.bazel"} {
		if _, err := os.Stat(filepath.Join(dir, kept)); err != nil {
			t.Errorf("expected %s to be preserved, stat err = %v", kept, err)
		}
	}
}

func TestClean_StagingCleanSkipsDirectoryCleanup(t *testing.T) {
	dir := t.TempDir()
	handwritten := filepath.Join(dir, "client.h")
	if err := os.WriteFile(handwritten, []byte("// handwritten\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	lib := &config.Library{
		Name: "storage",
		Cpp: &config.CppLibrary{
			Modules: []*config.CppModule{
				{
					Output:       dir,
					StagingClean: true,
				},
			},
		},
	}

	if err := Clean(lib); err != nil {
		t.Fatalf("Clean() failed: %v", err)
	}
	if _, err := os.Stat(handwritten); err != nil {
		t.Errorf("expected handwritten file %s to remain untouched: %v", handwritten, err)
	}
}
