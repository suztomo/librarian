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

// Package cpp provides a Sidekick code generator for google-cloud-cpp.
package cpp

import (
	"context"
	"embed"
	"fmt"
	"path/filepath"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/sidekick/api"
	"github.com/googleapis/librarian/internal/sidekick/language"
)

var (
	//go:embed all:templates
	templates embed.FS
)

// Generate generates C++ client library files from model into outdir.
func Generate(_ context.Context, model *api.API, outdir string, library *config.Library, module *config.CppModule) error {
	parsed, err := language.ParseTemplates(templates)
	if err != nil {
		return fmt.Errorf("parsing cpp templates: %w", err)
	}
	c := newCodec(model, library, module)
	if err := c.annotateModel(model); err != nil {
		return err
	}
	for _, svc := range model.Services {
		ann, ok := svc.Codec().(*serviceAnnotations)
		if !ok {
			return fmt.Errorf("service %q missing cpp annotations", svc.Name())
		}
		files := c.serviceFiles(ann)
		for _, gf := range files {
			if err := parsed.GenerateElement(outdir, svc, gf); err != nil {
				return fmt.Errorf("rendering %s -> %s: %w", gf.TemplatePath, gf.OutputPath, err)
			}
		}
	}
	return nil
}

func (c *codec) serviceFiles(a *serviceAnnotations) []language.GeneratedFile {
	fp := a.FilePrefix
	var files []language.GeneratedFile

	add := func(tmpl, out string) {
		files = append(files, language.GeneratedFile{
			TemplatePath: tmpl,
			OutputPath:   out,
		})
	}

	if !a.OmitClient {
		add("templates/common/client.h.gotmpl", fp+"_client.h")
		add("templates/common/client.cc.gotmpl", fp+"_client.cc")
		add("templates/common/samples.cc.gotmpl", filepath.Join("samples", fp+"_client_samples.cc"))
	}

	if !a.OmitConnection {
		add("templates/common/connection.h.gotmpl", fp+"_connection.h")
		add("templates/common/connection.cc.gotmpl", fp+"_connection.cc")
		add("templates/common/idempotency_policy.h.gotmpl", fp+"_connection_idempotency_policy.h")
		add("templates/common/idempotency_policy.cc.gotmpl", fp+"_connection_idempotency_policy.cc")
		add("templates/common/options.h.gotmpl", fp+"_options.h")
		add("templates/common/mock_connection.h.gotmpl", filepath.Join("mocks", "mock_"+fp+"_connection.h"))
		add("templates/common/option_defaults.h.gotmpl", filepath.Join("internal", fp+"_option_defaults.h"))
		add("templates/common/option_defaults.cc.gotmpl", filepath.Join("internal", fp+"_option_defaults.cc"))
		add("templates/common/retry_traits.h.gotmpl", filepath.Join("internal", fp+"_retry_traits.h"))
		add("templates/common/sources.cc.gotmpl", filepath.Join("internal", fp+"_sources.cc"))
		add("templates/common/tracing_connection.h.gotmpl", filepath.Join("internal", fp+"_tracing_connection.h"))
		add("templates/common/tracing_connection.cc.gotmpl", filepath.Join("internal", fp+"_tracing_connection.cc"))
	}

	if a.GenerateGrpcTransport {
		add("templates/grpc/stub.h.gotmpl", filepath.Join("internal", fp+"_stub.h"))
		add("templates/grpc/stub.cc.gotmpl", filepath.Join("internal", fp+"_stub.cc"))
		add("templates/grpc/auth_decorator.h.gotmpl", filepath.Join("internal", fp+"_auth_decorator.h"))
		add("templates/grpc/auth_decorator.cc.gotmpl", filepath.Join("internal", fp+"_auth_decorator.cc"))
		add("templates/grpc/logging_decorator.h.gotmpl", filepath.Join("internal", fp+"_logging_decorator.h"))
		add("templates/grpc/logging_decorator.cc.gotmpl", filepath.Join("internal", fp+"_logging_decorator.cc"))
		add("templates/grpc/metadata_decorator.h.gotmpl", filepath.Join("internal", fp+"_metadata_decorator.h"))
		add("templates/grpc/metadata_decorator.cc.gotmpl", filepath.Join("internal", fp+"_metadata_decorator.cc"))
		add("templates/grpc/tracing_stub.h.gotmpl", filepath.Join("internal", fp+"_tracing_stub.h"))
		add("templates/grpc/tracing_stub.cc.gotmpl", filepath.Join("internal", fp+"_tracing_stub.cc"))
		if a.GenerateRoundRobinDecorator {
			add("templates/grpc/round_robin_decorator.h.gotmpl", filepath.Join("internal", fp+"_round_robin_decorator.h"))
			add("templates/grpc/round_robin_decorator.cc.gotmpl", filepath.Join("internal", fp+"_round_robin_decorator.cc"))
		}
		if !a.OmitStubFactory {
			add("templates/grpc/stub_factory.h.gotmpl", filepath.Join("internal", fp+"_stub_factory.h"))
			add("templates/grpc/stub_factory.cc.gotmpl", filepath.Join("internal", fp+"_stub_factory.cc"))
		}
		if !a.OmitConnection {
			add("templates/grpc/connection_impl.h.gotmpl", filepath.Join("internal", fp+"_connection_impl.h"))
			add("templates/grpc/connection_impl.cc.gotmpl", filepath.Join("internal", fp+"_connection_impl.cc"))
		}
	}

	if a.GenerateRestTransport {
		add("templates/rest/rest_stub.h.gotmpl", filepath.Join("internal", fp+"_rest_stub.h"))
		add("templates/rest/rest_stub.cc.gotmpl", filepath.Join("internal", fp+"_rest_stub.cc"))
		add("templates/rest/rest_logging_decorator.h.gotmpl", filepath.Join("internal", fp+"_rest_logging_decorator.h"))
		add("templates/rest/rest_logging_decorator.cc.gotmpl", filepath.Join("internal", fp+"_rest_logging_decorator.cc"))
		add("templates/rest/rest_metadata_decorator.h.gotmpl", filepath.Join("internal", fp+"_rest_metadata_decorator.h"))
		add("templates/rest/rest_metadata_decorator.cc.gotmpl", filepath.Join("internal", fp+"_rest_metadata_decorator.cc"))
		if !a.OmitStubFactory {
			add("templates/rest/rest_stub_factory.h.gotmpl", filepath.Join("internal", fp+"_rest_stub_factory.h"))
			add("templates/rest/rest_stub_factory.cc.gotmpl", filepath.Join("internal", fp+"_rest_stub_factory.cc"))
		}
		if !a.OmitConnection {
			add("templates/rest/rest_connection.h.gotmpl", fp+"_rest_connection.h")
			add("templates/rest/rest_connection.cc.gotmpl", fp+"_rest_connection.cc")
			add("templates/rest/rest_connection_impl.h.gotmpl", filepath.Join("internal", fp+"_rest_connection_impl.h"))
			add("templates/rest/rest_connection_impl.cc.gotmpl", filepath.Join("internal", fp+"_rest_connection_impl.cc"))
		}
	}

	return files
}
