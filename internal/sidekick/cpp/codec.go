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

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/license"
	"github.com/googleapis/librarian/internal/sidekick/api"
)

type codec struct {
	model   *api.API
	library *config.Library
	module  *config.CppModule

	copyrightYear string
	boilerPlate   []string
	productPath   string
	omittedRPCs   map[string]bool
	genAsyncRPCs  map[string]bool
}

func newCodec(model *api.API, library *config.Library, module *config.CppModule) *codec {
	copyrightYear := ""
	if module != nil && module.CopyrightYear != "" {
		copyrightYear = module.CopyrightYear
	} else if library != nil && library.CopyrightYear != "" {
		copyrightYear = library.CopyrightYear
	}
	if copyrightYear == "" {
		copyrightYear = "2026"
	}

	productPath := ""
	if module != nil && module.ProductPath != "" {
		productPath = module.ProductPath
	} else if module != nil && module.Output != "" {
		productPath = module.Output
	} else if library != nil && library.Output != "" {
		productPath = library.Output
	}
	productPath = strings.Trim(productPath, "/")

	omitted := map[string]bool{}
	genAsync := map[string]bool{}
	if module != nil {
		for _, r := range module.OmittedRpcs {
			omitted[r] = true
		}
		for _, r := range module.GenAsyncRpcs {
			genAsync[r] = true
		}
	}

	return &codec{
		model:         model,
		library:       library,
		module:        module,
		copyrightYear: copyrightYear,
		boilerPlate:   license.HeaderBulk(),
		productPath:   productPath,
		omittedRPCs:   omitted,
		genAsyncRPCs:  genAsync,
	}
}

func (c *codec) generateGrpcTransport() bool {
	if c.module == nil || c.module.GenerateGrpcTransport == nil {
		return true
	}
	return *c.module.GenerateGrpcTransport
}

func (c *codec) generateRestTransport() bool {
	return c.module != nil && c.module.GenerateRestTransport
}

func (c *codec) generateRoundRobinDecorator() bool {
	return c.module != nil && c.module.GenerateRoundRobinDecorator
}

func (c *codec) omitClient() bool {
	return c.module != nil && c.module.OmitClient
}

func (c *codec) omitConnection() bool {
	return c.module != nil && c.module.OmitConnection
}

func (c *codec) omitStubFactory() bool {
	return c.module != nil && c.module.OmitStubFactory
}

func (c *codec) experimentalOperationContext() bool {
	return c.module != nil && c.module.ExperimentalOperationContext
}
