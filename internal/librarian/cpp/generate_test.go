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

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/config"
)

func TestResolveModules_AutoDiscoverProtos(t *testing.T) {
	tmp := t.TempDir()
	origWd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWd) })
	if err := os.Chdir(tmp); err != nil {
		t.Fatal(err)
	}

	for _, rel := range []string{
		"protos/google/cloud/compute/addresses/v1/addresses.proto",
		"protos/google/cloud/compute/disks/v1/disks.proto",
		"protos/google/cloud/compute/future_reservations/v1/future_reservations.proto",
	} {
		full := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("syntax = \"proto3\";\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	grpcFalse := false
	lib := &config.Library{
		Name:          "compute",
		CopyrightYear: "2023",
		Cpp: &config.CppLibrary{
			AutoDiscoverProtos: "protos/google/cloud/compute/*/v1/*.proto",
			ExcludedServices:   []string{"future_reservations"},
			CopyrightYearOverrides: map[string]string{
				"disks": "2024",
			},
			Defaults: &config.CppModule{
				GenerateGrpcTransport: &grpcFalse,
				GenerateRestTransport: true,
				Keep:                  []string{"*_proto_export.h"},
			},
		},
	}

	got, err := resolveModules(lib)
	if err != nil {
		t.Fatalf("resolveModules() failed: %v", err)
	}

	want := []*config.CppModule{
		{
			Output:                "google/cloud/compute/addresses/v1",
			ProductPath:           "google/cloud/compute/addresses/v1",
			ServiceProto:          "google/cloud/compute/addresses/v1/addresses.proto",
			CopyrightYear:         "2023",
			Keep:                  []string{"*_proto_export.h"},
			GenerateGrpcTransport: &grpcFalse,
			GenerateRestTransport: true,
		},
		{
			Output:                "google/cloud/compute/disks/v1",
			ProductPath:           "google/cloud/compute/disks/v1",
			ServiceProto:          "google/cloud/compute/disks/v1/disks.proto",
			CopyrightYear:         "2024",
			Keep:                  []string{"*_proto_export.h"},
			GenerateGrpcTransport: &grpcFalse,
			GenerateRestTransport: true,
		},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("resolveModules mismatch (-want +got):\n%s", diff)
	}
}

func TestCopyDirContents_PreservesHandwrittenFiles(t *testing.T) {
	stageDir := t.TempDir()
	outDir := t.TempDir()

	if err := os.WriteFile(filepath.Join(outDir, "client.h"), []byte("// handwritten\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(stageDir, "internal"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stageDir, "internal", "storage_stub.h"), []byte("// generated\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := copyDirContents(stageDir, outDir); err != nil {
		t.Fatalf("copyDirContents() failed: %v", err)
	}

	gotHandwritten, err := os.ReadFile(filepath.Join(outDir, "client.h"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotHandwritten) != "// handwritten\n" {
		t.Errorf("handwritten file modified: %q", string(gotHandwritten))
	}
	gotGen, err := os.ReadFile(filepath.Join(outDir, "internal", "storage_stub.h"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotGen) != "// generated\n" {
		t.Errorf("generated file mismatch: %q", string(gotGen))
	}
}
