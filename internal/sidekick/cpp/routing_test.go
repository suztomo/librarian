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

func TestBuildRoutingAnnotations_Implicit(t *testing.T) {
	pt := api.NewPathTemplateBuilder().WithSegments(
		*api.NewPathSegmentBuilder().WithLiteral("v1").Build(),
		*api.NewPathSegmentBuilder().WithVariable(
			api.NewPathVariableBuilder().WithFieldPath("secret", "name").Build(),
		).Build(),
	).Build()
	pi := api.NewPathInfoBuilder().
		WithBinding(api.NewPathBindingBuilder().WithVerb("PATCH").WithPathTemplate(pt).Build()).
		Build()
	m := api.NewMethodBuilder().WithName("UpdateSecret").WithPathInfo(pi).Build()

	params, hasExplicit, hasImplicit := buildRoutingAnnotations(m)
	if hasExplicit || !hasImplicit {
		t.Fatalf("got (explicit=%v, implicit=%v), want (false, true)", hasExplicit, hasImplicit)
	}
	want := []routingParamAnnotation{
		{
			Key:           "secret.name",
			FieldAccessor: "request.secret().name()",
			HasPatterns:   false,
			IsLast:        true,
		},
	}
	if diff := cmp.Diff(want, params); diff != "" {
		t.Errorf("routingParams mismatch (-want +got):\n%s", diff)
	}
}

func TestBuildRestPathSegments(t *testing.T) {
	pt := api.NewPathTemplateBuilder().WithSegments(
		*api.NewPathSegmentBuilder().WithLiteral("compute").Build(),
		*api.NewPathSegmentBuilder().WithLiteral("v1").Build(),
		*api.NewPathSegmentBuilder().WithLiteral("projects").Build(),
		*api.NewPathSegmentBuilder().WithVariable(
			api.NewPathVariableBuilder().WithFieldPath("project").Build(),
		).Build(),
		*api.NewPathSegmentBuilder().WithLiteral("addresses").Build(),
	).Build()
	got := buildRestPathSegments(pt)
	want := []restPathSegment{
		{Literal: "compute"},
		{Literal: "v1", IsAPIVersion: true},
		{Literal: "projects"},
		{FieldAccessor: "request.project()", IsField: true},
		{Literal: "addresses", IsLast: true},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("buildRestPathSegments mismatch (-want +got):\n%s", diff)
	}
}
