// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"
)

func TestSchemaImportCGMES2(t *testing.T) {
	testSchemaImport(t, CGMES2, CGMES2_SCHEMA, "cim_schema_import_test.v2.json", "a6f707ccee7f0bcae4af8899e60a07abf001ee17462060b286dfce659f4e1811")
}

func TestSchemaImportCGMES3(t *testing.T) {
	testSchemaImport(t, CGMES3, CGMES3_SCHEMA, "cim_schema_import_test.v3.json", "9195f9df36272cd277913604ab2ca1fbc12d3b08edc9083634c39235ce3e19dc")
}

func testSchemaImport(t *testing.T, version, schema, output, expectedHash string) {
	t.Helper()
	t.Logf("Start CIM schema import test for %s", version)

	t.Log("Write imported schema to file:", output)
	f, err := os.Create(output)
	if err != nil {
		t.Fatalf("Cannot create output file: %v", err)
	}
	defer f.Close()

	cimSpec := NewCIMSpecification(version)
	if err := cimSpec.ImportCIMSchemaFiles(schema); err != nil {
		t.Fatalf("Failed to import CIM schema files: %v", err)
	}

	hasher := sha256.New()
	mw := io.MultiWriter(f, hasher)
	if err := cimSpec.printSpecification(mw); err != nil {
		t.Fatalf("printSpecification failed: %v", err)
	}

	hash := fmt.Sprintf("%x", hasher.Sum(nil))
	t.Logf("SHA256 hash of output file: %s", hash)

	// Test output file against expected hash
	if hash != expectedHash {
		t.Errorf("hash mismatch:\nwant: %q\ngot:  %q", expectedHash, hash)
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
				t.Errorf("extractText() mismatch:\nwant: %q\ngot:  %q", tc.expected, actual)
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
				t.Errorf("cleanText() mismatch:\nwant: %q\ngot:  %q", tc.expected, actual)
			}
		})
	}
}
