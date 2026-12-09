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
	"strconv"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

type paramAnnotation struct {
	Name       string
	CppType    string
	SetterExpr string
	IsLast     bool
}

type docParamAnnotation struct {
	Name     string
	DocLines []string
}

type signatureAnnotation struct {
	Params    []paramAnnotation
	ParamList string
	DocParams []docParamAnnotation
	HasParams bool
	IsOmitted bool
}

type methodAnnotations struct {
	Name                         string
	ProtoName                    string
	DocLines                     []string
	IsDeprecated                 bool
	RequestType                  string
	ResponseType                 string
	ReturnType                   string
	StubReturnType               string
	AsyncReturnType              string
	ReturnsEmpty                 bool
	IsUnary                      bool
	IsPagination                 bool
	IsLRO                        bool
	IsGRPCLRO                    bool
	IsDiscoveryLRO               bool
	IsAnyLRO                     bool
	IsStreamingRead              bool
	IsStreamingWrite             bool
	IsBidiStreaming              bool
	IsStreaming                  bool
	IsMixin                      bool
	MixinStubField               string
	HasAsync                     bool
	IsAsyncStreamingRead         bool
	IsAsyncStreamingWrite        bool
	IsAsyncBidiStreaming         bool
	Idempotency                  string
	IsSetIamPolicy               bool
	ExperimentalOperationContext bool

	// Pagination
	PaginationItemType  string
	PaginationFieldName string
	IsMapPagination     bool
	PaginationRangeType string

	// LRO
	LROResponseType        string
	LROMetadataType        string
	LROReturnsEmpty        bool
	LRODeducedReturnsEmpty bool
	LROResultType          string
	LROExtractFunc         string
	LROOperationType       string
	LROPollingService      string
	LROPollingPath         string
	LROPollingParams       []restQueryParamAnnotation
	LROCancelPath          string

	// Method signatures (overloads on Client)
	Signatures []signatureAnnotation

	// gRPC Routing
	HasExplicitRouting        bool
	HasImplicitRouting        bool
	ExplicitRoutingParamCount string
	RoutingParams             []routingParamAnnotation

	// REST
	HasRest                bool
	RestVerb               string
	RestPathSegments       []restPathSegment
	RestBodyField          string
	RestHasBody            bool
	RestRequestResource    string
	HasRestQueryParams     bool
	RestQueryParams        []restQueryParamAnnotation
	RestAdditionalBindings []restBindingAnnotation
}

func (c *codec) annotateMethod(svc *api.Service, m *api.Method) *methodAnnotations {
	reqType := protoIDToCppFQN(m.InputTypeID())
	respType := protoIDToCppFQN(m.OutputTypeID())
	returnsEmpty := m.ReturnsEmpty() || m.OutputTypeID() == ".google.protobuf.Empty"

	isClientStream := m.ClientSideStreaming()
	isServerStream := m.ServerSideStreaming()
	isBidi := isClientStream && isServerStream
	isStreamRead := isServerStream && !isClientStream
	isStreamWrite := isClientStream && !isServerStream
	isStreaming := isClientStream || isServerStream

	// Mixin detection first so google.longrunning.Operations RPCs (GetOperation, etc.)
	// are NOT treated as LRO-initiating RPCs.
	isMixin := m.SourceService() != nil && m.SourceService().ID() != svc.ID()
	isOperationsMixin := isMixin && m.SourceService().ID() == ".google.longrunning.Operations"

	// LRO detection: standard google.longrunning.Operation OR AIP-151 Extended Operations (Compute)
	isGRPCLRO := !isOperationsMixin && (m.OperationInfo() != nil || m.OutputTypeID() == ".google.longrunning.Operation")
	isDiscoveryLRO := !isOperationsMixin && m.OperationService() != "" && !isGRPCLRO
	isAnyLRO := isGRPCLRO || isDiscoveryLRO

	// Pagination detection (including Compute map-field AggregatedList)
	isPagination, pageItemType, pageFieldName, isMapPagination := c.detectPagination(m)
	if isStreaming || isAnyLRO {
		isPagination = false
	}

	isUnary := !isStreaming && !isAnyLRO && !isPagination

	// Mixin stub routing
	mixinStubField := "grpc_stub_"
	if isMixin {
		switch m.SourceService().ID() {
		case ".google.longrunning.Operations":
			mixinStubField = "operations_stub_"
		case ".google.cloud.location.Locations":
			mixinStubField = "locations_stub_"
		case ".google.iam.v1.IAMPolicy":
			mixinStubField = "iampolicy_stub_"
		}
	}

	// Async RPC flags
	hasAsync := c.genAsyncRPCs[m.Name()] || c.genAsyncRPCs[svc.Name()+"."+m.Name()]
	isAsyncStreamRead := hasAsync && isStreamRead
	isAsyncStreamWrite := hasAsync && isStreamWrite
	isAsyncBidi := hasAsync && isBidi

	// LRO types
	lroOpType := respType
	lroRespType := respType
	lroMetaType := respType
	lroReturnsEmpty := false
	lroResultType := respType
	lroExtractFunc := "ExtractLongRunningResultResponse"
	if isGRPCLRO {
		lroOpType = "google::longrunning::Operation"
		if oi := m.OperationInfo(); oi != nil {
			lroRespType = protoIDToCppFQN(oi.ResponseTypeID())
			lroMetaType = protoIDToCppFQN(oi.MetadataTypeID())
			if oi.ResponseTypeID() == ".google.protobuf.Empty" {
				lroReturnsEmpty = true
				lroResultType = lroMetaType
				lroExtractFunc = "ExtractLongRunningResultMetadata"
			} else {
				lroResultType = lroRespType
				lroExtractFunc = "ExtractLongRunningResultResponse"
			}
		}
	} else if isDiscoveryLRO {
		lroOpType = respType
		lroRespType = respType
		lroMetaType = respType
		lroResultType = respType
	}

	// Return types
	var returnType, stubReturnType, asyncReturnType string
	switch {
	case isBidi:
		stubReturnType = fmt.Sprintf("std::unique_ptr<google::cloud::AsyncStreamingReadWriteRpc<%s, %s>>", reqType, respType)
		returnType = stubReturnType
		asyncReturnType = stubReturnType
	case isStreamRead:
		stubReturnType = fmt.Sprintf("std::unique_ptr<google::cloud::internal::StreamingReadRpc<%s>>", respType)
		returnType = fmt.Sprintf("StreamRange<%s>", respType)
		asyncReturnType = fmt.Sprintf("std::unique_ptr<google::cloud::internal::AsyncStreamingReadRpc<%s>>", respType)
	case isStreamWrite:
		stubReturnType = fmt.Sprintf("std::unique_ptr<google::cloud::internal::StreamingWriteRpc<%s, %s>>", reqType, respType)
		returnType = stubReturnType
		asyncReturnType = fmt.Sprintf("std::unique_ptr<google::cloud::internal::AsyncStreamingWriteRpc<%s, %s>>", reqType, respType)
	case isAnyLRO:
		stubReturnType = fmt.Sprintf("StatusOr<%s>", lroOpType)
		returnType = fmt.Sprintf("future<StatusOr<%s>>", lroResultType)
		asyncReturnType = fmt.Sprintf("future<StatusOr<%s>>", lroOpType)
	case isPagination:
		stubReturnType = fmt.Sprintf("StatusOr<%s>", respType)
		returnType = fmt.Sprintf("StreamRange<%s>", pageItemType)
		asyncReturnType = fmt.Sprintf("future<StatusOr<%s>>", respType)
	case returnsEmpty:
		stubReturnType = "Status"
		returnType = "Status"
		asyncReturnType = "future<Status>"
	default:
		stubReturnType = fmt.Sprintf("StatusOr<%s>", respType)
		returnType = stubReturnType
		asyncReturnType = fmt.Sprintf("future<StatusOr<%s>>", respType)
	}

	// Idempotency
	idempotency := "kNonIdempotent"
	isSetIamPolicy := m.Name() == "SetIamPolicy" && m.InputTypeID() == ".google.iam.v1.SetIamPolicyRequest"
	if m.PathInfo() != nil && len(m.PathInfo().Bindings()) > 0 {
		verb := strings.ToUpper(m.PathInfo().Bindings()[0].Verb())
		if verb == "GET" || verb == "PUT" {
			idempotency = "kIdempotent"
		}
	}
	if m.Name() == "GetIamPolicy" || m.Name() == "TestIamPermissions" {
		idempotency = "kIdempotent"
	}

	// Routing
	routingParams, hasExplicitRouting, hasImplicitRouting := buildRoutingAnnotations(m)

	// REST binding
	hasRest := false
	restVerb := ""
	var restPathSegments []restPathSegment
	restBodyField := ""
	restHasBody := false
	restRequestResource := "request"
	var restQueryParams []restQueryParamAnnotation
	var restAdditional []restBindingAnnotation
	if m.PathInfo() != nil && len(m.PathInfo().Bindings()) > 0 {
		hasRest = true
		b0 := m.PathInfo().Bindings()[0]
		restVerb = restVerbTitle(b0.Verb())
		restPathSegments = buildRestPathSegments(b0.PathTemplate())
		restBodyField = m.PathInfo().BodyFieldPath()
		if restBodyField != "" {
			restHasBody = true
			if restBodyField != "*" {
				restRequestResource = fieldPathAccessor("request", restBodyField)
			}
		}
		restQueryParams = buildRestQueryParams(b0, m.InputType(), c.model)
		for _, ab := range m.PathInfo().Bindings()[1:] {
			restAdditional = append(restAdditional, restBindingAnnotation{
				Verb:         restVerbTitle(ab.Verb()),
				PathSegments: buildRestPathSegments(ab.PathTemplate()),
				BodyField:    restBodyField,
				HasBody:      restHasBody,
				QueryParams:  buildRestQueryParams(ab, m.InputType(), c.model),
			})
		}
	}

	// Method signatures
	sigs := c.buildMethodSignatures(svc, m)

	ann := &methodAnnotations{
		Name:                         m.Name(),
		ProtoName:                    m.Name(),
		DocLines:                     formatDocLines(m.Documentation()),
		IsDeprecated:                 m.Deprecated(),
		RequestType:                  reqType,
		ResponseType:                 respType,
		ReturnType:                   returnType,
		StubReturnType:               stubReturnType,
		AsyncReturnType:              asyncReturnType,
		ReturnsEmpty:                 returnsEmpty,
		IsUnary:                      isUnary,
		IsPagination:                 isPagination,
		IsLRO:                        isAnyLRO,
		IsGRPCLRO:                    isGRPCLRO,
		IsDiscoveryLRO:               isDiscoveryLRO,
		IsAnyLRO:                     isAnyLRO,
		IsStreamingRead:              isStreamRead,
		IsStreamingWrite:             isStreamWrite,
		IsBidiStreaming:              isBidi,
		IsStreaming:                  isStreaming,
		IsMixin:                      isMixin,
		MixinStubField:               mixinStubField,
		HasAsync:                     hasAsync,
		IsAsyncStreamingRead:         isAsyncStreamRead,
		IsAsyncStreamingWrite:        isAsyncStreamWrite,
		IsAsyncBidiStreaming:         isAsyncBidi,
		Idempotency:                  idempotency,
		IsSetIamPolicy:               isSetIamPolicy,
		ExperimentalOperationContext: c.experimentalOperationContext(),

		PaginationItemType:  pageItemType,
		PaginationFieldName: pageFieldName,
		IsMapPagination:     isMapPagination,
		PaginationRangeType: fmt.Sprintf("StreamRange<%s>", pageItemType),

		LROResponseType:        lroRespType,
		LROMetadataType:        lroMetaType,
		LROReturnsEmpty:        lroReturnsEmpty,
		LRODeducedReturnsEmpty: lroResultType == "google::protobuf::Empty",
		LROResultType:          lroResultType,
		LROExtractFunc:         lroExtractFunc,
		LROOperationType:       lroOpType,
		LROPollingService:      m.OperationService(),

		Signatures: sigs,

		HasExplicitRouting:        hasExplicitRouting,
		HasImplicitRouting:        hasImplicitRouting,
		ExplicitRoutingParamCount: strconv.Itoa(len(routingParams)),
		RoutingParams:             routingParams,

		HasRest:                hasRest,
		RestVerb:               restVerb,
		RestPathSegments:       restPathSegments,
		RestBodyField:          restBodyField,
		RestHasBody:            restHasBody,
		RestRequestResource:    restRequestResource,
		HasRestQueryParams:     len(restQueryParams) > 0,
		RestQueryParams:        restQueryParams,
		RestAdditionalBindings: restAdditional,
	}

	m.SetAnnotations(ann)
	return ann
}

func (c *codec) detectPagination(m *api.Method) (isPaginated bool, itemType string, fieldName string, isMap bool) {
	if m.OutputType() == nil || m.InputType() == nil {
		return false, "", "", false
	}
	// Standard Sidekick AIP-4233 pagination
	if m.Pagination() != nil && m.OutputType().Pagination() != nil && m.OutputType().Pagination().PageableItem() != nil {
		item := m.OutputType().Pagination().PageableItem()
		if item.Map() {
			return true, mapItemPairType(item, c.model), cppFieldName(item.Name()), true
		}
		return true, cppScalarType(item), cppFieldName(item.Name()), false
	}
	// Compute AggregatedList map-field pagination fallback:
	// Request has page_token & max_results (or page_size), response has next_page_token & map `items`.
	hasPageToken := false
	for _, f := range m.InputType().Fields() {
		if f.Name() == "page_token" {
			hasPageToken = true
			break
		}
	}
	if !hasPageToken {
		return false, "", "", false
	}
	hasNextPageToken := false
	var repeatedField *api.Field
	var mapField *api.Field
	for _, f := range m.OutputType().Fields() {
		if f.Name() == "next_page_token" {
			hasNextPageToken = true
		}
		if f.Map() && mapField == nil {
			mapField = f
		} else if f.Repeated() && repeatedField == nil {
			repeatedField = f
		}
	}
	if !hasNextPageToken {
		return false, "", "", false
	}
	if repeatedField != nil {
		return true, cppScalarType(repeatedField), cppFieldName(repeatedField.Name()), false
	}
	if mapField != nil {
		return true, mapItemPairType(mapField, c.model), cppFieldName(mapField.Name()), true
	}
	return false, "", "", false
}

func mapItemPairType(f *api.Field, model *api.API) string {
	if mt := f.MapType(); mt != nil && mt.Key() != nil && mt.Value() != nil {
		return fmt.Sprintf("std::pair<%s, %s>", cppScalarType(mt.Key()), cppScalarType(mt.Value()))
	}
	if msg := model.Message(f.TypezID()); msg != nil {
		var keyType, valType string
		for _, mf := range msg.Fields() {
			switch mf.Name() {
			case "key":
				keyType = cppScalarType(mf)
			case "value":
				valType = cppScalarType(mf)
			}
		}
		if keyType != "" && valType != "" {
			return fmt.Sprintf("std::pair<%s, %s>", keyType, valType)
		}
	}
	return "std::pair<std::string, std::string>"
}

func (c *codec) buildMethodSignatures(svc *api.Service, m *api.Method) []signatureAnnotation {
	if m.InputType() == nil || len(m.Signatures()) == 0 {
		return nil
	}
	fieldByName := map[string]*api.Field{}
	for _, f := range m.InputType().Fields() {
		fieldByName[f.Name()] = f
	}
	seenTypes := map[string]bool{}
	var out []signatureAnnotation
	for _, sig := range m.Signatures() {
		var params []paramAnnotation
		var docParams []docParamAnnotation
		var typeKeyParts []string
		var paramListParts []string
		valid := true
		for _, f := range sig.Fields() {
			if f == nil {
				valid = false
				break
			}
			if _, ok := fieldByName[f.Name()]; !ok {
				valid = false
				break
			}
			cppType := cppParamType(f, c.model)
			name := cppFieldName(f.Name())
			params = append(params, paramAnnotation{
				Name:       name,
				CppType:    cppType,
				SetterExpr: cppParamSetterExpr(f),
			})
			docParams = append(docParams, docParamAnnotation{
				Name:     name,
				DocLines: formatDocLines(f.Documentation()),
			})
			typeKeyParts = append(typeKeyParts, cppType)
			paramListParts = append(paramListParts, cppType+" "+name)
		}
		if !valid {
			continue
		}
		typeKey := strings.Join(typeKeyParts, ", ")
		if seenTypes[typeKey] {
			continue
		}
		seenTypes[typeKey] = true

		// Check signature-specific omission, e.g. "Pull(std::string const&, bool, std::int32_t)"
		sigID := fmt.Sprintf("%s(%s)", m.Name(), typeKey)
		qualSigID := fmt.Sprintf("%s.%s", svc.Name(), sigID)
		if c.omittedRPCs[sigID] || c.omittedRPCs[qualSigID] {
			continue
		}
		if len(params) > 0 {
			params[len(params)-1].IsLast = true
		}
		out = append(out, signatureAnnotation{
			Params:    params,
			ParamList: strings.Join(paramListParts, ", "),
			DocParams: docParams,
			HasParams: len(params) > 0,
		})
	}
	return out
}
