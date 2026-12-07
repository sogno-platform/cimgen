// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"fmt"
	"log/slog"
	"os"

	"github.com/sogno-platform/cimgen"
)

const (
	CGMES2        = "cgmes_v2_4_15"
	CGMES3        = "cgmes_v3_0_0"
	CGMES2_SCHEMA = "../cgmes-application-profiles-library/CGMES/PastReleases/v2-4/Original/RDFS/*.rdf"
	CGMES3_SCHEMA = "../cgmes-application-profiles-library/CGMES/CurrentRelease/RDFS/*.rdf"
)

func main() {
	var schemaPattern string
	var language string
	var cgmesVersion string
	var verbose bool
	var outputDir string

	flag.StringVar(&language, "lang", "", "target language (required: cpp, go, java, javadb, js, proto, python, python-simple)")
	flag.StringVar(&cgmesVersion, "version", CGMES3, "CGMES version ("+CGMES2+", "+CGMES3+")")
	flag.StringVar(&schemaPattern, "schema", "", "glob pattern for CIM schema files (or several patterns, separated by commas)")
	flag.StringVar(&outputDir, "output", "", "output directory")
	flag.BoolVar(&verbose, "v", false, "verbose logging")
	flag.BoolVar(&verbose, "verbose", false, "verbose logging")
	flag.Parse()

	logLevel := slog.LevelInfo
	var envLevelErr error
	envLevel := os.Getenv("CIMGEN_LOG_LEVEL")
	if envLevel == "" {
		envLevel = os.Getenv("LOG_LEVEL")
	}
	if envLevel != "" {
		envLevelErr = logLevel.UnmarshalText([]byte(envLevel))
	}
	if verbose {
		logLevel = slog.LevelDebug
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: logLevel})))

	if envLevelErr != nil {
		slog.Warn("invalid log level in environment variable, fallback to current level", "value", envLevel, "error", envLevelErr)
	}

	if language == "" {
		slog.Error("-lang is required")
		flag.Usage()
		os.Exit(1)
	}

	if cgmesVersion != CGMES2 && cgmesVersion != CGMES3 {
		slog.Error("-version must be "+CGMES2+" or "+CGMES3, "version", cgmesVersion)
		flag.Usage()
		os.Exit(1)
	}

	// Set default schema pattern for cgmes_v2_4_15 and cgmes_v3_0_0
	if schemaPattern == "" {
		if cgmesVersion == CGMES2 {
			schemaPattern = CGMES2_SCHEMA
		} else if cgmesVersion == CGMES3 {
			schemaPattern = CGMES3_SCHEMA
		}
	}

	// Set default output directory for cgmes_v2_4_15 and cgmes_v3_0_0
	if outputDir == "" {
		outputDir = "output/" + language
		if cgmesVersion == CGMES2 {
			outputDir += "/v2"
		} else if cgmesVersion == CGMES3 {
			outputDir += "/v3"
		}
	}

	slog.Debug("configuration",
		"language", language,
		"version", cgmesVersion,
		"schema", schemaPattern,
		"output", outputDir,
	)

	if err := run(schemaPattern, language, cgmesVersion, outputDir); err != nil {
		slog.Error("run failed", "error", err)
		os.Exit(1)
	}
}

func run(schemaPattern, language, cgmesVersion string, outputDir string) error {
	slog.Info("Generate code", "language", language, "schemaPattern", schemaPattern)

	// create and populate specification
	cimSpec := cimgen.NewCIMSpecification(cgmesVersion)
	if err := cimSpec.ImportCIMSchemaFiles(schemaPattern); err != nil {
		return fmt.Errorf("failed to import CIM schema files: %w", err)
	}

	type generatorFunc func(spec *cimgen.CIMSpecification, outputDir string) error

	generators := map[string]generatorFunc{
		"go":            (*cimgen.CIMSpecification).GenerateGo,
		"python":        (*cimgen.CIMSpecification).GeneratePython,
		"python-simple": (*cimgen.CIMSpecification).GeneratePythonSimple,
		"proto":         (*cimgen.CIMSpecification).GenerateProto,
		"java":          (*cimgen.CIMSpecification).GenerateJava,
		"javadb":        (*cimgen.CIMSpecification).GenerateJavaDB,
		"cpp":           (*cimgen.CIMSpecification).GenerateCpp,
		"js": func(spec *cimgen.CIMSpecification, outputDir string) error {
			slog.Warn("Javascript generation is experimental")
			return spec.GenerateJavaScript(outputDir)
		},
	}

	generator, ok := generators[language]
	if !ok {
		return fmt.Errorf("unsupported language: %s", language)
	}

	if err := generator(cimSpec, outputDir); err != nil {
		return fmt.Errorf("failed to generate %s code: %w", language, err)
	}

	slog.Info("Generated source files", "outputDir", outputDir)
	return nil
}
