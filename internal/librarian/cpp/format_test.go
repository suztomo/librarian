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
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestStripTrailingWhitespace(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "sample.cc")
	input := "int x = 1;   \nint y = 2;\t \n// clean\n"
	want := "int x = 1;\nint y = 2;\n// clean\n"
	if err := os.WriteFile(file, []byte(input), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := stripTrailingWhitespace(file); err != nil {
		t.Fatalf("stripTrailingWhitespace() failed: %v", err)
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, string(got)); diff != "" {
		t.Errorf("mismatch (-want +got):\n%s", diff)
	}
}

func TestFormatFiles_MissingBinaryFailsLoudly(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "foo.cc")
	if err := os.WriteFile(file, []byte("int main() { return 0; }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	err := formatFiles(context.Background(), "nonexistent-clang-format-binary-xyz", []string{file})
	if err == nil {
		t.Fatal("expected error when clang-format binary is missing, got nil")
	}
}

func TestFormatFiles_DoublePassOnFirewallPolicies(t *testing.T) {
	dir := t.TempDir()
	logFile := filepath.Join(dir, "calls.log")
	fakeBin := filepath.Join(dir, "fake-clang-format")
	script := "#!/bin/sh\necho \"$@\" >> " + logFile + "\n"
	if err := os.WriteFile(fakeBin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	f1 := filepath.Join(dir, "addresses_client.cc")
	f2 := filepath.Join(dir, doublePassFile)
	for _, f := range []string{f1, f2} {
		if err := os.WriteFile(f, []byte("int x = 1;  \n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	if err := formatFiles(context.Background(), fakeBin, []string{f1, f2}); err != nil {
		t.Fatalf("formatFiles() failed: %v", err)
	}

	logData, err := os.ReadFile(logFile)
	if err != nil {
		t.Fatal(err)
	}
	wantLog := "-i " + f1 + " " + f2 + "\n-i " + f2 + "\n"
	if diff := cmp.Diff(wantLog, string(logData)); diff != "" {
		t.Errorf("clang-format invocation mismatch (-want +got):\n%s", diff)
	}

	// Verify trailing whitespace was stripped.
	gotF2, err := os.ReadFile(f2)
	if err != nil {
		t.Fatal(err)
	}
	if string(gotF2) != "int x = 1;\n" {
		t.Errorf("got %q, want trailing whitespace stripped", string(gotF2))
	}
}
