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
	"strings"
	"unicode"
)

// camelCaseToSnakeCase converts a CamelCase identifier to snake_case following
// google-cloud-cpp's CamelCaseToSnakeCase convention.
func camelCaseToSnakeCase(input string) string {
	var b strings.Builder
	b.Grow(len(input) + 4)
	for i := 0; i < len(input); i++ {
		c := input[i]
		lower := byte(unicode.ToLower(rune(c)))
		if c != '_' && i+2 < len(input) {
			if unicode.IsUpper(rune(input[i+1])) && unicode.IsLower(rune(input[i+2])) {
				b.WriteByte(lower)
				b.WriteByte('_')
				continue
			}
		}
		if c != '_' && i+1 < len(input) {
			if (unicode.IsLower(rune(c)) || unicode.IsDigit(rune(c))) && unicode.IsUpper(rune(input[i+1])) {
				b.WriteByte(lower)
				b.WriteByte('_')
				continue
			}
		}
		b.WriteByte(lower)
	}
	out := b.String()
	out = strings.ReplaceAll(out, "big_query", "bigquery")
	return out
}

// serviceFilePrefix converts a C++ service name (e.g. "SecretManagerService",
// "TopicAdmin", "Addresses") into the file prefix ("secret_manager",
// "topic_admin", "addresses").
func serviceFilePrefix(serviceName string) string {
	trimmed := strings.TrimSuffix(serviceName, "Service")
	if trimmed == "" {
		trimmed = serviceName
	}
	return camelCaseToSnakeCase(trimmed)
}

// productNamespace derives the C++ namespace from a product path.
// E.g. "google/cloud/secretmanager/v1" -> "secretmanager_v1",
// "google/cloud/storage" -> "storage",
// "google/cloud/spanner/admin" -> "spanner_admin".
func productNamespace(productPath string) string {
	p := strings.Trim(productPath, "/")
	p = strings.TrimPrefix(p, "google/cloud/")
	return strings.ReplaceAll(p, "/", "_")
}

// headerGuardPrefix derives the C++ header guard prefix from a product path.
// E.g. "google/cloud/secretmanager/v1" -> "GOOGLE_CLOUD_CPP_GOOGLE_CLOUD_SECRETMANAGER_V1_".
func headerGuardPrefix(productPath string) string {
	p := strings.Trim(productPath, "/")
	p = strings.ReplaceAll(p, "/", "_")
	return "GOOGLE_CLOUD_CPP_" + strings.ToUpper(p) + "_"
}

// protoIDToCppFQN converts a Sidekick proto ID (e.g. ".google.cloud.secretmanager.v1.Secret")
// into a C++ fully qualified type name ("google::cloud::secretmanager::v1::Secret").
func protoIDToCppFQN(id string) string {
	trimmed := strings.TrimPrefix(id, ".")
	return strings.ReplaceAll(trimmed, ".", "::")
}

// protoFileToPbHeader converts "google/cloud/secretmanager/v1/service.proto" to
// "google/cloud/secretmanager/v1/service.pb.h".
func protoFileToPbHeader(protoFile string) string {
	if protoFile == "" {
		return ""
	}
	return strings.TrimSuffix(protoFile, ".proto") + ".pb.h"
}

// protoFileToGrpcPbHeader converts "google/cloud/secretmanager/v1/service.proto" to
// "google/cloud/secretmanager/v1/service.grpc.pb.h".
func protoFileToGrpcPbHeader(protoFile string) string {
	if protoFile == "" {
		return ""
	}
	return strings.TrimSuffix(protoFile, ".proto") + ".grpc.pb.h"
}

// cppFieldName returns the C++ accessor/identifier name for a protobuf field,
// escaping C++ keywords with a trailing underscore matching protoc's C++ backend.
func cppFieldName(name string) string {
	lower := strings.ToLower(name)
	if cppKeywords[lower] {
		return lower + "_"
	}
	return lower
}

// cppKeywords contains C++ reserved keywords that protoc escapes with a trailing underscore.
var cppKeywords = map[string]bool{
	"alignas": true, "alignof": true, "and": true, "and_eq": true,
	"asm": true, "auto": true, "bitand": true, "bitor": true,
	"bool": true, "break": true, "case": true, "catch": true,
	"char": true, "char8_t": true, "char16_t": true, "char32_t": true,
	"class": true, "compl": true, "concept": true, "const": true,
	"consteval": true, "constexpr": true, "constinit": true, "const_cast": true,
	"continue": true, "co_await": true, "co_return": true, "co_yield": true,
	"decltype": true, "default": true, "delete": true, "do": true,
	"double": true, "dynamic_cast": true, "else": true, "enum": true,
	"explicit": true, "export": true, "extern": true, "false": true,
	"float": true, "for": true, "friend": true, "goto": true,
	"if": true, "inline": true, "int": true, "long": true,
	"mutable": true, "namespace": true, "new": true, "noexcept": true,
	"not": true, "not_eq": true, "nullptr": true, "operator": true,
	"or": true, "or_eq": true, "private": true, "protected": true,
	"public": true, "register": true, "reinterpret_cast": true, "requires": true,
	"return": true, "short": true, "signed": true, "sizeof": true,
	"static": true, "static_assert": true, "static_cast": true, "struct": true,
	"switch": true, "template": true, "this": true, "thread_local": true,
	"throw": true, "true": true, "try": true, "typedef": true,
	"typeid": true, "typename": true, "union": true, "unsigned": true,
	"using": true, "virtual": true, "void": true, "volatile": true,
	"wchar_t": true, "while": true, "xor": true, "xor_eq": true,
	"NULL": true,
}

// fieldPathAccessor converts a dotted proto field path (e.g. "secret.name")
// into a C++ getter chain ("request.secret().name()").
func fieldPathAccessor(rootVar string, fieldPath string) string {
	parts := strings.Split(fieldPath, ".")
	var b strings.Builder
	b.WriteString(rootVar)
	for _, p := range parts {
		if p == "" {
			continue
		}
		b.WriteByte('.')
		b.WriteString(cppFieldName(p))
		b.WriteString("()")
	}
	return b.String()
}
