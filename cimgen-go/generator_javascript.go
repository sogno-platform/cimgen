// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

// GenerateJavaScript generates JavaScript source files from the CIM specification.
func (spec *CIMSpecification) GenerateJavaScript(outputDir string) error {
	if err := cleanAllRecursively(outputDir); err != nil {
		return err
	}

	if err := createOutputDir(outputDir); err != nil {
		return err
	}

	// TODO spec.setLangTypesJS()

	if err := generateFiles("js_class", ".js", outputDir, spec.Classes, nil); err != nil {
		return err
	}
	if err := generateFiles("js_datatype", ".js", outputDir, spec.CIMDatatypes, nil); err != nil {
		return err
	}
	if err := generateFiles("js_enum", ".js", outputDir, spec.Enums, nil); err != nil {
		return err
	}
	primitiveTypes := make(map[string]*CIMPrimitive, len(spec.PrimitiveTypes))
	for k, t := range spec.PrimitiveTypes {
		if t.Id != DataTypeString {
			primitiveTypes[k] = t
		}
	}
	if err := generateFiles("js_primitive", ".js", outputDir, primitiveTypes, nil); err != nil {
		return err
	}
	if err := generateFile("js_constants", "CimConstants.js", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("js_baseclass", "BaseClass.js", outputDir, spec, nil); err != nil {
		return err
	}
	if err := generateFile("js_profile", "CGMESProfile.js", outputDir, spec, nil); err != nil {
		return err
	}
	return nil
}
