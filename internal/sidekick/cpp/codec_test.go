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
	"testing"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestNewCodec(t *testing.T) {
	f := false
	lib := &config.Library{Name: "compute", Output: "google/cloud/compute", CopyrightYear: "2023"}
	mod := &config.CppModule{
		Output:                "google/cloud/compute/addresses/v1",
		GenerateGrpcTransport: &f,
		GenerateRestTransport: true,
		OmittedRpcs:           []string{"Foo"},
		GenAsyncRpcs:          []string{"Bar"},
	}
	c := newCodec(api.NewTestAPI(nil, nil, nil), lib, mod)
	if c.copyrightYear != "2023" {
		t.Errorf("copyrightYear = %q, want 2023", c.copyrightYear)
	}
	if c.productPath != "google/cloud/compute/addresses/v1" {
		t.Errorf("productPath = %q, want google/cloud/compute/addresses/v1", c.productPath)
	}
	if c.generateGrpcTransport() {
		t.Errorf("generateGrpcTransport() = true, want false")
	}
	if !c.generateRestTransport() {
		t.Errorf("generateRestTransport() = false, want true")
	}
	if !c.omittedRPCs["Foo"] || !c.genAsyncRPCs["Bar"] {
		t.Errorf("expected Foo omitted and Bar async")
	}
}
