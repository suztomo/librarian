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

func TestAnnotateService_NameMappingAndOmittedRPCs(t *testing.T) {
	req := api.NewMessageBuilder().WithID(".google.pubsub.v1.Topic").WithName("Topic").Build()
	svc := api.NewServiceBuilder().
		WithID(".google.pubsub.v1.Publisher").
		WithName("Publisher").
		WithDefaultHost("pubsub.googleapis.com").
		WithSourceFile("google/pubsub/v1/pubsub.proto").
		WithMethods(
			api.NewMethodBuilder().WithName("CreateTopic").WithInputTypeID(req.ID()).WithInputType(req).WithOutputTypeID(req.ID()).WithOutputType(req).Build(),
			api.NewMethodBuilder().WithName("Publish").WithInputTypeID(req.ID()).WithInputType(req).WithOutputTypeID(req.ID()).WithOutputType(req).Build(),
		).
		Build()
	model := api.NewTestAPI([]*api.Message{req}, nil, []*api.Service{svc})
	mod := &config.CppModule{
		Output:               "google/cloud/pubsub/admin",
		CopyrightYear:        "2023",
		OmittedRpcs:          []string{"Publish"},
		ServiceNameMapping:   map[string]string{"Publisher": "TopicAdmin"},
		ServiceNameToComment: map[string]string{"TopicAdmin": " A service to manipulate topics."},
	}
	c := newCodec(model, &config.Library{Output: "google/cloud/pubsub"}, mod)
	c.annotateService(svc)

	ann := svc.Codec().(*serviceAnnotations)
	if diff := cmp.Diff("TopicAdmin", ann.ServiceName); diff != "" {
		t.Errorf("ServiceName mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff("topic_admin", ann.FilePrefix); diff != "" {
		t.Errorf("FilePrefix mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff("pubsub_admin", ann.Namespace); diff != "" {
		t.Errorf("Namespace mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff("pubsub_admin_internal", ann.InternalNamespace); diff != "" {
		t.Errorf("InternalNamespace mismatch (-want +got):\n%s", diff)
	}
	if diff := cmp.Diff("pubsub_admin_mocks", ann.MocksNamespace); diff != "" {
		t.Errorf("MocksNamespace mismatch (-want +got):\n%s", diff)
	}
	if len(ann.Methods) != 1 || ann.Methods[0].Name() != "CreateTopic" {
		t.Errorf("expected only CreateTopic after omitting Publish, got %d methods", len(ann.Methods))
	}
}
