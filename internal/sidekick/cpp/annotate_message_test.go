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

func TestAnnotateMessage(t *testing.T) {
	m := api.NewTestMessage("Secret").
		WithID(".google.cloud.secretmanager.v1.Secret").
		WithSourceFile("google/cloud/secretmanager/v1/resources.proto")
	c := newCodec(api.NewTestAPI([]*api.Message{m}, nil, nil), nil, nil)
	c.annotateMessage(m)
	got := m.Codec().(*messageAnnotations)
	want := &messageAnnotations{
		CppFQN:      "google::cloud::secretmanager::v1::Secret",
		ProtoHeader: "google/cloud/secretmanager/v1/resources.pb.h",
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("annotateMessage mismatch (-want +got):\n%s", diff)
	}
}
