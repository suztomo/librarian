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
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/language"
)

func TestTemplatesValidate(t *testing.T) {
	parsed, err := language.ParseTemplates(templates)
	if err != nil {
		t.Fatalf("ParseTemplates() error = %v", err)
	}
	if err := parsed.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestGenerate_PureGAPIC(t *testing.T) {
	req := api.NewMessageBuilder().
		WithID(".google.cloud.secretmanager.v1.GetSecretRequest").
		WithName("GetSecretRequest").
		WithFields(api.NewFieldBuilder().WithName("name").WithTypez(api.TypezString).Build()).
		Build()
	resp := api.NewMessageBuilder().
		WithID(".google.cloud.secretmanager.v1.Secret").
		WithName("Secret").
		Build()
	pt := api.NewPathTemplateBuilder().WithSegments(
		*api.NewPathSegmentBuilder().WithLiteral("v1").Build(),
		*api.NewPathSegmentBuilder().WithVariable(
			api.NewPathVariableBuilder().WithFieldPath("name").Build(),
		).Build(),
	).Build()
	pi := api.NewPathInfoBuilder().
		WithBinding(api.NewPathBindingBuilder().WithVerb("GET").WithPathTemplate(pt).Build()).
		Build()
	svc := api.NewServiceBuilder().
		WithID(".google.cloud.secretmanager.v1.SecretManagerService").
		WithName("SecretManagerService").
		WithDefaultHost("secretmanager.googleapis.com").
		WithSourceFile("google/cloud/secretmanager/v1/service.proto").
		WithMethods(
			api.NewMethodBuilder().
				WithName("GetSecret").
				WithInputTypeID(req.ID()).
				WithInputType(req).
				WithOutputTypeID(resp.ID()).
				WithOutputType(resp).
				WithPathInfo(pi).
				Build(),
		).
		Build()
	model := api.NewTestAPI([]*api.Message{req, resp}, nil, []*api.Service{svc})
	outdir := t.TempDir()
	lib := &config.Library{
		Name:          "secretmanager",
		Output:        "google/cloud/secretmanager/v1",
		CopyrightYear: "2021",
	}
	mod := &config.CppModule{
		Output:               "google/cloud/secretmanager/v1",
		ServiceProto:         "google/cloud/secretmanager/v1/service.proto",
		RetryableStatusCodes: []string{"kUnavailable"},
	}

	if err := Generate(context.Background(), model, outdir, lib, mod); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	for _, rel := range []string{
		"secret_manager_client.h",
		"secret_manager_client.cc",
		"secret_manager_connection.h",
		"secret_manager_connection.cc",
		"internal/secret_manager_stub.h",
		"internal/secret_manager_sources.cc",
		"mocks/mock_secret_manager_connection.h",
	} {
		if _, err := os.Stat(filepath.Join(outdir, rel)); err != nil {
			t.Errorf("expected generated file %s: %v", rel, err)
		}
	}
}

func TestGenerate_HybridVeneerAndRest(t *testing.T) {
	req := api.NewMessageBuilder().
		WithID(".google.cloud.compute.addresses.v1.DeleteAddressRequest").
		WithName("DeleteAddressRequest").
		WithFields(
			api.NewFieldBuilder().WithName("project").WithTypez(api.TypezString).Build(),
			api.NewFieldBuilder().WithName("region").WithTypez(api.TypezString).Build(),
			api.NewFieldBuilder().WithName("address").WithTypez(api.TypezString).Build(),
		).
		Build()
	op := api.NewMessageBuilder().
		WithID(".google.cloud.cpp.compute.v1.Operation").
		WithName("Operation").
		Build()
	pt := api.NewPathTemplateBuilder().WithSegments(
		*api.NewPathSegmentBuilder().WithLiteral("compute").Build(),
		*api.NewPathSegmentBuilder().WithLiteral("v1").Build(),
		*api.NewPathSegmentBuilder().WithLiteral("projects").Build(),
		*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder().WithFieldPath("project").Build()).Build(),
		*api.NewPathSegmentBuilder().WithLiteral("regions").Build(),
		*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder().WithFieldPath("region").Build()).Build(),
		*api.NewPathSegmentBuilder().WithLiteral("addresses").Build(),
		*api.NewPathSegmentBuilder().WithVariable(api.NewPathVariableBuilder().WithFieldPath("address").Build()).Build(),
	).Build()
	pi := api.NewPathInfoBuilder().
		WithBinding(api.NewPathBindingBuilder().WithVerb("DELETE").WithPathTemplate(pt).Build()).
		Build()
	svc := api.NewServiceBuilder().
		WithID(".google.cloud.compute.addresses.v1.Addresses").
		WithName("Addresses").
		WithDefaultHost("compute.googleapis.com").
		WithSourceFile("google/cloud/compute/addresses/v1/addresses.proto").
		WithMethods(
			api.NewMethodBuilder().
				WithName("DeleteAddress").
				WithInputTypeID(req.ID()).
				WithInputType(req).
				WithOutputTypeID(op.ID()).
				WithOutputType(op).
				WithPathInfo(pi).
				WithOperationService("RegionOperations").
				Build(),
		).
		Build()
	model := api.NewTestAPI([]*api.Message{req, op}, nil, []*api.Service{svc})
	outdir := t.TempDir()
	f := false
	lib := &config.Library{
		Name:          "compute",
		Output:        "google/cloud/compute",
		CopyrightYear: "2023",
	}
	mod := &config.CppModule{
		Output:                "google/cloud/compute/addresses/v1",
		ServiceProto:          "google/cloud/compute/addresses/v1/addresses.proto",
		GenerateGrpcTransport: &f,
		GenerateRestTransport: true,
		RetryableStatusCodes:  []string{"kUnavailable"},
	}

	if err := Generate(context.Background(), model, outdir, lib, mod); err != nil {
		t.Fatalf("Generate(REST) error = %v", err)
	}
	for _, rel := range []string{
		"addresses_client.h",
		"addresses_rest_connection.h",
		"internal/addresses_rest_stub.h",
		"internal/addresses_rest_stub.cc",
		"internal/addresses_rest_connection_impl.cc",
		"internal/addresses_rest_logging_decorator.cc",
		"internal/addresses_rest_metadata_decorator.cc",
		"internal/addresses_rest_stub_factory.cc",
	} {
		if _, err := os.Stat(filepath.Join(outdir, rel)); err != nil {
			t.Errorf("expected REST generated file %s: %v", rel, err)
		}
	}
}
