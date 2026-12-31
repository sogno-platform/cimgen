// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

import (
	"path/filepath"
	"sort"
	"strings"
	"text/template"
)

// GenerateCpp generates C++ source files from the CIM specification.
func (spec *CIMSpecification) GenerateCpp(outputDir string) error {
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
	sourceDir := filepath.Join(languagesDir, "cpp", "static")
	if err := copyFilesWithPattern(sourceDir, outputDir, "*.[ch]*"); err != nil {
		return err
	}

	spec.setLangTypesCpp()
	spec.setDefaultValuesCpp()

	extraFuncs := template.FuncMap{
		"getCppImports":         getCppImports,
		"collectAttributeTypes": collectAttributeTypes,
		"joinAttributesCpp":     joinAttributesCpp,
	}
	if err := generateFiles("cpp_header", ".hpp", outputDir, spec.Classes, extraFuncs); err != nil {
		return err
	}
	if err := generateFiles("cpp_object", ".cpp", outputDir, spec.Classes, extraFuncs); err != nil {
		return err
	}
	if err := generateFiles("cpp_enum_header", ".hpp", outputDir, spec.Enums, nil); err != nil {
		return err
	}
	if err := generateFiles("cpp_enum_object", ".cpp", outputDir, spec.Enums, nil); err != nil {
		return err
	}
	if err := generateFile("cpp_constants_header", "CimConstants.hpp", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("cpp_constants_object", "CimConstants.cpp", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("cpp_classlist_header", "CIMClassList.hpp", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("cpp_classlist_object", "CIMClassList.cpp", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("cpp_profile_header", "CGMESProfile.hpp", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("cpp_profile_object", "CGMESProfile.cpp", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("cpp_iec61970", "IEC61970.hpp", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFiles("cpp_float_header", ".hpp", outputDir, spec.CIMDatatypes, nil); err != nil {
		return err
	}
	if err := generateFiles("cpp_float_object", ".cpp", outputDir, spec.CIMDatatypes, nil); err != nil {
		return err
	}
	for _, pt := range spec.PrimitiveTypes {
		if pt.Id == DataTypeFloat || pt.Id == DataTypeDecimal {
			if err := generateFile("cpp_float_header", pt.Id+".hpp", outputDir, pt, nil); err != nil {
				return err
			}
			if err := generateFile("cpp_float_object", pt.Id+".cpp", outputDir, pt, nil); err != nil {
				return err
			}
		} else if pt.Id != DataTypeBoolean && pt.Id != DataTypeInteger {
			if err := generateFile("cpp_string_header", pt.Id+".hpp", outputDir, pt, nil); err != nil {
				return err
			}
			if err := generateFile("cpp_string_object", pt.Id+".cpp", outputDir, pt, nil); err != nil {
				return err
			}
		}
	}
	return nil
}

// setLangTypesCpp sets types for attributes based on their data types for C++ code generation.
func (cimSpec *CIMSpecification) setLangTypesCpp() {
	for _, t := range cimSpec.Classes {
		for _, attr := range t.Attributes {
			if attr.IsList {
				attr.LangType = "std::vector"
			} else if attr.IsCIMDatatype {
				attr.LangType = MapDatatypeCpp(DataTypeFloat)
			} else {
				attr.LangType = MapDatatypeCpp(attr.DataType)
			}
		}
	}

	for _, t := range cimSpec.PrimitiveTypes {
		t.LangType = MapDatatypeCpp(t.Id)
	}

	for _, t := range cimSpec.CIMDatatypes {
		t.LangType = MapDatatypeCpp(t.PrimitiveType)
	}
}

func MapDatatypeCpp(t string) string {
	switch t {
	case DataTypeObject:
		return "Class*"
	case DataTypeInteger:
		return "int"
	case DataTypeBoolean:
		return "bool"
	case DataTypeFloat, DataTypeDecimal:
		return "double"
	default: // primitive string attribute
		return "std::string"
	}
}

// setDefaultValuesCpp sets default values for attributes based on their data types for C++ code generation.
func (cimSpec *CIMSpecification) setDefaultValuesCpp() {
	for _, t := range cimSpec.Classes {
		for _, attr := range t.Attributes {
			if attr.IsList {
				attr.DefaultValue = "{}" // Set default value for list attributes
			} else if attr.IsClass {
				attr.DefaultValue = "nullptr" // Set default value for class attributes
			} else if attr.IsEnumValue {
				attr.DefaultValue = "0" // Set default value for enum attributes
			} else if attr.IsCIMDatatype {
				attr.DefaultValue = MapDefaultValueCpp(DataTypeFloat)
			} else {
				attr.DefaultValue = MapDefaultValueCpp(attr.DataType)
			}
		}
	}
}

func MapDefaultValueCpp(t string) string {
	switch t {
	case DataTypeObject:
		return "nullptr"
	case DataTypeInteger:
		return "0"
	case DataTypeBoolean:
		return "false"
	case DataTypeFloat, DataTypeDecimal:
		return "0.0"
	default: // primitive string attribute
		return "\"\""
	}
}

// getCppImports collects all attribute class declarations as sorted list.
func getCppImports(cimClass CIMClass) []string {
	imports := make([]string, 0)
	for _, t := range cimClass.PrimitiveTypes {
		imports = append(imports, t)
	}
	for _, t := range cimClass.CIMDatatypes {
		imports = append(imports, t)
	}
	for _, t := range cimClass.EnumTypes {
		imports = append(imports, t)
	}
	sort.Strings(imports)
	return imports
}

// collectAttributeTypes collects attribute types.
// Each type appears only once, and the list is sorted.
func collectAttributeTypes(attributes []*CIMAttribute) []string {
	attributeTypes := make(map[string]bool)
	for _, attr := range attributes {
		if !(attr.IsPrimitive || attr.IsCIMDatatype || attr.IsEnumValue) {
			attributeTypes[attr.DataType] = true
		}
	}
	types := make([]string, 0, len(attributeTypes))
	for k := range attributeTypes {
		types = append(types, k)
	}
	sort.Strings(types)
	return types
}

// joinAttributesCpp joins nullptr assigns of all class attributes to one string.
func joinAttributesCpp(attributes []*CIMAttribute) string {
	filtered := make([]string, 0)
	for _, attr := range attributes {
		if attr.IsClass {
			filtered = append(filtered, attr.VariableName+"(nullptr)")
		}
	}
	return strings.Join(filtered, ", ")
}
