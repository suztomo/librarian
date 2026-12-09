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

package config

// CppDefault contains the configuration shared by all C++ libraries.
type CppDefault struct {
	// ClangFormat is an optional path or binary name for clang-format.
	// If empty, "clang-format" is looked up on PATH.
	ClangFormat string `yaml:"clang_format,omitempty"`

	// CopyrightYear is the default copyright year for generated C++ files.
	CopyrightYear string `yaml:"copyright_year,omitempty"`
}

// CppLibrary contains C++-specific configuration for a library.
type CppLibrary struct {
	CppDefault `yaml:",inline"`

	// Modules specifies explicit C++ service generation targets within this library.
	Modules []*CppModule `yaml:"modules,omitempty"`

	// AutoDiscoverProtos is a glob pattern relative to the repository root
	// (e.g., "protos/google/cloud/compute/*/v1/*.proto") used to discover
	// per-service modules automatically.
	AutoDiscoverProtos string `yaml:"auto_discover_protos,omitempty"`

	// ExcludedServices lists service directory names to skip when using
	// AutoDiscoverProtos (e.g., ["future_reservations"]).
	ExcludedServices []string `yaml:"excluded_services,omitempty"`

	// CopyrightYearOverrides maps auto-discovered service names to their
	// copyright year (e.g., {"accelerator_types": "2023"}).
	CopyrightYearOverrides map[string]string `yaml:"copyright_year_overrides,omitempty"`

	// Defaults provides shared module settings applied to auto-discovered
	// modules (and as fallback defaults for explicit modules).
	Defaults *CppModule `yaml:"defaults,omitempty"`
}

// CppModule defines a single C++ generation target (one service proto -> one
// output directory).
type CppModule struct {
	// Output is the directory where generated code is written
	// (e.g., "google/cloud/secretmanager/v1").
	Output string `yaml:"output,omitempty"`

	// ProductPath is the relative product path used for C++ includes and
	// namespaces (e.g., "google/cloud/secretmanager/v1"). Defaults to Output
	// or Library.Output.
	ProductPath string `yaml:"product_path,omitempty"`

	// ServiceProto is the proto file path relative to the active source root
	// (e.g., "google/cloud/secretmanager/v1/service.proto").
	ServiceProto string `yaml:"service_proto,omitempty"`

	// ServiceConfig is the optional service config YAML path relative to the
	// source root (e.g., "google/cloud/secretmanager/v1/secretmanager_v1.yaml").
	ServiceConfig string `yaml:"service_config,omitempty"`

	// CopyrightYear overrides the copyright year for files in this module.
	CopyrightYear string `yaml:"copyright_year,omitempty"`

	// Keep lists relative file paths or glob patterns to preserve during cleanup.
	Keep []string `yaml:"keep,omitempty"`

	// StagingClean indicates that Output is a mixed veneer directory containing
	// handwritten files alongside generated files. When true, generation writes
	// to a staging directory and copies generated files into Output without
	// deleting unrelated handwritten files.
	StagingClean bool `yaml:"staging_clean,omitempty"`

	// OmitClient skips generating the public *_client.{h,cc} files.
	OmitClient bool `yaml:"omit_client,omitempty"`

	// OmitConnection skips generating the public *_connection.{h,cc},
	// *_connection_idempotency_policy.{h,cc}, *_options.h, and mock files.
	OmitConnection bool `yaml:"omit_connection,omitempty"`

	// OmitStubFactory skips generating internal/*_stub_factory.{h,cc}.
	OmitStubFactory bool `yaml:"omit_stub_factory,omitempty"`

	// OmitRepoMetadata skips generating .repo-metadata.json.
	OmitRepoMetadata bool `yaml:"omit_repo_metadata,omitempty"`

	// OmitDoc skips generating doc/ files.
	OmitDoc bool `yaml:"omit_doc,omitempty"`

	// GenerateGrpcTransport controls whether gRPC transport files are generated.
	// When nil, defaults to true.
	GenerateGrpcTransport *bool `yaml:"generate_grpc_transport,omitempty"`

	// GenerateRestTransport enables generating REST transport files.
	GenerateRestTransport bool `yaml:"generate_rest_transport,omitempty"`

	// GenerateRoundRobinDecorator enables generating the round-robin stub decorator.
	GenerateRoundRobinDecorator bool `yaml:"generate_round_robin_decorator,omitempty"`

	// ExperimentalOperationContext enables experimental OperationContext support.
	ExperimentalOperationContext bool `yaml:"experimental_operation_context,omitempty"`

	// RetryableStatusCodes lists C++ StatusCode names that are retryable
	// (e.g., ["kUnavailable"]).
	RetryableStatusCodes []string `yaml:"retryable_status_codes,omitempty"`

	// ServiceEndpointEnvVar is the environment variable name for overriding the
	// service endpoint.
	ServiceEndpointEnvVar string `yaml:"service_endpoint_env_var,omitempty"`

	// EmulatorEndpointEnvVar is the environment variable name for overriding
	// the emulator endpoint.
	EmulatorEndpointEnvVar string `yaml:"emulator_endpoint_env_var,omitempty"`

	// EndpointLocationStyle controls how location is embedded in the endpoint
	// (e.g., "LOCATION_DEPENDENT", "LOCATION_OPTIONALLY_DEPENDENT").
	EndpointLocationStyle string `yaml:"endpoint_location_style,omitempty"`

	// OmittedRpcs lists RPC names to omit from generated code.
	OmittedRpcs []string `yaml:"omitted_rpcs,omitempty"`

	// GenAsyncRpcs lists RPC names that should also generate Async* methods.
	GenAsyncRpcs []string `yaml:"gen_async_rpcs,omitempty"`

	// ServiceNameMapping maps proto service names to generated C++ service names
	// (e.g., {"Publisher": "TopicAdmin", "Subscriber": "SubscriptionAdmin"}).
	ServiceNameMapping map[string]string `yaml:"service_name_mapping,omitempty"`

	// ServiceNameToComment maps service names to custom doc comments.
	ServiceNameToComment map[string]string `yaml:"service_name_to_comment,omitempty"`
}

// GrpcTransportEnabled returns true if gRPC transport generation is enabled
// (defaulting to true when GenerateGrpcTransport is nil).
func (m *CppModule) GrpcTransportEnabled() bool {
	if m == nil || m.GenerateGrpcTransport == nil {
		return true
	}
	return *m.GenerateGrpcTransport
}
