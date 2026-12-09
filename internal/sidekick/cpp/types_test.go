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

func TestCppScalarType(t *testing.T) {
	for _, test := range []struct {
		name   string
		typez  api.Typez
		typeID string
		want   string
	}{
		{"string", api.TypezString, "", "std::string"},
		{"int32", api.TypezInt32, "", "std::int32_t"},
		{"int64", api.TypezInt64, "", "std::int64_t"},
		{"uint32", api.TypezUint32, "", "std::uint32_t"},
		{"bool", api.TypezBool, "", "bool"},
		{"message", api.TypezMessage, ".google.cloud.secretmanager.v1.Secret", "google::cloud::secretmanager::v1::Secret"},
	} {
		f := api.NewFieldBuilder().WithName(test.name).WithTypez(test.typez).WithTypezID(test.typeID).Build()
		if diff := cmp.Diff(test.want, cppScalarType(f)); diff != "" {
			t.Errorf("cppScalarType(%s) mismatch (-want +got):\n%s", test.name, diff)
		}
	}
}

func TestCppParamTypeAndSetter(t *testing.T) {
	model := api.NewTestAPI(nil, nil, nil)
	for _, test := range []struct {
		name       string
		field      *api.Field
		wantType   string
		wantSetter string
	}{
		{
			name:       "string",
			field:      api.NewFieldBuilder().WithName("parent").WithTypez(api.TypezString).Build(),
			wantType:   "std::string const&",
			wantSetter: "request.set_parent(parent)",
		},
		{
			name:       "int32",
			field:      api.NewFieldBuilder().WithName("max_messages").WithTypez(api.TypezInt32).Build(),
			wantType:   "std::int32_t",
			wantSetter: "request.set_max_messages(max_messages)",
		},
		{
			name:       "message",
			field:      api.NewFieldBuilder().WithName("secret").WithTypez(api.TypezMessage).WithTypezID(".google.cloud.secretmanager.v1.Secret").Build(),
			wantType:   "google::cloud::secretmanager::v1::Secret const&",
			wantSetter: "*request.mutable_secret() = secret",
		},
		{
			name:       "repeated",
			field:      api.NewFieldBuilder().WithName("ids").WithTypez(api.TypezString).WithRepeated(true).Build(),
			wantType:   "std::vector<std::string> const&",
			wantSetter: "*request.mutable_ids() = {ids.begin(), ids.end()}",
		},
	} {
		if diff := cmp.Diff(test.wantType, cppParamType(test.field, model)); diff != "" {
			t.Errorf("cppParamType(%s) mismatch (-want +got):\n%s", test.name, diff)
		}
		if diff := cmp.Diff(test.wantSetter, cppParamSetterExpr(test.field)); diff != "" {
			t.Errorf("cppParamSetterExpr(%s) mismatch (-want +got):\n%s", test.name, diff)
		}
	}
}
