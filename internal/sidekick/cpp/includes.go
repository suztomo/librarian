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
	"slices"
	"strings"
)

// formatIncludes builds a deduplicated, sorted list of pre-quoted C++ `#include`
// targets: selfHeader first (if non-empty), then local `"..."` headers sorted
// alphabetically, then system `<...>` headers sorted alphabetically.
func formatIncludes(selfHeader string, localHeaders []string, systemHeaders []string) []string {
	var out []string
	seen := map[string]bool{}

	if selfHeader != "" {
		q := quoteLocal(selfHeader)
		out = append(out, q)
		seen[q] = true
	}

	var locals []string
	for _, h := range localHeaders {
		if h == "" {
			continue
		}
		q := quoteLocal(h)
		if !seen[q] {
			seen[q] = true
			locals = append(locals, q)
		}
	}
	slices.Sort(locals)
	out = append(out, locals...)

	var sys []string
	for _, h := range systemHeaders {
		if h == "" {
			continue
		}
		q := quoteSystem(h)
		if !seen[q] {
			seen[q] = true
			sys = append(sys, q)
		}
	}
	slices.Sort(sys)
	out = append(out, sys...)

	return out
}

func quoteLocal(h string) string {
	if strings.HasPrefix(h, `"`) && strings.HasSuffix(h, `"`) {
		return h
	}
	return `"` + h + `"`
}

func quoteSystem(h string) string {
	if strings.HasPrefix(h, "<") && strings.HasSuffix(h, ">") {
		return h
	}
	return "<" + h + ">"
}
