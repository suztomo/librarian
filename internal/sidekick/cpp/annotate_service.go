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
	"fmt"
	"path"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

type mixinStubAnnotation struct {
	FieldName       string
	ParamName       string
	GrpcStubType    string
	GrpcServiceType string
	Header          string
	FactoryExpr     string
}

type serviceAnnotations struct {
	CopyrightYear             string
	BoilerPlate               []string
	SourceProto               string
	ProductPath               string
	FilePrefix                string
	Namespace                 string
	InternalNamespace         string
	MocksNamespace            string
	ServiceName               string
	ProtoServiceName          string
	ProtoServiceFullName      string
	ClassPrefix               string
	HeaderGuardPrefix         string
	InternalHeaderGuardPrefix string
	MocksHeaderGuardPrefix    string
	DocLines                  []string
	APIVersion                string
	HasAPIVersion             bool
	DefaultHost               string
	DefaultEndpoint           string
	ServiceEndpointEnvVar     string
	EmulatorEndpointEnvVar    string
	AuthorityEnvVar           string
	EndpointLocationStyle     string
	HasServiceEndpointEnvVar  bool
	HasEmulatorEndpointEnvVar bool
	IsLocationDependent       bool
	IsLocationOptionallyDependent bool
	IsLocationDependentCompat bool
	HasLocationOverload       bool
	HasNoLocationOverload     bool
	RetryableStatusCodes      []string

	// Transport & Feature Flags
	GenerateGrpcTransport        bool
	GenerateRestTransport        bool
	GenerateRoundRobinDecorator  bool
	OmitClient                   bool
	OmitConnection               bool
	OmitStubFactory              bool
	ExperimentalOperationContext bool
	HasLRO                       bool
	HasAnyLRO                    bool
	HasGRPCLRO                   bool
	HasDiscoveryLRO              bool
	HasPagination                bool
	HasStreamingRead             bool
	HasStreamingWrite            bool
	HasBidiStreaming             bool
	HasAsyncRPCs                 bool
	HasRouting                   bool
	HasMixins                    bool
	HasLongRunningMixin          bool
	HasLocationsMixin            bool
	HasIAMMixin                  bool

	// Discovery / Extended Operations service-level LRO polling
	OperationServiceName          string
	OperationServiceProtoHeader   string
	LROOperationType              string
	LROGetOperationRequestType    string
	LROCancelOperationRequestType string
	LROGetOperationPathSegments   []restPathSegment
	LROCancelOperationPathSegments []restPathSegment
	LROSetOperationFields         []restFieldCopy
	LROAwaitSetOperationFields    []restFieldCopy

	// Pre-sorted, pre-quoted include lists
	ClientHIncludes             []string
	ClientCCIncludes            []string
	ConnectionHIncludes         []string
	ConnectionCCIncludes        []string
	IdempotencyHIncludes        []string
	IdempotencyCCIncludes       []string
	OptionsHIncludes            []string
	MockHIncludes               []string
	SamplesCCIncludes           []string
	OptionDefaultsHIncludes     []string
	OptionDefaultsCCIncludes    []string
	TracingConnectionHIncludes  []string
	TracingConnectionCCIncludes []string

	StubHIncludes            []string
	StubCCIncludes           []string
	StubFactoryHIncludes     []string
	StubFactoryCCIncludes    []string
	AuthHIncludes            []string
	AuthCCIncludes           []string
	LoggingHIncludes         []string
	LoggingCCIncludes        []string
	MetadataHIncludes        []string
	MetadataCCIncludes       []string
	TracingStubHIncludes     []string
	TracingStubCCIncludes    []string
	ConnectionImplHIncludes  []string
	ConnectionImplCCIncludes []string
	RoundRobinHIncludes      []string
	RoundRobinCCIncludes     []string

	RestConnectionHIncludes     []string
	RestConnectionCCIncludes    []string
	RestConnectionImplHIncludes []string
	RestConnectionImplCCIncludes []string
	RestStubHIncludes           []string
	RestStubCCIncludes          []string
	RestStubFactoryHIncludes    []string
	RestStubFactoryCCIncludes   []string
	RestLoggingHIncludes        []string
	RestLoggingCCIncludes       []string
	RestMetadataHIncludes       []string
	RestMetadataCCIncludes      []string

	SourcesCCIncludes []string
	MixinStubs        []mixinStubAnnotation

	Methods          []*api.Method
	AsyncMethods     []*api.Method
	LROMethods       []*api.Method
	PaginationMethods []*api.Method
	RestMethods      []*api.Method
	RestAsyncMethods []*api.Method
}

func (c *codec) annotateService(svc *api.Service) {
	mappedName := svc.Name()
	if c.module != nil && c.module.ServiceNameMapping != nil {
		if renamed, ok := c.module.ServiceNameMapping[svc.Name()]; ok && renamed != "" {
			mappedName = renamed
		}
	}
	docStr := svc.Documentation()
	if c.module != nil && c.module.ServiceNameToComment != nil {
		if customDoc, ok := c.module.ServiceNameToComment[mappedName]; ok {
			docStr = customDoc
		}
	}

	filePrefix := serviceFilePrefix(mappedName)
	ns := productNamespace(c.productPath)
	internalNS := ns + "_internal"
	mocksNS := ns + "_mocks"

	baseGuard := headerGuardPrefix(c.productPath)
	upperPrefix := strings.ToUpper(filePrefix)
	svcGuard := baseGuard + upperPrefix + "_"
	internalGuard := baseGuard + "INTERNAL_" + upperPrefix + "_"
	mocksGuard := baseGuard + "MOCKS_MOCK_" + upperPrefix + "_"

	sourceProto := svc.SourceFile()
	if sourceProto == "" && c.module != nil {
		sourceProto = c.module.ServiceProto
	}

	protoSvcFullName := strings.TrimPrefix(svc.ID(), ".")
	protoSvcCpp := protoIDToCppFQN(svc.ID())

	// Endpoint & location style
	endpointStyle := "LOCATION_INDEPENDENT"
	if c.module != nil && c.module.EndpointLocationStyle != "" {
		endpointStyle = c.module.EndpointLocationStyle
	}
	isLocDep := endpointStyle == "LOCATION_DEPENDENT"
	isLocOpt := endpointStyle == "LOCATION_OPTIONALLY_DEPENDENT"
	isLocCompat := endpointStyle == "LOCATION_DEPENDENT_COMPAT"

	svcEndpointEnvVar := ""
	emuEndpointEnvVar := ""
	if c.module != nil {
		svcEndpointEnvVar = c.module.ServiceEndpointEnvVar
		emuEndpointEnvVar = c.module.EmulatorEndpointEnvVar
	}
	svcUpperSnake := strings.ToUpper(camelCaseToSnakeCase(mappedName))
	if svcEndpointEnvVar == "" {
		svcEndpointEnvVar = "GOOGLE_CLOUD_CPP_" + svcUpperSnake + "_ENDPOINT"
	}
	authorityEnvVar := "GOOGLE_CLOUD_CPP_" + svcUpperSnake + "_AUTHORITY"

	retryCodes := []string{"kUnavailable"}
	if c.module != nil && len(c.module.RetryableStatusCodes) > 0 {
		retryCodes = c.module.RetryableStatusCodes
	} else if c.module != nil && c.module.RetryableStatusCodes != nil {
		retryCodes = c.module.RetryableStatusCodes
	}

	// Filter & annotate methods
	var methods, asyncMethods, lroMethods, pageMethods, restMethods, restAsyncMethods []*api.Method
	var hasLRO, hasGRPCLRO, hasDiscoveryLRO, hasPagination bool
	var hasStreamRead, hasStreamWrite, hasBidi, hasAsync, hasRouting bool
	var hasLROMixin, hasLocMixin, hasIAMMixin bool
	opServiceName := ""

	for _, m := range svc.Methods() {
		isOmitted := c.omittedRPCs[m.Name()] || c.omittedRPCs[svc.Name()+"."+m.Name()]
		isAsync := c.genAsyncRPCs[m.Name()] || c.genAsyncRPCs[svc.Name()+"."+m.Name()]
		if isOmitted && !isAsync {
			continue
		}
		ma := c.annotateMethod(svc, m)
		if !isOmitted {
			methods = append(methods, m)
		}
		if ma.HasAsync {
			hasAsync = true
			asyncMethods = append(asyncMethods, m)
		}
		if !isOmitted && ma.IsAnyLRO {
			hasLRO = true
			lroMethods = append(lroMethods, m)
			if ma.IsGRPCLRO {
				hasGRPCLRO = true
			}
			if ma.IsDiscoveryLRO {
				hasDiscoveryLRO = true
				if opServiceName == "" {
					opServiceName = ma.LROPollingService
				}
			}
		}
		if !isOmitted && ma.IsPagination {
			hasPagination = true
			pageMethods = append(pageMethods, m)
		}
		if ma.IsStreamingRead {
			hasStreamRead = true
		}
		if ma.IsStreamingWrite {
			hasStreamWrite = true
		}
		if ma.IsBidiStreaming {
			hasBidi = true
		}
		if ma.HasExplicitRouting || ma.HasImplicitRouting {
			hasRouting = true
		}
		if !isOmitted && ma.IsMixin {
			switch ma.MixinStubField {
			case "operations_stub_":
				hasLROMixin = true
			case "locations_stub_":
				hasLocMixin = true
			case "iampolicy_stub_":
				hasIAMMixin = true
			}
		}
		if !isOmitted && ma.HasRest && !ma.IsStreaming {
			restMethods = append(restMethods, m)
			if ma.HasAsync && !ma.IsAnyLRO {
				restAsyncMethods = append(restAsyncMethods, m)
			}
		}
	}

	// Mixin stubs
	var mixinStubs []mixinStubAnnotation
	if hasLocMixin {
		mixinStubs = append(mixinStubs, mixinStubAnnotation{
			FieldName:       "locations_stub_",
			ParamName:       "locations_stub",
			GrpcStubType:    "google::cloud::location::Locations::StubInterface",
			GrpcServiceType: "google::cloud::location::Locations",
			Header:          "google/cloud/location/locations.grpc.pb.h",
			FactoryExpr:     "google::cloud::location::Locations::NewStub(channel)",
		})
	}
	if hasIAMMixin {
		mixinStubs = append(mixinStubs, mixinStubAnnotation{
			FieldName:       "iampolicy_stub_",
			ParamName:       "iampolicy_stub",
			GrpcStubType:    "google::iam::v1::IAMPolicy::StubInterface",
			GrpcServiceType: "google::iam::v1::IAMPolicy",
			Header:          "google/iam/v1/iam_policy.grpc.pb.h",
			FactoryExpr:     "google::iam::v1::IAMPolicy::NewStub(channel)",
		})
	}
	if hasLROMixin || hasGRPCLRO {
		mixinStubs = append(mixinStubs, mixinStubAnnotation{
			FieldName:       "operations_stub_",
			ParamName:       "operations_stub",
			GrpcStubType:    "google::longrunning::Operations::StubInterface",
			GrpcServiceType: "google::longrunning::Operations",
			Header:          "google/longrunning/operations.grpc.pb.h",
			FactoryExpr:     "google::longrunning::Operations::NewStub(channel)",
		})
	}

	// Service-level LRO polling annotations (for REST templates)
	lroOpType := "google::longrunning::Operation"
	lroGetReqType := "google::longrunning::GetOperationRequest"
	lroCancelReqType := "google::longrunning::CancelOperationRequest"
	opProtoHeader := ""
	var lroGetPath, lroCancelPath []restPathSegment
	var lroSetFields, lroAwaitSetFields []restFieldCopy
	if hasDiscoveryLRO && opServiceName != "" {
		opSnake := camelCaseToSnakeCase(opServiceName)
		opProtoHeader = fmt.Sprintf("google/cloud/compute/%s/v1/%s.pb.h", opSnake, opSnake)
		lroOpType = "google::cloud::cpp::compute::v1::Operation"
		lroGetReqType = fmt.Sprintf("google::cloud::cpp::compute::%s::v1::GetOperationRequest", opSnake)
		lroCancelReqType = fmt.Sprintf("google::cloud::cpp::compute::%s::v1::DeleteOperationRequest", opSnake)
		lroGetPath, lroCancelPath, lroSetFields, lroAwaitSetFields = computeOperationPollingInfo(opServiceName)
	} else if hasGRPCLRO {
		lroGetPath = []restPathSegment{
			{Literal: "v1", IsAPIVersion: true},
			{FieldAccessor: "request.name()", IsField: true, IsMultiSegment: true, IsLast: true},
		}
		lroCancelPath = []restPathSegment{
			{Literal: "v1", IsAPIVersion: true},
			{FieldAccessor: "request.name()", IsField: true, IsMultiSegment: true},
			{Literal: "cancel", IsVerb: true, IsLast: true},
		}
	}

	ann := &serviceAnnotations{
		CopyrightYear:                 c.copyrightYear,
		BoilerPlate:                   c.boilerPlate,
		SourceProto:                   sourceProto,
		ProductPath:                   c.productPath,
		FilePrefix:                    filePrefix,
		Namespace:                     ns,
		InternalNamespace:             internalNS,
		MocksNamespace:                mocksNS,
		ServiceName:                   mappedName,
		ProtoServiceName:              protoSvcCpp,
		ProtoServiceFullName:          protoSvcFullName,
		ClassPrefix:                   mappedName,
		HeaderGuardPrefix:             svcGuard,
		InternalHeaderGuardPrefix:     internalGuard,
		MocksHeaderGuardPrefix:        mocksGuard,
		DocLines:                      formatDocLines(docStr),
		APIVersion:                    svc.APIVersion(),
		HasAPIVersion:                 svc.APIVersion() != "",
		DefaultHost:                   svc.DefaultHost(),
		DefaultEndpoint:               svc.DefaultHost(),
		ServiceEndpointEnvVar:         svcEndpointEnvVar,
		EmulatorEndpointEnvVar:        emuEndpointEnvVar,
		AuthorityEnvVar:               authorityEnvVar,
		EndpointLocationStyle:         endpointStyle,
		HasServiceEndpointEnvVar:      c.module != nil && c.module.ServiceEndpointEnvVar != "",
		HasEmulatorEndpointEnvVar:     emuEndpointEnvVar != "",
		IsLocationDependent:           isLocDep,
		IsLocationOptionallyDependent: isLocOpt,
		IsLocationDependentCompat:     isLocCompat,
		HasLocationOverload:           isLocDep || isLocOpt || isLocCompat,
		HasNoLocationOverload:         !isLocDep,
		RetryableStatusCodes:          retryCodes,

		GenerateGrpcTransport:        c.generateGrpcTransport(),
		GenerateRestTransport:        c.generateRestTransport(),
		GenerateRoundRobinDecorator:  c.generateRoundRobinDecorator(),
		OmitClient:                   c.omitClient(),
		OmitConnection:               c.omitConnection(),
		OmitStubFactory:              c.omitStubFactory(),
		ExperimentalOperationContext: c.experimentalOperationContext(),
		HasLRO:                       hasLRO,
		HasAnyLRO:                    hasLRO,
		HasGRPCLRO:                   hasGRPCLRO,
		HasDiscoveryLRO:              hasDiscoveryLRO,
		HasPagination:                hasPagination,
		HasStreamingRead:             hasStreamRead,
		HasStreamingWrite:            hasStreamWrite,
		HasBidiStreaming:             hasBidi,
		HasAsyncRPCs:                 hasAsync,
		HasRouting:                   hasRouting,
		HasMixins:                    len(mixinStubs) > 0,
		HasLongRunningMixin:          hasLROMixin,
		HasLocationsMixin:            hasLocMixin,
		HasIAMMixin:                  hasIAMMixin,

		OperationServiceName:           opServiceName,
		OperationServiceProtoHeader:    opProtoHeader,
		LROOperationType:               lroOpType,
		LROGetOperationRequestType:     lroGetReqType,
		LROCancelOperationRequestType:  lroCancelReqType,
		LROGetOperationPathSegments:    lroGetPath,
		LROCancelOperationPathSegments: lroCancelPath,
		LROSetOperationFields:          lroSetFields,
		LROAwaitSetOperationFields:     lroAwaitSetFields,

		MixinStubs:        mixinStubs,
		Methods:           methods,
		AsyncMethods:      asyncMethods,
		LROMethods:        lroMethods,
		PaginationMethods: pageMethods,
		RestMethods:       restMethods,
		RestAsyncMethods:  restAsyncMethods,
	}

	c.populateServiceIncludes(ann)
	svc.SetAnnotations(ann)
}

func (c *codec) populateServiceIncludes(a *serviceAnnotations) {
	p := a.ProductPath
	fp := a.FilePrefix
	pbH := protoFileToPbHeader(a.SourceProto)
	grpcPbH := protoFileToGrpcPbHeader(a.SourceProto)

	// Collect any extra proto headers referenced by mixin methods
	var extraPbHeaders []string
	var extraGrpcHeaders []string
	for _, ms := range a.MixinStubs {
		extraGrpcHeaders = append(extraGrpcHeaders, ms.Header)
		extraPbHeaders = append(extraPbHeaders, strings.ReplaceAll(ms.Header, ".grpc.pb.h", ".pb.h"))
	}
	if a.OperationServiceProtoHeader != "" {
		extraPbHeaders = append(extraPbHeaders, a.OperationServiceProtoHeader)
	}

	// Client
	clientConnH := path.Join(p, fp+"_connection.h")
	if !a.GenerateGrpcTransport && a.GenerateRestTransport {
		clientConnH = path.Join(p, fp+"_rest_connection.h")
	}
	clientLocals := []string{
		clientConnH,
		"google/cloud/future.h",
		"google/cloud/options.h",
		"google/cloud/polling_policy.h",
		"google/cloud/status_or.h",
		"google/cloud/version.h",
	}
	if a.HasAnyLRO {
		clientLocals = append(clientLocals, "google/cloud/no_await_tag.h")
	}
	a.ClientHIncludes = formatIncludes("", clientLocals, []string{"map", "memory", "string", "vector"})
	a.ClientCCIncludes = formatIncludes(path.Join(p, fp+"_client.h"), nil, []string{"memory", "utility"})

	// Connection
	connLocals := append([]string{
		path.Join(p, "internal", fp+"_retry_traits.h"),
		path.Join(p, fp+"_connection_idempotency_policy.h"),
		pbH,
		"google/cloud/backoff_policy.h",
		"google/cloud/internal/retry_policy_impl.h",
		"google/cloud/options.h",
		"google/cloud/status_or.h",
		"google/cloud/stream_range.h",
		"google/cloud/version.h",
	}, extraPbHeaders...)
	if a.HasAnyLRO {
		connLocals = append(connLocals, "google/cloud/future.h", "google/cloud/no_await_tag.h", "google/cloud/polling_policy.h")
	}
	a.ConnectionHIncludes = formatIncludes("", connLocals, []string{"memory"})

	connCCLocals := []string{
		path.Join(p, fp+"_options.h"),
		path.Join(p, "internal", fp+"_option_defaults.h"),
		path.Join(p, "internal", fp+"_tracing_connection.h"),
		"google/cloud/background_threads.h",
		"google/cloud/common_options.h",
		"google/cloud/credentials.h",
		"google/cloud/grpc_options.h",
		"google/cloud/internal/unified_grpc_credentials.h",
	}
	if a.GenerateGrpcTransport {
		connCCLocals = append(connCCLocals,
			path.Join(p, "internal", fp+"_connection_impl.h"),
			path.Join(p, "internal", fp+"_stub_factory.h"),
		)
	}
	if a.HasPagination {
		connCCLocals = append(connCCLocals, "google/cloud/internal/pagination_range.h")
	}
	a.ConnectionCCIncludes = formatIncludes(path.Join(p, fp+"_connection.h"), connCCLocals, []string{"memory", "utility"})

	// Idempotency policy
	idempLocals := append([]string{pbH, "google/cloud/idempotency.h", "google/cloud/version.h"}, extraPbHeaders...)
	a.IdempotencyHIncludes = formatIncludes("", idempLocals, []string{"memory"})
	a.IdempotencyCCIncludes = formatIncludes(path.Join(p, fp+"_connection_idempotency_policy.h"), nil, []string{"memory"})

	// Options
	a.OptionsHIncludes = formatIncludes("", []string{
		path.Join(p, fp+"_connection.h"),
		path.Join(p, fp+"_connection_idempotency_policy.h"),
		"google/cloud/backoff_policy.h",
		"google/cloud/options.h",
		"google/cloud/version.h",
	}, []string{"memory"})

	// Mocks
	a.MockHIncludes = formatIncludes("", []string{
		path.Join(p, fp+"_connection.h"),
		"gmock/gmock.h",
	}, nil)

	// Samples
	sampleLocals := []string{
		path.Join(p, fp+"_client.h"),
		path.Join(p, fp+"_connection_idempotency_policy.h"),
		path.Join(p, fp+"_options.h"),
		"google/cloud/common_options.h",
		"google/cloud/credentials.h",
		"google/cloud/internal/getenv.h",
		"google/cloud/testing_util/example_driver.h",
		"google/cloud/universe_domain.h",
	}
	a.SamplesCCIncludes = formatIncludes("", sampleLocals, []string{"fstream", "iostream", "string", "vector"})

	// Option defaults
	a.OptionDefaultsHIncludes = formatIncludes("", []string{
		"google/cloud/options.h",
		"google/cloud/version.h",
	}, nil)
	a.OptionDefaultsCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_option_defaults.h"), []string{
		path.Join(p, fp+"_connection.h"),
		path.Join(p, fp+"_options.h"),
		"absl/strings/str_cat.h",
		"google/cloud/internal/populate_common_options.h",
		"google/cloud/internal/populate_grpc_options.h",
		"google/cloud/options.h",
		"google/cloud/version.h",
	}, []string{"memory", "utility"})

	// Tracing connection
	a.TracingConnectionHIncludes = formatIncludes("", []string{
		path.Join(p, fp+"_connection.h"),
		"google/cloud/version.h",
	}, []string{"memory"})
	a.TracingConnectionCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_tracing_connection.h"), []string{
		"google/cloud/internal/opentelemetry.h",
		"google/cloud/internal/traced_stream_range.h",
	}, []string{"memory", "utility"})

	// gRPC Stub
	stubLocals := append([]string{
		grpcPbH,
		"google/cloud/options.h",
		"google/cloud/status_or.h",
		"google/cloud/version.h",
	}, extraGrpcHeaders...)
	if a.HasAsyncRPCs || a.HasGRPCLRO {
		stubLocals = append(stubLocals, "google/cloud/completion_queue.h", "google/cloud/future.h")
	}
	if a.HasStreamingRead {
		stubLocals = append(stubLocals, "google/cloud/internal/streaming_read_rpc.h")
	}
	if a.HasStreamingWrite {
		stubLocals = append(stubLocals, "google/cloud/internal/streaming_write_rpc.h")
	}
	if a.HasBidiStreaming {
		stubLocals = append(stubLocals, "google/cloud/async_streaming_read_write_rpc.h")
	}
	if a.HasAsyncRPCs && a.HasStreamingRead {
		stubLocals = append(stubLocals, "google/cloud/internal/async_streaming_read_rpc.h")
	}
	if a.HasAsyncRPCs && a.HasStreamingWrite {
		stubLocals = append(stubLocals, "google/cloud/internal/async_streaming_write_rpc.h")
	}
	if a.ExperimentalOperationContext {
		stubLocals = append(stubLocals, path.Join(p, "internal/operation_context.h"))
	}
	a.StubHIncludes = formatIncludes("", stubLocals, []string{"memory", "utility"})

	stubCCLocals := []string{
		"google/cloud/grpc_error_delegate.h",
		"google/cloud/status_or.h",
		grpcPbH,
	}
	if a.HasStreamingWrite {
		stubCCLocals = append(stubCCLocals, "google/cloud/internal/streaming_write_rpc_impl.h")
	}
	if a.HasBidiStreaming {
		stubCCLocals = append(stubCCLocals, "google/cloud/internal/async_read_write_stream_impl.h")
	}
	if a.HasAsyncRPCs && a.HasStreamingRead {
		stubCCLocals = append(stubCCLocals, "google/cloud/internal/async_streaming_read_rpc_impl.h")
	}
	if a.HasAsyncRPCs && a.HasStreamingWrite {
		stubCCLocals = append(stubCCLocals, "google/cloud/internal/async_streaming_write_rpc_impl.h")
	}
	a.StubCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_stub.h"), stubCCLocals, []string{"memory", "utility"})

	// Stub factory
	a.StubFactoryHIncludes = formatIncludes("", []string{
		path.Join(p, "internal", fp+"_stub.h"),
		"google/cloud/internal/unified_grpc_credentials.h",
		"google/cloud/options.h",
		"google/cloud/version.h",
	}, []string{"memory"})
	a.StubFactoryCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_stub_factory.h"), []string{
		path.Join(p, "internal", fp+"_auth_decorator.h"),
		path.Join(p, "internal", fp+"_logging_decorator.h"),
		path.Join(p, "internal", fp+"_metadata_decorator.h"),
		path.Join(p, "internal", fp+"_stub.h"),
		path.Join(p, "internal", fp+"_tracing_stub.h"),
		"google/cloud/common_options.h",
		"google/cloud/grpc_options.h",
		"google/cloud/internal/algorithm.h",
		"google/cloud/internal/opentelemetry.h",
		"google/cloud/log.h",
		"google/cloud/options.h",
		grpcPbH,
	}, []string{"memory", "utility"})

	// Auth / Logging / Metadata / Tracing / RoundRobin decorators
	a.AuthHIncludes = formatIncludes("", []string{
		path.Join(p, "internal", fp+"_stub.h"),
		"google/cloud/internal/unified_grpc_credentials.h",
		"google/cloud/version.h",
	}, []string{"memory", "set", "string"})
	a.AuthCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_auth_decorator.h"), []string{
		grpcPbH,
		"google/cloud/internal/async_read_write_stream_auth.h",
		"google/cloud/internal/async_streaming_read_rpc_auth.h",
		"google/cloud/internal/async_streaming_write_rpc_auth.h",
		"google/cloud/internal/streaming_write_rpc_impl.h",
		"google/cloud/status_or.h",
	}, []string{"memory", "utility"})

	a.LoggingHIncludes = formatIncludes("", []string{
		path.Join(p, "internal", fp+"_stub.h"),
		"google/cloud/tracing_options.h",
		"google/cloud/version.h",
	}, []string{"memory", "set", "string"})
	a.LoggingCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_logging_decorator.h"), []string{
		"google/cloud/internal/async_read_write_stream_logging.h",
		"google/cloud/internal/async_streaming_read_rpc_logging.h",
		"google/cloud/internal/async_streaming_write_rpc_logging.h",
		"google/cloud/internal/log_wrapper.h",
		"google/cloud/internal/streaming_read_rpc_logging.h",
		"google/cloud/internal/streaming_write_rpc_logging.h",
		"google/cloud/status_or.h",
		grpcPbH,
	}, []string{"memory", "set", "string", "utility"})

	a.MetadataHIncludes = formatIncludes("", []string{
		path.Join(p, "internal", fp+"_stub.h"),
		"google/cloud/version.h",
	}, []string{"map", "memory", "string"})
	a.MetadataCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_metadata_decorator.h"), []string{
		grpcPbH,
		"google/cloud/grpc_options.h",
		"absl/strings/str_cat.h",
		"google/cloud/internal/api_client_header.h",
		"google/cloud/internal/routing_matcher.h",
		"google/cloud/internal/url_encode.h",
		"google/cloud/status_or.h",
		"absl/strings/str_cat.h",
		"absl/strings/str_join.h",
	}, []string{"memory", "string", "utility", "vector"})

	tracingStubHLocals := []string{
		path.Join(p, "internal", fp+"_stub.h"),
		"google/cloud/internal/trace_propagator.h",
		"google/cloud/options.h",
		"google/cloud/version.h",
	}
	tracingStubHSys := []string{"memory"}
	if a.ExperimentalOperationContext {
		tracingStubHLocals = append(tracingStubHLocals, "google/cloud/internal/opentelemetry.h")
		tracingStubHSys = append(tracingStubHSys, "functional")
	}
	a.TracingStubHIncludes = formatIncludes("", tracingStubHLocals, tracingStubHSys)
	a.TracingStubCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_tracing_stub.h"), []string{
		"google/cloud/internal/async_read_write_stream_tracing.h",
		"google/cloud/internal/async_streaming_read_rpc_tracing.h",
		"google/cloud/internal/async_streaming_write_rpc_tracing.h",
		"google/cloud/internal/grpc_opentelemetry.h",
		"google/cloud/internal/streaming_read_rpc_tracing.h",
		"google/cloud/internal/streaming_write_rpc_tracing.h",
	}, []string{"memory", "utility"})

	a.RoundRobinHIncludes = formatIncludes("", []string{
		path.Join(p, "internal", fp+"_stub.h"),
		"google/cloud/version.h",
	}, []string{"memory", "mutex", "vector"})
	a.RoundRobinCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_round_robin_decorator.h"), nil, []string{"memory", "mutex", "utility", "vector"})

	// Connection impl
	a.ConnectionImplHIncludes = formatIncludes("", []string{
		path.Join(p, "internal", fp+"_retry_traits.h"),
		path.Join(p, "internal", fp+"_stub.h"),
		path.Join(p, fp+"_connection.h"),
		path.Join(p, fp+"_connection_idempotency_policy.h"),
		path.Join(p, fp+"_options.h"),
		"google/cloud/background_threads.h",
		"google/cloud/backoff_policy.h",
		"google/cloud/future.h",
		"google/cloud/options.h",
		"google/cloud/polling_policy.h",
		"google/cloud/status_or.h",
		"google/cloud/stream_range.h",
		"google/cloud/version.h",
	}, []string{"memory"})
	connImplCCLocals := []string{
		path.Join(p, "internal", fp+"_option_defaults.h"),
		"google/cloud/background_threads.h",
		"google/cloud/common_options.h",
		"google/cloud/grpc_options.h",
		"google/cloud/internal/pagination_range.h",
		"google/cloud/internal/retry_loop.h",
	}
	if a.HasGRPCLRO {
		connImplCCLocals = append(connImplCCLocals, "google/cloud/internal/async_long_running_operation.h")
	}
	a.ConnectionImplCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_connection_impl.h"), connImplCCLocals, []string{"memory", "utility"})

	// REST includes
	a.RestConnectionHIncludes = formatIncludes("", []string{
		path.Join(p, fp+"_connection.h"),
		"google/cloud/options.h",
		"google/cloud/version.h",
	}, []string{"memory"})
	a.RestConnectionCCIncludes = formatIncludes(path.Join(p, fp+"_rest_connection.h"), []string{
		path.Join(p, fp+"_options.h"),
		path.Join(p, "internal", fp+"_option_defaults.h"),
		path.Join(p, "internal", fp+"_rest_connection_impl.h"),
		path.Join(p, "internal", fp+"_rest_stub_factory.h"),
		path.Join(p, "internal", fp+"_tracing_connection.h"),
		"google/cloud/common_options.h",
		"google/cloud/credentials.h",
		"google/cloud/internal/rest_background_threads_impl.h",
		"google/cloud/internal/rest_options.h",
	}, []string{"memory", "utility"})

	a.RestConnectionImplHIncludes = formatIncludes("", []string{
		path.Join(p, "internal", fp+"_rest_stub.h"),
		path.Join(p, "internal", fp+"_retry_traits.h"),
		path.Join(p, fp+"_connection.h"),
		path.Join(p, fp+"_connection_idempotency_policy.h"),
		path.Join(p, fp+"_options.h"),
		"google/cloud/background_threads.h",
		"google/cloud/backoff_policy.h",
		"google/cloud/options.h",
		"google/cloud/status_or.h",
		"google/cloud/stream_range.h",
		"google/cloud/version.h",
	}, []string{"memory"})
	restConnImplCCLocals := []string{
		path.Join(p, "internal", fp+"_option_defaults.h"),
		"google/cloud/common_options.h",
		"google/cloud/internal/async_rest_long_running_operation.h",
		"google/cloud/internal/async_rest_long_running_operation_custom.h",
		"google/cloud/internal/extract_long_running_result.h",
		"google/cloud/internal/pagination_range.h",
		"google/cloud/internal/rest_retry_loop.h",
		"google/cloud/rest_options.h",
	}
	if a.HasDiscoveryLRO {
		restConnImplCCLocals = append(restConnImplCCLocals, "google/cloud/internal/rest_lro_helpers.h")
	}
	a.RestConnectionImplCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_rest_connection_impl.h"), restConnImplCCLocals, []string{"memory", "utility"})

	restStubLocals := append([]string{
		pbH,
		"google/cloud/completion_queue.h",
		"google/cloud/internal/rest_client.h",
		"google/cloud/internal/rest_context.h",
		"google/cloud/options.h",
		"google/cloud/status_or.h",
		"google/cloud/version.h",
	}, extraPbHeaders...)
	if a.HasAnyLRO {
		restStubLocals = append(restStubLocals, "google/cloud/future.h")
	}
	a.RestStubHIncludes = formatIncludes("", restStubLocals, []string{"memory"})
	a.RestStubCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_rest_stub.h"), append([]string{
		pbH,
		"google/cloud/common_options.h",
		"absl/strings/str_cat.h",
		"google/cloud/internal/rest_stub_helpers.h",
		"google/cloud/status_or.h",
	}, extraPbHeaders...), []string{"memory", "thread", "utility", "vector"})

	a.RestStubFactoryHIncludes = formatIncludes("", []string{
		path.Join(p, "internal", fp+"_rest_stub.h"),
		"google/cloud/options.h",
		"google/cloud/version.h",
	}, []string{"memory"})
	a.RestStubFactoryCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_rest_stub_factory.h"), []string{
		path.Join(p, "internal", fp+"_rest_logging_decorator.h"),
		path.Join(p, "internal", fp+"_rest_metadata_decorator.h"),
		path.Join(p, "internal", fp+"_rest_stub.h"),
		"google/cloud/common_options.h",
		"google/cloud/internal/algorithm.h",
		"google/cloud/internal/populate_rest_options.h",
		"google/cloud/log.h",
		"google/cloud/options.h",
		"google/cloud/rest_options.h",
	}, []string{"memory", "utility"})

	a.RestLoggingHIncludes = formatIncludes("", []string{
		path.Join(p, "internal", fp+"_rest_stub.h"),
		"google/cloud/tracing_options.h",
		"google/cloud/version.h",
	}, []string{"memory", "set", "string"})
	a.RestLoggingCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_rest_logging_decorator.h"), []string{
		"google/cloud/internal/log_wrapper.h",
		"google/cloud/status_or.h",
	}, []string{"memory", "utility"})

	a.RestMetadataHIncludes = formatIncludes("", []string{
		path.Join(p, "internal", fp+"_rest_stub.h"),
		"google/cloud/version.h",
	}, []string{"future", "memory", "string"})
	a.RestMetadataCCIncludes = formatIncludes(path.Join(p, "internal", fp+"_rest_metadata_decorator.h"), []string{
		"absl/strings/str_cat.h",
		"google/cloud/internal/api_client_header.h",
		"google/cloud/internal/rest_set_metadata.h",
		"google/cloud/internal/routing_matcher.h",
		"google/cloud/internal/url_encode.h",
		"google/cloud/status_or.h",
	}, []string{"memory", "utility"})

	// Unity build sources.cc
	var sourcesCC []string
	if a.GenerateGrpcTransport {
		sourcesCC = append(sourcesCC,
			path.Join(p, "internal", fp+"_auth_decorator.cc"),
			path.Join(p, "internal", fp+"_logging_decorator.cc"),
			path.Join(p, "internal", fp+"_metadata_decorator.cc"),
			path.Join(p, "internal", fp+"_stub.cc"),
			path.Join(p, "internal", fp+"_tracing_stub.cc"),
		)
		if a.GenerateRoundRobinDecorator {
			sourcesCC = append(sourcesCC, path.Join(p, "internal", fp+"_round_robin_decorator.cc"))
		}
		if !a.OmitStubFactory {
			sourcesCC = append(sourcesCC, path.Join(p, "internal", fp+"_stub_factory.cc"))
		}
		if !a.OmitConnection {
			sourcesCC = append(sourcesCC, path.Join(p, "internal", fp+"_connection_impl.cc"))
		}
	}
	if a.GenerateRestTransport {
		sourcesCC = append(sourcesCC,
			path.Join(p, "internal", fp+"_rest_logging_decorator.cc"),
			path.Join(p, "internal", fp+"_rest_metadata_decorator.cc"),
			path.Join(p, "internal", fp+"_rest_stub.cc"),
		)
		if !a.OmitStubFactory {
			sourcesCC = append(sourcesCC, path.Join(p, "internal", fp+"_rest_stub_factory.cc"))
		}
		if !a.OmitConnection {
			sourcesCC = append(sourcesCC,
				path.Join(p, "internal", fp+"_rest_connection_impl.cc"),
				path.Join(p, fp+"_rest_connection.cc"),
			)
		}
	}
	if !a.OmitConnection {
		sourcesCC = append(sourcesCC,
			path.Join(p, "internal", fp+"_option_defaults.cc"),
			path.Join(p, "internal", fp+"_tracing_connection.cc"),
			path.Join(p, fp+"_connection.cc"),
			path.Join(p, fp+"_connection_idempotency_policy.cc"),
		)
	}
	if !a.OmitClient {
		sourcesCC = append(sourcesCC, path.Join(p, fp+"_client.cc"))
	}
	a.SourcesCCIncludes = formatIncludes("", sourcesCC, nil)
}

func computeOperationPollingInfo(opService string) (getPath, cancelPath []restPathSegment, setFields, awaitSetFields []restFieldCopy) {
	switch opService {
	case "RegionOperations":
		getPath = []restPathSegment{
			{Literal: "compute"},
			{Literal: "v1", IsAPIVersion: true},
			{Literal: "projects"},
			{FieldAccessor: "request.project()", IsField: true},
			{Literal: "regions"},
			{FieldAccessor: "request.region()", IsField: true},
			{Literal: "operations"},
			{FieldAccessor: "request.operation()", IsField: true, IsLast: true},
		}
		cancelPath = getPath
		setFields = []restFieldCopy{
			{Setter: "set_operation", ValueExpr: "op"},
			{Setter: "set_project", ValueExpr: "request.project()"},
			{Setter: "set_region", ValueExpr: "request.region()"},
		}
		awaitSetFields = []restFieldCopy{
			{Setter: "set_operation", ValueExpr: "info.operation"},
			{Setter: "set_project", ValueExpr: "info.project"},
			{Setter: "set_region", ValueExpr: "info.region"},
		}
	case "ZoneOperations":
		getPath = []restPathSegment{
			{Literal: "compute"},
			{Literal: "v1", IsAPIVersion: true},
			{Literal: "projects"},
			{FieldAccessor: "request.project()", IsField: true},
			{Literal: "zones"},
			{FieldAccessor: "request.zone()", IsField: true},
			{Literal: "operations"},
			{FieldAccessor: "request.operation()", IsField: true, IsLast: true},
		}
		cancelPath = getPath
		setFields = []restFieldCopy{
			{Setter: "set_operation", ValueExpr: "op"},
			{Setter: "set_project", ValueExpr: "request.project()"},
			{Setter: "set_zone", ValueExpr: "request.zone()"},
		}
		awaitSetFields = []restFieldCopy{
			{Setter: "set_operation", ValueExpr: "info.operation"},
			{Setter: "set_project", ValueExpr: "info.project"},
			{Setter: "set_zone", ValueExpr: "info.zone"},
		}
	case "GlobalOrganizationOperations":
		getPath = []restPathSegment{
			{Literal: "compute"},
			{Literal: "v1", IsAPIVersion: true},
			{Literal: "locations"},
			{Literal: "global"},
			{Literal: "operations"},
			{FieldAccessor: "request.operation()", IsField: true, IsLast: true},
		}
		cancelPath = getPath
		setFields = []restFieldCopy{
			{Setter: "set_operation", ValueExpr: "op"},
		}
		awaitSetFields = []restFieldCopy{
			{Setter: "set_operation", ValueExpr: "info.operation"},
		}
	default: // GlobalOperations
		getPath = []restPathSegment{
			{Literal: "compute"},
			{Literal: "v1", IsAPIVersion: true},
			{Literal: "projects"},
			{FieldAccessor: "request.project()", IsField: true},
			{Literal: "global"},
			{Literal: "operations"},
			{FieldAccessor: "request.operation()", IsField: true, IsLast: true},
		}
		cancelPath = getPath
		setFields = []restFieldCopy{
			{Setter: "set_operation", ValueExpr: "op"},
			{Setter: "set_project", ValueExpr: "request.project()"},
		}
		awaitSetFields = []restFieldCopy{
			{Setter: "set_operation", ValueExpr: "info.operation"},
			{Setter: "set_project", ValueExpr: "info.project"},
		}
	}
	return getPath, cancelPath, setFields, awaitSetFields
}
