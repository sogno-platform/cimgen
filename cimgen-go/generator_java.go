// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

import "path/filepath"

// GenerateJava generates Java source files from the CIM specification.
func (spec *CIMSpecification) GenerateJava(outputDir string) error {
	if err := cleanAllRecursively(outputDir); err != nil {
		return err
	}

	if err := createOutputDir(outputDir); err != nil {
		return err
	}

	mainOutputDir := filepath.Join(outputDir, "main")
	if err := createOutputDir(mainOutputDir); err != nil {
		return err
	}

	enumOutputDir := filepath.Join(outputDir, "types")
	if err := createOutputDir(enumOutputDir); err != nil {
		return err
	}

	utilsOutputDir := filepath.Join(outputDir, "utils")
	if err := createOutputDir(utilsOutputDir); err != nil {
		return err
	}

	// Copy all hardcoded files
	languagesDir, err := findLanguagesDir()
	if err != nil {
		return err
	}
	sourceDir := filepath.Join(languagesDir, "java")
	if err := copyFilesWithPattern(sourceDir, outputDir, "*.java"); err != nil {
		return err
	}
	sourceDir = filepath.Join(languagesDir, "java", "main")
	if err := copyFilesWithPattern(sourceDir, mainOutputDir, "*.java"); err != nil {
		return err
	}
	sourceDir = filepath.Join(languagesDir, "java", "utils")
	if err := copyFilesWithPattern(sourceDir, utilsOutputDir, "*.java"); err != nil {
		return err
	}

	spec.setLangTypesJava()

	if err := generateFiles("java_class", ".java", outputDir, spec.Classes, nil); err != nil {
		return err
	}
	if err := generateFiles("java_enum", ".java", enumOutputDir, spec.Enums, nil); err != nil {
		return err
	}
	if err := generateFile("java_constants", "CimConstants.java", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("java_classlist", "CimClassMap.java", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("java_profile", "CGMESProfile.java", outputDir, spec, nil); err != nil {
		return err
	}
	return nil
}

// GenerateJavaDB generates JavaDB source files from the CIM specification.
func (spec *CIMSpecification) GenerateJavaDB(outputDir string) error {
	if err := cleanAllRecursively(outputDir); err != nil {
		return err
	}

	if err := createOutputDir(outputDir); err != nil {
		return err
	}

	mainOutputDir := filepath.Join(outputDir, "main")
	if err := createOutputDir(mainOutputDir); err != nil {
		return err
	}

	enumOutputDir := filepath.Join(outputDir, "types")
	if err := createOutputDir(enumOutputDir); err != nil {
		return err
	}

	utilsOutputDir := filepath.Join(outputDir, "utils")
	if err := createOutputDir(utilsOutputDir); err != nil {
		return err
	}

	// Copy all hardcoded files
	languagesDir, err := findLanguagesDir()
	if err != nil {
		return err
	}
	sourceDir := filepath.Join(languagesDir, "javadb")
	if err := copyFilesWithPattern(sourceDir, outputDir, "*.java"); err != nil {
		return err
	}
	sourceDir = filepath.Join(languagesDir, "javadb", "main")
	if err := copyFilesWithPattern(sourceDir, mainOutputDir, "*.java"); err != nil {
		return err
	}
	sourceDir = filepath.Join(languagesDir, "javadb", "utils")
	if err := copyFilesWithPattern(sourceDir, utilsOutputDir, "*.java"); err != nil {
		return err
	}

	spec.setLangTypesJava()

	if err := generateFiles("javadb_class", ".java", outputDir, spec.Classes, nil); err != nil {
		return err
	}
	if err := generateFiles("javadb_enum", ".java", enumOutputDir, spec.Enums, nil); err != nil {
		return err
	}
	if err := generateFile("javadb_constants", "CimConstants.java", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("javadb_classlist", "CimClassMap.java", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("javadb_profile", "CGMESProfile.java", outputDir, spec, nil); err != nil {
		return err
	}
	return nil
}

// setLangTypesJava sets types for attributes based on their data types for Java code generation.
func (cimSpec *CIMSpecification) setLangTypesJava() {
	for _, t := range cimSpec.Classes {
		for _, attr := range t.Attributes {
			if attr.IsList {
				attr.LangType = "HashSet"
			} else if attr.IsCIMDatatype {
				attr.LangType = MapDatatypeJava(DataTypeFloat)
			} else {
				attr.LangType = MapDatatypeJava(attr.DataType)
			}
		}
	}

	for _, t := range cimSpec.PrimitiveTypes {
		t.LangType = MapDatatypeJava(t.Id)
	}

	for _, t := range cimSpec.CIMDatatypes {
		t.LangType = MapDatatypeJava(t.PrimitiveType)
	}
}

func MapDatatypeJava(t string) string {
	switch t {
	case DataTypeObject:
		return "Class"
	case DataTypeInteger:
		return "Integer"
	case DataTypeBoolean:
		return "Boolean"
	case DataTypeFloat, DataTypeDecimal:
		return "Double"
	default: // primitive string attribute
		return "String"
	}
}
