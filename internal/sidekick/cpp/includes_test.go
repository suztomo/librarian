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

func TestFormatIncludes(t *testing.T) {
	got := formatIncludes(
		"google/cloud/secretmanager/v1/secret_manager_client.h",
		[]string{"google/cloud/version.h", "google/cloud/options.h", "google/cloud/version.h", ""},
		[]string{"string", "memory", "string"},
	)
	want := []string{
		`"google/cloud/secretmanager/v1/secret_manager_client.h"`,
		`"google/cloud/options.h"`,
		`"google/cloud/version.h"`,
		`<memory>`,
		`<string>`,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("formatIncludes mismatch (-want +got):\n%s", diff)
	}
}
