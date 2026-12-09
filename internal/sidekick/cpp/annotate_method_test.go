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
	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

func TestAnnotateMethod_LROAndEmptyAndStreaming(t *testing.T) {
	req := api.NewMessageBuilder().WithID(".google.test.v1.Req").WithName("Req").Build()
	resp := api.NewMessageBuilder().WithID(".google.test.v1.Resp").WithName("Resp").Build()
	op := api.NewMessageBuilder().WithID(".google.longrunning.Operation").WithName("Operation").Build()
	empty := api.NewMessageBuilder().WithID(".google.protobuf.Empty").WithName("Empty").Build()

	svc := api.NewServiceBuilder().WithID(".google.test.v1.Svc").WithName("Svc").Build()
	model := api.NewTestAPI([]*api.Message{req, resp, op, empty}, nil, []*api.Service{svc})
	c := newCodec(model, &config.Library{Output: "google/cloud/test/v1"}, &config.CppModule{
		GenAsyncRpcs: []string{"StreamRead"},
	})

	// Empty unary
	mEmpty := api.NewMethodBuilder().WithName("Delete").
		WithInputTypeID(req.ID()).WithInputType(req).
		WithOutputTypeID(empty.ID()).WithOutputType(empty).
		WithReturnsEmpty(true).Build()
	aEmpty := c.annotateMethod(svc, mEmpty)
	if !aEmpty.ReturnsEmpty || aEmpty.ReturnType != "Status" {
		t.Errorf("empty method got ReturnType=%q, ReturnsEmpty=%v", aEmpty.ReturnType, aEmpty.ReturnsEmpty)
	}

	// Standard gRPC LRO
	mLRO := api.NewMethodBuilder().WithName("Create").
		WithInputTypeID(req.ID()).WithInputType(req).
		WithOutputTypeID(op.ID()).WithOutputType(op).
		WithOperationInfo(api.NewOperationInfoBuilder().WithResponseTypeID(".google.test.v1.Resp").WithMetadataTypeID(".google.test.v1.Req").Build()).
		Build()
	aLRO := c.annotateMethod(svc, mLRO)
	if !aLRO.IsGRPCLRO || !aLRO.IsAnyLRO {
		t.Errorf("expected IsGRPCLRO && IsAnyLRO")
	}
	if diff := cmp.Diff("future<StatusOr<google::test::v1::Resp>>", aLRO.ReturnType); diff != "" {
		t.Errorf("LRO ReturnType mismatch (-want +got):\n%s", diff)
	}

	// Server streaming with async
	mStream := api.NewMethodBuilder().WithName("StreamRead").
		WithInputTypeID(req.ID()).WithInputType(req).
		WithOutputTypeID(resp.ID()).WithOutputType(resp).
		WithServerSideStreaming(true).Build()
	aStream := c.annotateMethod(svc, mStream)
	if !aStream.IsStreamingRead || !aStream.HasAsync || !aStream.IsAsyncStreamingRead {
		t.Errorf("expected streaming read + async streaming read")
	}
}
