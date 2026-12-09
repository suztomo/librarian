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

func TestAnnotateModel(t *testing.T) {
	req := api.NewMessageBuilder().WithID(".google.test.v1.GetReq").WithName("GetReq").Build()
	resp := api.NewMessageBuilder().WithID(".google.test.v1.GetResp").WithName("GetResp").Build()
	en := api.NewEnumBuilder().WithID(".google.test.v1.State").WithName("State").Build()
	svc := api.NewServiceBuilder().
		WithID(".google.test.v1.TestService").
		WithName("TestService").
		WithSourceFile("google/test/v1/test.proto").
		WithMethods(
			api.NewMethodBuilder().WithName("Get").WithInputTypeID(req.ID()).WithInputType(req).WithOutputTypeID(resp.ID()).WithOutputType(resp).Build(),
		).
		Build()
	model := api.NewTestAPI([]*api.Message{req, resp}, []*api.Enum{en}, []*api.Service{svc})
	c := newCodec(model, &config.Library{Output: "google/cloud/test/v1", CopyrightYear: "2026"}, nil)
	if err := c.annotateModel(model); err != nil {
		t.Fatalf("annotateModel() error = %v", err)
	}
	if model.Codec == nil || svc.Codec() == nil || req.Codec() == nil || en.Codec() == nil {
		t.Fatalf("expected all model nodes to be annotated")
	}
}
