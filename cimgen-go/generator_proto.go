// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

import (
	"sort"
	"strings"
	"text/template"
)

// GenerateProto generates Protocol Buffer source files from the CIM specification.
func (spec *CIMSpecification) GenerateProto(outputDir string) error {
	if err := cleanAllRecursively(outputDir); err != nil {
		return err
	}

	if err := createOutputDir(outputDir); err != nil {
		return err
	}

	// Rename enum values if they only differ in case from each other to avoid conflicts in protobuf
	for _, e := range spec.Enums {
		lowerCaseMap := make(map[string][]*CIMEnumValue)
		for _, v := range e.Values {
			lower := strings.ToLower(v.Label)
			lowerCaseMap[lower] = append(lowerCaseMap[lower], v)
		}

		for _, values := range lowerCaseMap {
			if len(values) > 1 {
				for _, v := range values {
					if strings.ToUpper(v.Label) == v.Label {
						v.Label = v.Label + "_u"
					}
				}
			}
		}
	}

	spec.setLangTypesProto()

	extraFuncs := template.FuncMap{"getProtoImports": getProtoImports}
	if err := generateFiles("proto_struct", ".proto", outputDir, spec.Classes, extraFuncs); err != nil {
		return err
	}
	if err := generateFiles("proto_enum", ".proto", outputDir, spec.Enums, nil); err != nil {
		return err
	}
	return nil
}

// setLangTypesProto sets types for attributes based on their data types for Protocol Buffer code generation.
func (cimSpec *CIMSpecification) setLangTypesProto() {
	for _, t := range cimSpec.Classes {
		for _, attr := range t.Attributes {
			if attr.UseIDReference {
				attr.LangType = "string"
			} else if attr.IsList || attr.IsClass || attr.IsEnumValue {
				attr.LangType = attr.DataType
			} else if attr.IsCIMDatatype {
				attr.LangType = MapDataTypeProto(DataTypeFloat)
			} else {
				attr.LangType = MapDataTypeProto(attr.DataType)
			}
		}
	}

	for _, t := range cimSpec.PrimitiveTypes {
		t.LangType = MapDataTypeProto(t.Id)
	}

	for _, t := range cimSpec.CIMDatatypes {
		t.LangType = MapDataTypeProto(t.PrimitiveType)
	}
}

func MapDataTypeProto(s string) string {
	switch s {
	case DataTypeBoolean:
		return "bool"
	case DataTypeInteger:
		return "int64"
	case DataTypeFloat, DataTypeDecimal:
		return "double"
	default: // primitive string attribute
		return "string"
	}
}

// getProtoImports collects attribute types.
// Each type appears only once, and the list is sorted.
func getProtoImports(cimClass CIMClass) []string {
	imports := make(map[string]bool)
	for _, attr := range cimClass.Attributes {
		if !(attr.IsPrimitive || attr.IsCIMDatatype) && attr.LangType != "string" {
			imports[attr.DataType] = true
		}
	}
	for _, e := range cimClass.EnumTypes {
		imports[e] = true
	}
	result := make([]string, 0, len(imports))
	for k := range imports {
		result = append(result, k)
	}
	sort.Strings(result)
	return result
}
