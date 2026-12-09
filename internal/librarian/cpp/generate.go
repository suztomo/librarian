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

// Package cpp provides functionality for generating C++ client libraries via Sidekick.
package cpp

import (
	"context"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/googleapis/librarian/internal/config"
	"github.com/googleapis/librarian/internal/serviceconfig"
	sidekickcpp "github.com/googleapis/librarian/internal/sidekick/cpp"
	"github.com/googleapis/librarian/internal/sidekick/parser"
	"github.com/googleapis/librarian/internal/sources"
	"golang.org/x/sync/errgroup"
)

// DefaultOutput returns the default output directory for a C++ library.
func DefaultOutput(name, defaultOut string) string {
	if defaultOut != "" {
		return filepath.Join(defaultOut, name)
	}
	return filepath.Join("google", "cloud", name)
}

// Generate generates a C++ client library using Sidekick.
func Generate(ctx context.Context, cfg *config.Config, library *config.Library, src *sources.Sources) error {
	modules, err := resolveModules(library)
	if err != nil {
		return err
	}
	if len(modules) == 0 {
		return fmt.Errorf("library %q has no C++ modules configured", library.Name)
	}

	var pc *config.Protoc
	if cfg != nil && cfg.Tools != nil {
		pc = cfg.Tools.Protoc
	}

	repoRoot, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getwd: %w", err)
	}

	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(runtime.NumCPU())
	for _, mod := range modules {
		g.Go(func() error {
			return generateModule(gctx, library, mod, src, pc, repoRoot)
		})
	}
	return g.Wait()
}

func generateModule(ctx context.Context, library *config.Library, mod *config.CppModule, src *sources.Sources, pc *config.Protoc, repoRoot string) error {
	modelCfg, err := moduleToModelConfig(library, mod, src, pc, repoRoot)
	if err != nil {
		return fmt.Errorf("module %s (%s): %w", mod.ServiceProto, mod.Output, err)
	}
	model, err := parser.CreateModel(modelCfg)
	if err != nil {
		return fmt.Errorf("parse %s: %w", mod.ServiceProto, err)
	}

	if mod.StagingClean {
		stageDir, err := os.MkdirTemp("", "librarian-cpp-stage-*")
		if err != nil {
			return fmt.Errorf("create staging dir: %w", err)
		}
		defer func() { _ = os.RemoveAll(stageDir) }()

		if err := sidekickcpp.Generate(ctx, model, stageDir, library, mod); err != nil {
			return fmt.Errorf("generate %s: %w", mod.ServiceProto, err)
		}
		if err := formatStagingDir(ctx, clangFormatBinary(library), repoRoot, stageDir); err != nil {
			return fmt.Errorf("format staging %s: %w", mod.ServiceProto, err)
		}
		if err := copyDirContents(stageDir, mod.Output); err != nil {
			return fmt.Errorf("copy staging %s -> %s: %w", stageDir, mod.Output, err)
		}
		return nil
	}

	if err := os.MkdirAll(mod.Output, 0o755); err != nil {
		return fmt.Errorf("mkdir %s: %w", mod.Output, err)
	}
	if err := sidekickcpp.Generate(ctx, model, mod.Output, library, mod); err != nil {
		return fmt.Errorf("generate %s: %w", mod.ServiceProto, err)
	}
	return nil
}

func moduleToModelConfig(library *config.Library, mod *config.CppModule, src *sources.Sources, pc *config.Protoc, repoRoot string) (*parser.ModelConfig, error) {
	if mod.ServiceProto == "" {
		return nil, fmt.Errorf("service_proto is required")
	}

	roots := slices.Clone(library.Roots)
	useLocalProtos := slices.Contains(roots, "protos") || (library.Cpp != nil && library.Cpp.AutoDiscoverProtos != "")
	if len(roots) == 0 {
		if useLocalProtos {
			roots = []string{"protos", "googleapis", "protobuf-src"}
		} else {
			roots = []string{"googleapis", "protobuf-src"}
		}
	} else {
		if useLocalProtos && !slices.Contains(roots, "protos") {
			roots = append([]string{"protos"}, roots...)
		}
		if src != nil && src.ProtobufSrc != "" && !slices.Contains(roots, "protobuf-src") {
			roots = append(roots, "protobuf-src")
		}
	}

	sourceConfig := sources.NewSourceConfig(src, roots)
	if useLocalProtos {
		sourceConfig.ExtraRoots = map[string]string{
			"protos": filepath.Join(repoRoot, "protos"),
		}
	}

	protoDir := path.Dir(filepath.ToSlash(mod.ServiceProto))
	protoFile := path.Base(filepath.ToSlash(mod.ServiceProto))
	sourceConfig.IncludeList = []string{protoFile}

	svcConfig := mod.ServiceConfig
	if svcConfig == "" && !useLocalProtos && src != nil && src.Googleapis != "" {
		if found, err := serviceconfig.Find(src.Googleapis, protoDir, config.LanguageCpp); err == nil && found != nil {
			svcConfig = found.ServiceConfig
		}
	}

	specFormat := config.SpecProtobuf
	if library.SpecificationFormat != "" {
		specFormat = library.SpecificationFormat
	}

	return &parser.ModelConfig{
		Language:            config.LanguageCpp,
		SpecificationFormat: specFormat,
		SpecificationSource: protoDir,
		ServiceConfig:       svcConfig,
		Source:              sourceConfig,
		Protoc:              pc,
	}, nil
}

// resolveModules returns a fresh slice of CppModules for library without
// mutating library.Cpp. It supports both explicit Modules and
// AutoDiscoverProtos (e.g., Compute's 130 services).
func resolveModules(library *config.Library) ([]*config.CppModule, error) {
	if library == nil || library.Cpp == nil {
		return nil, nil
	}
	cppCfg := library.Cpp
	var out []*config.CppModule

	for _, m := range cppCfg.Modules {
		out = append(out, applyModuleDefaults(m, cppCfg.Defaults, library))
	}

	if cppCfg.AutoDiscoverProtos != "" {
		discovered, err := discoverModules(library)
		if err != nil {
			return nil, err
		}
		out = append(out, discovered...)
	}
	return out, nil
}

func discoverModules(library *config.Library) ([]*config.CppModule, error) {
	cppCfg := library.Cpp
	matches, err := filepath.Glob(cppCfg.AutoDiscoverProtos)
	if err != nil {
		return nil, fmt.Errorf("glob %q: %w", cppCfg.AutoDiscoverProtos, err)
	}
	slices.Sort(matches)

	excluded := make(map[string]bool, len(cppCfg.ExcludedServices))
	for _, s := range cppCfg.ExcludedServices {
		excluded[s] = true
	}

	var modules []*config.CppModule
	for _, match := range matches {
		slash := filepath.ToSlash(match)
		relProto := strings.TrimPrefix(slash, "protos/")
		// Expect e.g. google/cloud/compute/<service>/v1/<service>.proto
		versionDir := path.Dir(relProto)
		serviceDir := path.Base(path.Dir(versionDir))
		if excluded[serviceDir] {
			continue
		}

		mod := cloneModule(cppCfg.Defaults)
		mod.ServiceProto = relProto
		mod.Output = versionDir
		mod.ProductPath = versionDir
		if year, ok := cppCfg.CopyrightYearOverrides[serviceDir]; ok {
			mod.CopyrightYear = year
		}
		modules = append(modules, applyModuleDefaults(mod, nil, library))
	}
	return modules, nil
}

func applyModuleDefaults(m, defaults *config.CppModule, library *config.Library) *config.CppModule {
	res := cloneModule(defaults)
	if m != nil {
		if m.Output != "" {
			res.Output = m.Output
		}
		if m.ProductPath != "" {
			res.ProductPath = m.ProductPath
		}
		if m.ServiceProto != "" {
			res.ServiceProto = m.ServiceProto
		}
		if m.ServiceConfig != "" {
			res.ServiceConfig = m.ServiceConfig
		}
		if m.CopyrightYear != "" {
			res.CopyrightYear = m.CopyrightYear
		}
		if len(m.Keep) > 0 {
			res.Keep = append(res.Keep, m.Keep...)
		}
		if m.StagingClean {
			res.StagingClean = true
		}
		if m.OmitClient {
			res.OmitClient = true
		}
		if m.OmitConnection {
			res.OmitConnection = true
		}
		if m.OmitStubFactory {
			res.OmitStubFactory = true
		}
		if m.OmitRepoMetadata {
			res.OmitRepoMetadata = true
		}
		if m.OmitDoc {
			res.OmitDoc = true
		}
		if m.GenerateGrpcTransport != nil {
			v := *m.GenerateGrpcTransport
			res.GenerateGrpcTransport = &v
		}
		if m.GenerateRestTransport {
			res.GenerateRestTransport = true
		}
		if m.GenerateRoundRobinDecorator {
			res.GenerateRoundRobinDecorator = true
		}
		if m.ExperimentalOperationContext {
			res.ExperimentalOperationContext = true
		}
		if len(m.RetryableStatusCodes) > 0 {
			res.RetryableStatusCodes = slices.Clone(m.RetryableStatusCodes)
		}
		if m.ServiceEndpointEnvVar != "" {
			res.ServiceEndpointEnvVar = m.ServiceEndpointEnvVar
		}
		if m.EmulatorEndpointEnvVar != "" {
			res.EmulatorEndpointEnvVar = m.EmulatorEndpointEnvVar
		}
		if m.EndpointLocationStyle != "" {
			res.EndpointLocationStyle = m.EndpointLocationStyle
		}
		if len(m.OmittedRpcs) > 0 {
			res.OmittedRpcs = slices.Clone(m.OmittedRpcs)
		}
		if len(m.GenAsyncRpcs) > 0 {
			res.GenAsyncRpcs = slices.Clone(m.GenAsyncRpcs)
		}
		if len(m.ServiceNameMapping) > 0 {
			res.ServiceNameMapping = maps.Clone(m.ServiceNameMapping)
		}
		if len(m.ServiceNameToComment) > 0 {
			res.ServiceNameToComment = maps.Clone(m.ServiceNameToComment)
		}
	}

	if res.Output == "" && library != nil {
		res.Output = library.Output
	}
	if res.ProductPath == "" {
		res.ProductPath = res.Output
	}
	if res.CopyrightYear == "" && library != nil {
		if library.Cpp != nil && library.Cpp.CopyrightYear != "" {
			res.CopyrightYear = library.Cpp.CopyrightYear
		} else {
			res.CopyrightYear = library.CopyrightYear
		}
	}
	return res
}

func cloneModule(m *config.CppModule) *config.CppModule {
	if m == nil {
		return &config.CppModule{}
	}
	cp := *m
	cp.Keep = slices.Clone(m.Keep)
	cp.RetryableStatusCodes = slices.Clone(m.RetryableStatusCodes)
	cp.OmittedRpcs = slices.Clone(m.OmittedRpcs)
	cp.GenAsyncRpcs = slices.Clone(m.GenAsyncRpcs)
	cp.ServiceNameMapping = maps.Clone(m.ServiceNameMapping)
	cp.ServiceNameToComment = maps.Clone(m.ServiceNameToComment)
	if m.GenerateGrpcTransport != nil {
		v := *m.GenerateGrpcTransport
		cp.GenerateGrpcTransport = &v
	}
	return &cp
}

func copyDirContents(srcDir, dstDir string) error {
	return filepath.WalkDir(srcDir, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if p == srcDir {
			return nil
		}
		rel, err := filepath.Rel(srcDir, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dstDir, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
}
