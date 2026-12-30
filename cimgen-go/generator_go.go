// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

import "path/filepath"

// GenerateGo generates Go source files from the CIM specification.
func (spec *CIMSpecification) GenerateGo(outputDir string) error {
	if err := cleanAllRecursively(outputDir); err != nil {
		return err
	}

	if err := createOutputDir(outputDir); err != nil {
		return err
	}

	// Copy all hardcoded files
	languagesDir, err := findLanguagesDir()
	if err != nil {
		return err
	}
	sourceDir := filepath.Join(languagesDir, "go")
	if err := copyFilesWithPattern(sourceDir, outputDir, "*.go"); err != nil {
		return err
	}

	spec.setLangTypesGo()

	if err := generateFiles("go_struct", ".go", outputDir, spec.Classes, nil); err != nil {
		return err
	}
	if err := generateFile("go_struct_lists", "cim_struct_lists.go", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFiles("go_enum", ".go", outputDir, spec.Enums, nil); err != nil {
		return err
	}
	if err := generateFiles("go_type_alias", ".go", outputDir, spec.CIMDatatypes, nil); err != nil {
		return err
	}
	if err := generateFile("go_constants", "cim_constants.go", outputDir, spec, nil); err != nil {
		return err
	}
	return nil
}

// setLangTypesGo sets types for attributes based on their data types for Go code generation.
func (cimSpec *CIMSpecification) setLangTypesGo() {
	for _, t := range cimSpec.Classes {
		for _, attr := range t.Attributes {
			if attr.IsList {
				attr.LangType = "[]" + MapDataTypeGo(attr.DataType)
			} else if attr.IsCIMDatatype {
				attr.LangType = MapDataTypeGo(DataTypeFloat)
			} else {
				attr.LangType = MapDataTypeGo(attr.DataType)
			}
		}
	}

	for _, t := range cimSpec.PrimitiveTypes {
		t.LangType = MapDataTypeGo(t.Id)
	}

	for _, t := range cimSpec.CIMDatatypes {
		t.LangType = MapDataTypeGo(t.PrimitiveType)
	}
}

func MapDataTypeGo(s string) string {
	switch s {
	case DataTypeBoolean:
		return "bool"
	case DataTypeInteger:
		return "int"
	case DataTypeFloat, DataTypeDecimal:
		return "float64"
	default: // primitive string attribute
		return "string"
	}
}
