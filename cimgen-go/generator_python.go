// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

import (
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/template"
)

var versionNumberRegex = regexp.MustCompile(`\d+[._]\d+[._]\d+`)

// GeneratePython generates Python source files from the CIM specification.
func (spec *CIMSpecification) GeneratePython(outputDir string) error {
	if err := cleanAllRecursively(outputDir); err != nil {
		return err
	}

	if err := createOutputDir(outputDir); err != nil {
		return err
	}

	resourcesOutputDir := filepath.Join(outputDir, "resources")
	if err := createOutputDir(resourcesOutputDir); err != nil {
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
	sourceDir := filepath.Join(languagesDir, "python", "utils")
	if err := copyFilesWithPattern(sourceDir, utilsOutputDir, "*.[mp]*"); err != nil {
		return err
	}

	spec.setLangTypesPython()
	spec.setDefaultValuesPython()
	spec.addNoqaToEnumValueComments()

	if err := generateFiles("python_class", ".py", resourcesOutputDir, spec.Classes, nil); err != nil {
		return err
	}
	if err := generateFile("python_constants", "constants.py", utilsOutputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("python_profile", "profile.py", utilsOutputDir, spec, nil); err != nil {
		return err
	}
	extraFuncs := template.FuncMap{"getFixedImports": getFixedImports}
	if err := generateFiles("python_datatype", ".py", resourcesOutputDir, spec.CIMDatatypes, extraFuncs); err != nil {
		return err
	}
	if err := generateFiles("python_enum", ".py", resourcesOutputDir, spec.Enums, nil); err != nil {
		return err
	}
	if err := generateFiles("python_primitive", ".py", resourcesOutputDir, spec.PrimitiveTypes, nil); err != nil {
		return err
	}
	match := versionNumberRegex.FindString(spec.CGMESVersion)
	if match == "" {
		return fmt.Errorf("cannot parse %s to extract a number", spec.CGMESVersion)
	}
	versionNumber := strings.ReplaceAll(match, "_", ".")
	if err := generateFile("python_init", "__init__.py", resourcesOutputDir, versionNumber, nil); err != nil {
		return err
	}
	return nil
}

// GeneratePythonSimple generates simple Python source files from the CIM specification.
func (spec *CIMSpecification) GeneratePythonSimple(outputDir string) error {
	if err := cleanAllRecursively(outputDir); err != nil {
		return err
	}

	if err := createOutputDir(outputDir); err != nil {
		return err
	}

	spec.setLangTypesPython()
	spec.setDefaultValuesPython()

	if err := generateFiles("python_simple_class", ".py", outputDir, spec.Classes, nil); err != nil {
		return err
	}
	if err := generateFiles("python_simple_datatype", ".py", outputDir, spec.CIMDatatypes, nil); err != nil {
		return err
	}
	if err := generateFiles("python_simple_enum", ".py", outputDir, spec.Enums, nil); err != nil {
		return err
	}
	primitiveTypes := make(map[string]*CIMPrimitive, len(spec.PrimitiveTypes))
	for k, t := range spec.PrimitiveTypes {
		if t.Id != DataTypeString {
			primitiveTypes[k] = t
		}
	}
	if err := generateFiles("python_simple_primitive", ".py", outputDir, primitiveTypes, nil); err != nil {
		return err
	}
	if err := generateFile("python_simple_constants", "CimConstants.py", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("python_simple_baseclass", "Base.py", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("python_simple_profiles", "CGMESProfile.py", outputDir, spec, nil); err != nil {
		return err
	}
	allTypes := []string{"Base"}
	for _, t := range spec.Classes {
		allTypes = append(allTypes, t.Id)
	}
	for _, t := range spec.Enums {
		allTypes = append(allTypes, t.Id)
	}
	for _, t := range spec.CIMDatatypes {
		allTypes = append(allTypes, t.Id)
	}
	for _, t := range spec.PrimitiveTypes {
		if t.Id != DataTypeString {
			allTypes = append(allTypes, t.Id)
		}
	}
	sort.Strings(allTypes)
	if err := generateFile("python_simple_init", "__init__.py", outputDir, allTypes, nil); err != nil {
		return err
	}
	return nil
}

// setLangTypesPython sets types for attributes based on their data types for Python code generation.
func (cimSpec *CIMSpecification) setLangTypesPython() {
	for _, t := range cimSpec.Classes {
		for _, attr := range t.Attributes {
			if attr.IsList {
				attr.LangType = "list"
			} else if attr.IsClass {
				attr.LangType = "Optional[str]"
			} else if attr.IsEnumValue {
				attr.LangType = "str"
			} else if attr.IsCIMDatatype {
				attr.LangType = MapDatatypePython(DataTypeFloat)
			} else {
				attr.LangType = MapDatatypePython(attr.DataType)
			}
		}
	}

	for _, t := range cimSpec.PrimitiveTypes {
		t.LangType = MapDatatypePython(t.Id)
	}

	for _, t := range cimSpec.CIMDatatypes {
		t.LangType = MapDatatypePython(t.PrimitiveType)
	}
}

func MapDatatypePython(t string) string {
	switch t {
	case DataTypeObject:
		return "Optional[str]"
	case DataTypeInteger:
		return "int"
	case DataTypeBoolean:
		return "bool"
	case DataTypeFloat, DataTypeDecimal:
		return "float"
	default: // primitive string attribute
		return "str"
	}
}

// setDefaultValuesPython sets default values for attributes based on their data types for Python code generation.
func (cimSpec *CIMSpecification) setDefaultValuesPython() {
	for _, t := range cimSpec.Classes {
		for _, attr := range t.Attributes {
			setDefaultValuePython(attr)
		}
	}
	for _, t := range cimSpec.CIMDatatypes {
		for _, attr := range t.Attributes {
			setDefaultValuePython(attr)
		}
	}
}

func setDefaultValuePython(attr *CIMAttribute) {
	if attr.IsList || attr.IsClass || attr.IsEnumValue {
		attr.DefaultValue = "None"
	} else if attr.IsCIMDatatype {
		attr.DefaultValue = MapDefaultValuePython(DataTypeFloat)
	} else {
		attr.DefaultValue = MapDefaultValuePython(attr.DataType)
	}
}

func MapDefaultValuePython(t string) string {
	switch t {
	case DataTypeObject:
		return "None"
	case DataTypeInteger:
		return "0"
	case DataTypeBoolean:
		return "False"
	case DataTypeFloat, DataTypeDecimal:
		return "0.0"
	default: // primitive string attribute
		return "\"\""
	}
}

func (cimSpec *CIMSpecification) addNoqaToEnumValueComments() {
	for _, t := range cimSpec.Enums {
		for _, val := range t.Values {
			if val.Comment != "" {
				switch val.Label {
				case "cosPhi", "lPerl", "gPerg", "sPers", "HzPerHz", "VPerV", "APerA", "WPerW":
					val.Comment += "  # noqa: E501, RUF003"
				case "l", "I":
					val.Comment += "  # noqa: E501, E741"
				case "count":
					val.Comment += "  # noqa: E501  # type: ignore"
				default:
					val.Comment += "  # noqa: E501"
				}
			}
		}
	}
}

// getFixedImports collects the class names of all fixed attributes.
// Each class name appears only once, and the list is sorted.
func getFixedImports(cimType CIMDatatype) []string {
	imports := make(map[string]bool)
	for _, attr := range cimType.Attributes {
		if attr.IsFixed {
			imports[attr.DataType] = true
		}
	}
	result := make([]string, 0, len(imports))
	for k := range imports {
		result = append(result, k)
	}
	sort.Strings(result)
	return result
}
