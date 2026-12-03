// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

import (
	"crypto/sha256"
	"fmt"
	"os"
	"testing"
)

func TestSchemaImportCGMES2(t *testing.T) {
	testSchemaImport(t, CGMES2, CGMES2_SCHEMA, "cim_schema_import_test.v2.json", "88dcbf756688f47ff996caadbec4f1ae9687a73930f79687240e98214a560c3c")
}

func TestSchemaImportCGMES3(t *testing.T) {
	testSchemaImport(t, CGMES3, CGMES3_SCHEMA, "cim_schema_import_test.v3.json", "c3dc41c98ae4038e39ec52d302c3d07f77bbc8184bee3a6e95e3e724ae992c8c")
}

func testSchemaImport(t *testing.T, cgmesVersion, schemaPattern, output, expectedHash string) {
	t.Helper()
	t.Logf("Start CIM schema import test for %s", cgmesVersion)

	t.Log("Write imported schema to file:", output)
	f, err := os.Create(output)
	if err != nil {
		t.Fatalf("Cannot create output file: %v", err)
	}
	defer f.Close()

	cimSpec := NewCIMSpecification(cgmesVersion)
	if err := cimSpec.ImportCIMSchemaFiles(schemaPattern); err != nil {
		t.Fatalf("ImportCIMSchemaFiles failed: %v", err)
	}

	if err := cimSpec.printSpecification(f); err != nil {
		t.Fatalf("printSpecification failed: %v", err)
	}

	// Compute hash of the output file for verification
	f.Sync()
	data, err := os.ReadFile(output)
	if err != nil {
		t.Fatalf("Cannot read output file for hashing: %v", err)
	}
	hash := sha256.Sum256(data)
	t.Logf("SHA256 hash of output file: %x", hash)

	// Test output file against expected hash
	if fmt.Sprintf("%x", hash) != expectedHash {
		t.Error("CIM schema import test failed, output file hash does not match expected hash")
	}
}

func TestExtractText(t *testing.T) {
	tests := []struct {
		name     string
		obj      map[string]interface{}
		key      string
		expected string
	}{
		{
			name: "key does not exist",
			obj: map[string]interface{}{
				"otherKey": map[string]interface{}{
					"_": "text",
				},
			},
			key:      "rdfs:comment",
			expected: "",
		},
		{
			name: "extract from map using underscore key",
			obj: map[string]interface{}{
				"rdfs:comment": map[string]interface{}{
					"_": "Description of the element",
				},
			},
			key:      "rdfs:comment",
			expected: "Description of the element",
		},
		{
			name: "extract from map using @rdfs:Literal",
			obj: map[string]interface{}{
				"rdfs:label": map[string]interface{}{
					"@rdfs:Literal": "ElementLabel",
				},
			},
			key:      "rdfs:label",
			expected: "ElementLabel",
		},
		{
			name: "underscore takes precedence over @rdfs:Literal",
			obj: map[string]interface{}{
				"rdfs:comment": map[string]interface{}{
					"_":             "Preferred text",
					"@rdfs:Literal": "Secondary text",
				},
			},
			key:      "rdfs:comment",
			expected: "Preferred text",
		},
		{
			name: "fallback to @rdfs:Literal if underscore is empty",
			obj: map[string]interface{}{
				"rdfs:comment": map[string]interface{}{
					"_":             "",
					"@rdfs:Literal": "Fallback text",
				},
			},
			key:      "rdfs:comment",
			expected: "Fallback text",
		},
		{
			name: "extract from slice of maps uses first element",
			obj: map[string]interface{}{
				"rdfs:comment": []map[string]interface{}{
					{"_": "First comment"},
					{"_": "Second comment"},
				},
			},
			key:      "rdfs:comment",
			expected: "First comment",
		},
		{
			name: "empty slice of maps returns empty string",
			obj: map[string]interface{}{
				"rdfs:comment": []map[string]interface{}{},
			},
			key:      "rdfs:comment",
			expected: "",
		},
		{
			name: "map without text keys returns empty string",
			obj: map[string]interface{}{
				"rdfs:comment": map[string]interface{}{
					"@someAttr": "value",
				},
			},
			key:      "rdfs:comment",
			expected: "",
		},
		{
			name: "string value returns string",
			obj: map[string]interface{}{
				"rdfs:comment": "plain text",
			},
			key:      "rdfs:comment",
			expected: "plain text",
		},
		{
			name: "nil value returns empty string",
			obj: map[string]interface{}{
				"rdfs:comment": nil,
			},
			key:      "rdfs:comment",
			expected: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractText(tc.obj, tc.key)
			if actual != tc.expected {
				t.Errorf("extractText() = %q, want %q", actual, tc.expected)
			}
		})
	}
}

func TestCleanText(t *testing.T) {
	tests := []struct {
		name       string
		htmlString string
		expected   string
	}{
		{
			name:       "text with tags, line breaks and other whitespaces",
			htmlString: "to:\n\u003cul\u003e\n\t\u003cli\u003eElectric vehicles (EVs)\u003c/li\u003e\n\t\u003cli\u003eElectrically powered",
			expected:   "to: Electric vehicles (EVs) Electrically powered",
		},
		{
			name:       "text with non-html tags",
			htmlString: "general structure: \"urn:\u0026lt;namespace\u0026gt;:\u0026lt;identifier\u0026gt;\" where \u0026lt;namespace\u0026gt; identifies",
			expected:   "general structure: 'urn::' where identifies",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := cleanText(tc.htmlString)
			if actual != tc.expected {
				t.Errorf("cleanText() = %q, want %q", actual, tc.expected)
			}
		})
	}
}
