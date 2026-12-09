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

package parser

import (
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/api/apitest"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestProcessRule_HttpBodyWildcard(t *testing.T) {
	httpBodyMsg := api.NewTestMessage("HttpBody").
		WithPackage("google.api").
		WithFields(
			api.NewTestField("content_type").WithType(api.TypezString),
			api.NewTestField("data").WithType(api.TypezBytes),
		)
	rawPredictReq := api.NewTestMessage("RawPredictRequest").
		WithFields(
			api.NewTestField("endpoint").WithType(api.TypezString),
			api.NewTestField("http_body").WithMessageType(httpBodyMsg),
			api.NewTestField("extra_param").WithType(api.TypezString),
		)
	regularReq := api.NewTestMessage("RegularRequest").
		WithFields(
			api.NewTestField("endpoint").WithType(api.TypezString),
			api.NewTestField("extra_param").WithType(api.TypezString),
		)
	model := api.NewTestAPI([]*api.Message{httpBodyMsg, rawPredictReq, regularReq}, nil, nil)

	for _, test := range []struct {
		name            string
		msgID           string
		body            string
		wantBodyField   string
		wantQueryParams map[string]bool
	}{
		{
			name:            "wildcard with top-level HttpBody field resolves to field name",
			msgID:           ".test.RawPredictRequest",
			body:            "*",
			wantBodyField:   "http_body",
			wantQueryParams: map[string]bool{"extra_param": true},
		},
		{
			name:            "wildcard when request is HttpBody itself stays wildcard",
			msgID:           ".google.api.HttpBody",
			body:            "*",
			wantBodyField:   "*",
			wantQueryParams: map[string]bool{},
		},
		{
			name:            "field body when request is HttpBody itself resolves to wildcard",
			msgID:           ".google.api.HttpBody",
			body:            "data",
			wantBodyField:   "*",
			wantQueryParams: map[string]bool{},
		},
		{
			name:            "wildcard without HttpBody field stays wildcard",
			msgID:           ".test.RegularRequest",
			body:            "*",
			wantBodyField:   "*",
			wantQueryParams: map[string]bool{},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			rule := &httpRule{
				Pattern: &httpRulePost{
					Post: "/v1/{endpoint=projects/*/locations/*/endpoints/*}:rawPredict",
				},
				Body: test.body,
			}
			got, err := processRule(rule, model, test.msgID)
			if err != nil {
				t.Fatal(err)
			}
			want := api.NewPathInfoBuilder().
				WithBodyFieldPath(test.wantBodyField).
				WithBindings(
					api.NewPathBindingBuilder().
						WithVerb("POST").
						WithPathTemplate(api.NewPathTemplateBuilder().
							WithLiteral("v1").
							WithVariable(api.NewPathVariableBuilder("endpoint").
								WithLiteral("projects").
								WithMatch().
								WithLiteral("locations").
								WithMatch().
								WithLiteral("endpoints").
								WithMatch().
								Build()).
							WithVerb("rawPredict").
							Build()).
						WithQueryParameterMap(test.wantQueryParams).
						Build(),
				).
				Build()
			if diff := cmp.Diff(want, got, apitest.AllowUnexported()); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseOAuthScopes(t *testing.T) {
	for _, test := range []struct {
		name string
		raw  string
		want []string
	}{
		{
			name: "empty",
			raw:  "",
			want: nil,
		},
		{
			name: "single scope",
			raw:  "https://www.googleapis.com/auth/cloud-platform",
			want: []string{"https://www.googleapis.com/auth/cloud-platform"},
		},
		{
			name: "multiple scopes with whitespace",
			raw:  "https://www.googleapis.com/auth/cloud-platform, https://www.googleapis.com/auth/compute ,",
			want: []string{
				"https://www.googleapis.com/auth/cloud-platform",
				"https://www.googleapis.com/auth/compute",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			opts := &descriptorpb.ServiceOptions{}
			if test.raw != "" {
				proto.SetExtension(opts, eOauthScopes, test.raw)
			}
			got := parseOAuthScopes(opts)
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseExtendedOperationsAnnotations(t *testing.T) {
	methodOpts := &descriptorpb.MethodOptions{}
	proto.SetExtension(methodOpts, eOperationService, "RegionOperations")
	proto.SetExtension(methodOpts, eOperationPollingMethod, true)
	method := &descriptorpb.MethodDescriptorProto{
		Name:    proto.String("DeleteAddress"),
		Options: methodOpts,
	}
	if got, want := parseOperationService(method), "RegionOperations"; got != want {
		t.Errorf("parseOperationService = %q, want %q", got, want)
	}
	if got := parseOperationPollingMethod(method); !got {
		t.Errorf("parseOperationPollingMethod = %v, want true", got)
	}

	emptyMethod := &descriptorpb.MethodDescriptorProto{Name: proto.String("GetAddress")}
	if got := parseOperationService(emptyMethod); got != "" {
		t.Errorf("parseOperationService(empty) = %q, want empty", got)
	}
	if got := parseOperationPollingMethod(emptyMethod); got {
		t.Errorf("parseOperationPollingMethod(empty) = %v, want false", got)
	}

	fieldOpts := &descriptorpb.FieldOptions{}
	proto.SetExtension(fieldOpts, eOperationRequestField, "project")
	proto.SetExtension(fieldOpts, eOperationResponseField, "name")
	field := &descriptorpb.FieldDescriptorProto{
		Name:    proto.String("project"),
		Options: fieldOpts,
	}
	if got, want := parseOperationRequestField(field), "project"; got != want {
		t.Errorf("parseOperationRequestField = %q, want %q", got, want)
	}
	if got, want := parseOperationResponseField(field), "name"; got != want {
		t.Errorf("parseOperationResponseField = %q, want %q", got, want)
	}

	emptyField := &descriptorpb.FieldDescriptorProto{Name: proto.String("other")}
	if got := parseOperationRequestField(emptyField); got != "" {
		t.Errorf("parseOperationRequestField(empty) = %q, want empty", got)
	}
	if got := parseOperationResponseField(emptyField); got != "" {
		t.Errorf("parseOperationResponseField(empty) = %q, want empty", got)
	}
}
