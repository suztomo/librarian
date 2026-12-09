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
)

func TestCamelCaseToSnakeCase(t *testing.T) {
	for _, test := range []struct {
		in   string
		want string
	}{
		{"SecretManager", "secret_manager"},
		{"TopicAdmin", "topic_admin"},
		{"IAMPolicy", "iam_policy"},
		{"BigQuery", "bigquery"},
		{"Addresses", "addresses"},
		{"HTTPServer", "http_server"},
	} {
		if diff := cmp.Diff(test.want, camelCaseToSnakeCase(test.in)); diff != "" {
			t.Errorf("camelCaseToSnakeCase(%q) mismatch (-want +got):\n%s", test.in, diff)
		}
	}
}

func TestServiceFilePrefix(t *testing.T) {
	for _, test := range []struct {
		in   string
		want string
	}{
		{"SecretManagerService", "secret_manager"},
		{"SchemaService", "schema"},
		{"TopicAdmin", "topic_admin"},
		{"Addresses", "addresses"},
		{"Storage", "storage"},
		{"Service", "service"},
	} {
		if diff := cmp.Diff(test.want, serviceFilePrefix(test.in)); diff != "" {
			t.Errorf("serviceFilePrefix(%q) mismatch (-want +got):\n%s", test.in, diff)
		}
	}
}

func TestProductNamespace(t *testing.T) {
	for _, test := range []struct {
		in   string
		want string
	}{
		{"google/cloud/secretmanager/v1", "secretmanager_v1"},
		{"google/cloud/storage", "storage"},
		{"google/cloud/spanner/admin", "spanner_admin"},
		{"google/cloud/compute/addresses/v1", "compute_addresses_v1"},
	} {
		if diff := cmp.Diff(test.want, productNamespace(test.in)); diff != "" {
			t.Errorf("productNamespace(%q) mismatch (-want +got):\n%s", test.in, diff)
		}
	}
}

func TestHeaderGuardPrefix(t *testing.T) {
	got := headerGuardPrefix("google/cloud/secretmanager/v1")
	want := "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_"
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("headerGuardPrefix mismatch (-want +got):\n%s", diff)
	}
}

func TestCppFieldName(t *testing.T) {
	for _, test := range []struct {
		in   string
		want string
	}{
		{"name", "name"},
		{"namespace", "namespace_"},
		{"default", "default_"},
		{"parent", "parent"},
	} {
		if diff := cmp.Diff(test.want, cppFieldName(test.in)); diff != "" {
			t.Errorf("cppFieldName(%q) mismatch (-want +got):\n%s", test.in, diff)
		}
	}
}
