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

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateField(t *testing.T) {
	f := api.NewFieldBuilder().WithName("namespace").WithTypez(api.TypezString).Build()
	c := newCodec(api.NewTestAPI(nil, nil, nil), nil, nil)
	c.annotateField(f)
	got := f.Codec().(*fieldAnnotations)
	want := &fieldAnnotations{CppName: "namespace_", CppType: "std::string"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("annotateField mismatch (-want +got):\n%s", diff)
	}
}
