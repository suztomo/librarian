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

	"github.com/googleapis/librarian/internal/sidekick/api"
)

// cppScalarType returns the C++ value type for a scalar or message/enum field.
func cppScalarType(f *api.Field) string {
	switch f.Typez() {
	case api.TypezDouble:
		return "double"
	case api.TypezFloat:
		return "float"
	case api.TypezInt64, api.TypezSfixed64, api.TypezSint64:
		return "std::int64_t"
	case api.TypezUint64, api.TypezFixed64:
		return "std::uint64_t"
	case api.TypezInt32, api.TypezSfixed32, api.TypezSint32:
		return "std::int32_t"
	case api.TypezUint32, api.TypezFixed32:
		return "std::uint32_t"
	case api.TypezBool:
		return "bool"
	case api.TypezString, api.TypezBytes:
		return "std::string"
	case api.TypezMessage, api.TypezEnum:
		return protoIDToCppFQN(f.TypezID())
	default:
		return "std::string"
	}
}

// cppParamType returns the C++ parameter type used in method_signature overloads.
func cppParamType(f *api.Field, model *api.API) string {
	if f.Map() {
		if mt := f.MapType(); mt != nil && mt.Key() != nil && mt.Value() != nil {
			return fmt.Sprintf("std::map<%s, %s> const&", cppScalarType(mt.Key()), cppScalarType(mt.Value()))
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
			return fmt.Sprintf("std::map<%s, %s> const&", keyType, valType)
		}
		return "std::map<std::string, std::string> const&"
	}
	if f.Repeated() {
		return fmt.Sprintf("std::vector<%s> const&", cppScalarType(f))
	}
	switch f.Typez() {
	case api.TypezMessage, api.TypezString, api.TypezBytes:
		return cppScalarType(f) + " const&"
	default:
		return cppScalarType(f)
	}
}

// cppParamSetterExpr returns the C++ statement that assigns a method_signature
// parameter into `request`.
func cppParamSetterExpr(f *api.Field) string {
	name := cppFieldName(f.Name())
	if f.Map() || f.Repeated() {
		return fmt.Sprintf("*request.mutable_%s() = {%s.begin(), %s.end()}", name, name, name)
	}
	if f.Typez() == api.TypezMessage {
		return fmt.Sprintf("*request.mutable_%s() = %s", name, name)
	}
	return fmt.Sprintf("request.set_%s(%s)", name, name)
}

// isStringField reports whether a protobuf field is string or bytes.
func isStringField(f *api.Field) bool {
	return f.Typez() == api.TypezString || f.Typez() == api.TypezBytes
}

// isBoolField reports whether a protobuf field is bool.
func isBoolField(f *api.Field) bool {
	return f.Typez() == api.TypezBool
}

// isIntField reports whether a protobuf field is an integer type.
func isIntField(f *api.Field) bool {
	switch f.Typez() {
	case api.TypezInt32, api.TypezInt64, api.TypezUint32, api.TypezUint64,
		api.TypezSint32, api.TypezSint64, api.TypezFixed32, api.TypezFixed64,
		api.TypezSfixed32, api.TypezSfixed64:
		return true
	default:
		return false
	}
}
