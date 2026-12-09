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
	"regexp"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/sidekick/api"
)

type routingPatternAnnotation struct {
	Regex         string
	FieldAccessor string
	IsLast        bool
}

type routingParamAnnotation struct {
	Key           string
	FieldAccessor string
	HasPatterns   bool
	Patterns      []routingPatternAnnotation
	IsLast        bool
}

type restPathSegment struct {
	Literal        string
	FieldAccessor  string
	IsAPIVersion   bool
	IsField        bool
	IsMultiSegment bool
	IsVerb         bool
	IsLast         bool
}

type restQueryParamAnnotation struct {
	WireName      string
	CppExpr       string
	IsBool        bool
	IsInt         bool
	IsString      bool
	CheckPresence bool
	PresenceExpr  string
}

type restBindingAnnotation struct {
	Verb         string
	PathSegments []restPathSegment
	BodyField    string
	HasBody      bool
	QueryParams  []restQueryParamAnnotation
}

type restFieldCopy struct {
	Setter    string
	ValueExpr string
}

// buildRoutingAnnotations builds gRPC x-goog-request-params routing metadata
// from explicit google.api.routing (AIP-4222) or implicit google.api.http bindings.
func buildRoutingAnnotations(m *api.Method) (params []routingParamAnnotation, hasExplicit bool, hasImplicit bool) {
	if len(m.Routing()) > 0 {
		hasExplicit = true
		for _, r := range m.Routing() {
			p := routingParamAnnotation{
				Key:         r.Name(),
				HasPatterns: true,
			}
			for _, v := range r.Variants() {
				accessor := fieldPathAccessor("request", strings.Join(v.FieldPath(), "."))
				regex := buildRoutingRegex(v)
				p.Patterns = append(p.Patterns, routingPatternAnnotation{
					Regex:         regex,
					FieldAccessor: accessor,
				})
			}
			if len(p.Patterns) > 0 {
				p.Patterns[len(p.Patterns)-1].IsLast = true
				p.FieldAccessor = p.Patterns[0].FieldAccessor
			}
			params = append(params, p)
		}
		if len(params) > 0 {
			params[len(params)-1].IsLast = true
		}
		return params, hasExplicit, false
	}

	// Implicit routing from first HTTP binding path variables.
	if m.PathInfo() == nil || len(m.PathInfo().Bindings()) == 0 {
		return nil, false, false
	}
	binding := m.PathInfo().Bindings()[0]
	if binding.PathTemplate() == nil {
		return nil, false, false
	}
	seen := map[string]bool{}
	for _, seg := range binding.PathTemplate().Segments() {
		if seg.Variable() == nil {
			continue
		}
		fp := strings.Join(seg.Variable().FieldPath(), ".")
		if fp == "" || seen[fp] {
			continue
		}
		seen[fp] = true
		params = append(params, routingParamAnnotation{
			Key:           fp,
			FieldAccessor: fieldPathAccessor("request", fp),
			HasPatterns:   false,
		})
	}
	if len(params) > 0 {
		hasImplicit = true
		params[len(params)-1].IsLast = true
	}
	return params, false, hasImplicit
}

// buildRoutingRegex converts an AIP-4222 RoutingInfoVariant into a C++ regex
// pattern with a single capture group matching google-cloud-cpp's RoutingMatcher.
func buildRoutingRegex(v *api.RoutingInfoVariant) string {
	var b strings.Builder
	for _, s := range v.Prefix().Segments() {
		b.WriteString(routingSegmentRegex(s))
		b.WriteByte('/')
	}
	b.WriteByte('(')
	for i, s := range v.Matching().Segments() {
		if i > 0 {
			b.WriteByte('/')
		}
		b.WriteString(routingSegmentRegex(s))
	}
	b.WriteByte(')')
	for _, s := range v.Suffix().Segments() {
		b.WriteByte('/')
		b.WriteString(routingSegmentRegex(s))
	}
	return b.String()
}

func routingSegmentRegex(seg string) string {
	switch seg {
	case "*":
		return "[^/]+"
	case "**":
		return ".+"
	default:
		return regexp.QuoteMeta(seg)
	}
}

// buildRestPathSegments converts a Sidekick PathTemplate into C++ rest_internal::EncodePath segments.
func buildRestPathSegments(pt *api.PathTemplate) []restPathSegment {
	if pt == nil {
		return nil
	}
	var out []restPathSegment
	for i, seg := range pt.Segments() {
		if lit := seg.Literal(); lit != "" {
			isAPIVer := i == 1 && (strings.HasPrefix(lit, "v1") || strings.HasPrefix(lit, "v2") || lit == "beta" || lit == "alpha")
			out = append(out, restPathSegment{
				Literal:      lit,
				IsAPIVersion: isAPIVer,
			})
			continue
		}
		if v := seg.Variable(); v != nil {
			fp := strings.Join(v.FieldPath(), ".")
			isMulti := false
			for _, vs := range v.Segments() {
				if vs == "**" || strings.Contains(vs, "/") {
					isMulti = true
					break
				}
			}
			// If variable has multiple segments (e.g. {name=projects/*/secrets/*}),
			// google-cloud-cpp treats multi-segment path variables appropriately.
			if len(v.Segments()) > 1 {
				isMulti = true
			}
			out = append(out, restPathSegment{
				FieldAccessor:  fieldPathAccessor("request", fp),
				IsField:        true,
				IsMultiSegment: isMulti,
			})
		}
	}
	if pt.Verb() != "" {
		out = append(out, restPathSegment{
			Literal: pt.Verb(),
			IsVerb:  true,
		})
	}
	if len(out) > 0 {
		out[len(out)-1].IsLast = true
	}
	return out
}

// buildRestQueryParams builds sorted query parameter annotations for a REST binding.
func buildRestQueryParams(binding *api.PathBinding, inputMsg *api.Message, model *api.API) []restQueryParamAnnotation {
	if binding == nil || inputMsg == nil {
		return nil
	}
	qpMap := binding.QueryParameters()
	if len(qpMap) == 0 {
		return nil
	}
	var out []restQueryParamAnnotation
	for _, f := range inputMsg.Fields() {
		if !qpMap[f.Name()] {
			continue
		}
		if f.Repeated() || f.Map() {
			continue
		}
		accessor := fieldPathAccessor("request", f.Name())
		qp := restQueryParamAnnotation{
			WireName: f.Name(),
		}
		switch {
		case isBoolField(f):
			qp.IsBool = true
			qp.CppExpr = accessor
		case isIntField(f):
			qp.IsInt = true
			qp.CppExpr = accessor
		case isStringField(f):
			qp.IsString = true
			qp.CppExpr = accessor
		case f.Typez() == api.TypezMessage:
			// Handle well-known wrapper types or skip non-scalar messages.
			if wrapperExpr, isBool, isInt, ok := wrapperQueryExpr(f, accessor); ok {
				qp.IsBool = isBool
				qp.IsInt = isInt
				qp.IsString = !isBool && !isInt
				qp.CheckPresence = true
				qp.PresenceExpr = fmt.Sprintf("request.has_%s()", cppFieldName(f.Name()))
				qp.CppExpr = wrapperExpr
			} else {
				continue
			}
		default:
			continue
		}
		out = append(out, qp)
	}
	slices.SortFunc(out, func(a, b restQueryParamAnnotation) int {
		return strings.Compare(a.WireName, b.WireName)
	})
	return out
}

func wrapperQueryExpr(f *api.Field, accessor string) (expr string, isBool bool, isInt bool, ok bool) {
	switch f.TypezID() {
	case ".google.protobuf.BoolValue":
		return accessor + ".value()", true, false, true
	case ".google.protobuf.Int32Value", ".google.protobuf.Int64Value",
		".google.protobuf.UInt32Value", ".google.protobuf.UInt64Value":
		return accessor + ".value()", false, true, true
	case ".google.protobuf.StringValue":
		return accessor + ".value()", false, false, true
	default:
		return "", false, false, false
	}
}

func restVerbTitle(verb string) string {
	switch strings.ToUpper(verb) {
	case "GET":
		return "Get"
	case "POST":
		return "Post"
	case "PUT":
		return "Put"
	case "DELETE":
		return "Delete"
	case "PATCH":
		return "Patch"
	default:
		return "Post"
	}
}
