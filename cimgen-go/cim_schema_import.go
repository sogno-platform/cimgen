// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"golang.org/x/net/html"
)

// enum to determine primitve types
const (
	DataTypeString   = "String"
	DataTypeInteger  = "Integer"
	DataTypeBoolean  = "Boolean"
	DataTypeFloat    = "Float"
	DataTypeDate     = "Date"
	DataTypeDateTime = "DateTime"
	DateTypeDecimal  = "Decimal"
	DataTypeMonthDay = "MonthDay"
	DataTypeDuration = "Duration"
)

// enum for general data types
const (
	DataTypeEnum   = "Enum"
	DataTypeObject = "Object"
	DataTypeList   = "List"
)

// CIMAttribute represents a CIM attribute with its properties.
type CIMAttribute struct {
	Id                         string   // from RDF schema
	Label                      string   // from RDF schema
	Namespace                  string   // from RDF schema
	Comment                    string   // from RDF schema
	CIMMultiplicity            string   // from RDF schema
	IsList                     bool     // derived
	CIMAssociationUsed         string   // from RDF schema
	IsAssociationUsed          bool     // derived
	CIMIsFixed                 string   // from RDF schema
	IsFixed                    bool     // derived
	CIMInverseRole             string   // from RDF schema
	HasInverseRole             bool     // derived
	InverseRoleAttribute       string   // derived
	IsInverseRoleAttributeList bool     // derived
	CIMStereotype              string   // from RDF schema
	RDFRange                   string   // from RDF schema
	CIMDataType                string   // from RDF schema
	DataType                   string   // derived
	IsPrimitive                bool     // derived
	RDFDomain                  string   // from RDF schema
	RDFType                    string   // from RDF schema
	DefaultValue               string   // derived
	IsEnumValue                bool     // derived
	LangType                   string   // derived
	IsCIMDatatype              bool     // derived
	IsClass                    bool     // derived
	UseIDReference             bool     // derived
	Origins                    []string // from RDF schema
	CIMCategories              []string // from RDF schema
	VariableName               string   // derived
	CapitalizedVariableName    string   // derived
	ColumnName                 string   // derived
}

// CIMType represents a CIM class/type with its properties and attributes.
type CIMType struct {
	Id                 string          // from RDF schema - same as Label
	Namespace          string          // from RDF schema
	Comment            string          // from RDF schema
	CIMStereotype      string          // from RDF schema
	RDFType            string          // from RDF schema
	SuperType          string          // from RDF schema
	SuperTypes         []string        // derived
	SubTypes           []string        // derived
	HasClassAttributes bool            // derived
	PrimitiveTypes     []string        // derived
	CIMDatatypes       []string        // derived
	EnumTypes          []string        // derived
	MainOrigin         string          // derived
	Origins            []string        // from RDF schema
	CIMCategories      []string        // from RDF schema
	Attributes         []*CIMAttribute // from RDF schema
	TableName          string          // derived
}

type CIMDatatype struct {
	Id            string          // from RDF schema - same as Label
	Namespace     string          // from RDF schema
	Comment       string          // from RDF schema
	CIMStereotype string          // from RDF schema
	RDFType       string          // from RDF schema
	LangType      string          // derived
	PrimitiveType string          // derived
	Origins       []string        // from RDF schema
	CIMCategory   string          // from RDF schema
	Attributes    []*CIMAttribute // from RDF schema
}

type CIMPrimitive struct {
	Id            string   // from RDF schema - same as Label
	Namespace     string   // from RDF schema
	Comment       string   // from RDF schema
	CIMStereotype string   // from RDF schema
	RDFType       string   // from RDF schema
	DataType      string   // derived
	LangType      string   // derived
	Origins       []string // from RDF schema
}

// CIMEnum represents a CIM enumeration with its values.
type CIMEnum struct {
	Id            string          // from RDF schema - same as Label
	Namespace     string          // from RDF schema
	Comment       string          // from RDF schema
	CIMStereotype string          // from RDF schema
	RDFType       string          // from RDF schema
	Origins       []string        // from RDF schema
	Values        []*CIMEnumValue // from RDF schema
}

// CIMEnumValue represents a value of a CIM enumeration.
type CIMEnumValue struct {
	Id            string // from RDF schema
	Label         string // from RDF schema
	Comment       string // from RDF schema
	CIMStereotype string // from RDF schema
	RDFType       string // from RDF schema
}

// CIMOntology represents a CIM ontology with its properties.
type CIMOntology struct {
	Id             string   // from RDF schema
	Namespace      string   // from RDF schema
	OWLVersionIRI  string   // from RDF schema
	OWLVersionInfo string   // from RDF schema
	Keyword        string   // from RDF schema
	RDFType        string   // from RDF schema
	Name           string   // from RDF schema
	Priority       int      // derived
	Uris           []string // derived
}

// CIMSpecification represents the entire CIM specification with types, enums, and ontologies.
type CIMSpecification struct {
	SpecificationNamespaces map[string]string
	ProfileNamespaces       map[string]string
	Ontologies              map[string]*CIMOntology
	OntologyList            []*CIMOntology
	Types                   map[string]*CIMType
	Enums                   map[string]*CIMEnum
	PrimitiveTypes          map[string]*CIMPrimitive
	CIMDatatypes            map[string]*CIMDatatype
	CGMESVersion            string
}

// NewCIMSpecification creates and returns a new CIMSpecification instance.
func NewCIMSpecification(cgmesVersion string) *CIMSpecification {
	return &CIMSpecification{
		Types:                   make(map[string]*CIMType, 0),
		Enums:                   make(map[string]*CIMEnum, 0),
		Ontologies:              make(map[string]*CIMOntology, 0),
		OntologyList:            make([]*CIMOntology, 0),
		SpecificationNamespaces: map[string]string{"md": "http://iec.ch/TC57/61970-552/ModelDescription/1#"}, // NOSONAR
		ProfileNamespaces:       make(map[string]string),
		PrimitiveTypes:          make(map[string]*CIMPrimitive, 0),
		CIMDatatypes:            make(map[string]*CIMDatatype, 0),
		CGMESVersion:            cgmesVersion,
	}
}

// ImportCIMSchemaFiles imports CIM schema files matching the given glob pattern into the CIMSpecification.
// Or several patterns, separated by commas. The files within a pattern are processed in alphabetical order.
func (cimSpec *CIMSpecification) ImportCIMSchemaFiles(schemaFiles string) error {
	var allEntries []string
	for _, pattern := range strings.Split(schemaFiles, ",") {
		entries, err := filepath.Glob(pattern)
		if err != nil {
			return fmt.Errorf("failed to find schema files with glob pattern %s: %w", pattern, err)
		}
		sort.Strings(entries)
		allEntries = append(allEntries, entries...)
	}

	for _, entry := range allEntries {
		b, err := os.ReadFile(entry)
		if err != nil {
			return fmt.Errorf("failed to read schema file %s: %w", entry, err)
		}

		reader := bytes.NewReader(cleanComments(b))
		resultMap, err := DecodeToMap(reader)
		if err != nil {
			return fmt.Errorf("failed to decode schema file %s: %w", entry, err)
		}

		cimSpec.addRDFMap(resultMap)
	}

	cimSpec.postprocess()
	return nil
}

// addRDFMap adds the CIM types, enums, and ontology from the input map to the CIMSpecification.
func (cimSpec *CIMSpecification) addRDFMap(inputMap map[string]interface{}) {
	cimTypes, cimEnums, cimOntology, namespaces, cimDatatypes, cimPrimitives := processRDFMap(inputMap)
	if slices.Contains([]string{"", "FH", "DH", "DM"}, cimOntology.Keyword) {
		return
	}
	cimSpec.Types = mergeCimTypes(cimSpec.Types, cimTypes)
	cimSpec.Enums = mergeCimEnums(cimSpec.Enums, cimEnums)
	cimSpec.CIMDatatypes = mergeCIMDatatypes(cimSpec.CIMDatatypes, cimDatatypes)
	cimSpec.PrimitiveTypes = mergePrimitives(cimSpec.PrimitiveTypes, cimPrimitives)
	cimSpec.Ontologies[cimOntology.Keyword] = &cimOntology
	cimSpec.SpecificationNamespaces = mergeNamespaces(cimSpec.SpecificationNamespaces, namespaces)
}

// printSpecification prints the CIMSpecification to the provided writer in JSON format.
func (cimSpec *CIMSpecification) printSpecification(w io.Writer) error {
	fmt.Fprint(w, "[\n")
	jsonb, err := json.MarshalIndent(cimSpec.SpecificationNamespaces, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal SpecificationNamespaces: %w", err)
	}
	w.Write(jsonb)
	fmt.Fprint(w, ",\n")

	jsonb, err = json.MarshalIndent(cimSpec.Ontologies, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal Ontologies: %w", err)
	}
	w.Write(jsonb)
	fmt.Fprint(w, ",\n")

	jsonb, err = json.MarshalIndent(cimSpec.Types, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal Types: %w", err)
	}
	w.Write(jsonb)
	fmt.Fprint(w, ",\n")

	jsonb, err = json.MarshalIndent(cimSpec.Enums, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal Enums: %w", err)
	}
	w.Write(jsonb)
	fmt.Fprint(w, ",\n")

	jsonb, err = json.MarshalIndent(cimSpec.CIMDatatypes, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal CIMDatatypes: %w", err)
	}
	w.Write(jsonb)
	fmt.Fprint(w, ",\n")

	jsonb, err = json.MarshalIndent(cimSpec.PrimitiveTypes, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal PrimitiveTypes: %w", err)
	}
	w.Write(jsonb)
	fmt.Fprint(w, "\n]\n")
	return nil
}

// processRDFMap processes the RDF map and extracts CIM types, enums, and ontology.
func processRDFMap(inputMap map[string]interface{}) (map[string]*CIMType, map[string]*CIMEnum, CIMOntology, map[string]string, map[string]*CIMDatatype, map[string]*CIMPrimitive) {
	rdfMap := inputMap["rdf:RDF"].(map[string]interface{})
	namespaces := processNamespaces(rdfMap)

	descriptions := rdfMap["rdf:Description"].([]map[string]interface{})
	cimTypes := make(map[string]*CIMType, 0)
	cimDatatypes := make(map[string]*CIMDatatype, 0)
	cimPrimitives := make(map[string]*CIMPrimitive, 0)
	cimEnums := make(map[string]*CIMEnum, 0)
	cimEnumValues := make([]*CIMEnumValue, 0)
	cimAttributes := make([]*CIMAttribute, 0)
	var cimOntology CIMOntology
	cimOntology = processOntologyV2V3(descriptions)

	for _, v := range descriptions {
		objType := extractResource(v, "rdf:type")

		if strings.Contains(objType, "http://www.w3.org/2000/01/rdf-schema#Class") { // NOSONAR
			if extractStringOrResource(v["cims:stereotype"]) == "http://iec.ch/TC57/NonStandard/UML#enumeration" { // NOSONAR
				e := processEnum(v)
				e.Origins = []string{cimOntology.Keyword}
				cimEnums[e.Id] = &e
			} else if extractStringOrResource(v["cims:stereotype"]) == "CIMDatatype" {
				//TODO || extractStringOrResource(v["cims:stereotype"]) == "Compound" {
				e := processCIMDatatypes(v)
				e.Origins = []string{cimOntology.Keyword}
				cimDatatypes[e.Id] = &e
			} else if extractStringOrResource(v["cims:stereotype"]) == "Primitive" {
				e := processPrimitives(v)
				e.Origins = []string{cimOntology.Keyword}
				cimPrimitives[e.Id] = &e
			} else {
				e := processClass(v)
				e.Origins = []string{cimOntology.Keyword}
				cimTypes[e.Id] = &e
			}
		} else if strings.Contains(objType, "http://www.w3.org/1999/02/22-rdf-syntax-ns#Property") { // NOSONAR
			if cimAttribute, err := processProperty(v); err == nil {
				cimAttribute.Origins = []string{cimOntology.Keyword}
				cimAttributes = append(cimAttributes, &cimAttribute)
			}
		} else if strings.Contains(objType, "http://iec.ch/TC57/1999/rdf-schema-extensions-19990926#ClassCategory") { // NOSONAR
			// already processed
		} else if strings.Contains(objType, "http://www.w3.org/2002/07/owl#Ontology") { // NOSONAR
			// already processed
		} else {
			cimEnumValue := processEnumValue(v)
			cimEnumValues = append(cimEnumValues, &cimEnumValue)
		}
	}

	assignAttributesToTypes(cimTypes, cimAttributes)
	assignEnumValuesToEnums(cimEnums, cimEnumValues)
	assignAttributesToCIMDataTypes(cimDatatypes, cimAttributes)

	return cimTypes, cimEnums, cimOntology, namespaces, cimDatatypes, cimPrimitives
}

// processNamespaces collects all namespaces declared in the specification
func processNamespaces(rdfMap map[string]interface{}) map[string]string {
	namespaces := make(map[string]string)
	// iterate over rdfMap and process each element that is @xml or @xmlns
	for k, v := range rdfMap {
		if strings.HasPrefix(k, "@xmlns:") {
			// add # at the end of the namespace URI if not present
			ns := v.(string)
			if !strings.HasSuffix(ns, "#") {
				ns += "#"
			}
			namespaces[strings.TrimPrefix(k, "@xmlns:")] = ns
		}
		if strings.HasPrefix(k, "@xml:") {
			// add # at the end of the namespace URI if not present
			ns := v.(string)
			if !strings.HasSuffix(ns, "#") {
				ns += "#"
			}
			namespaces[strings.TrimPrefix(k, "@xml:")] = ns
		}
	}
	return namespaces
}

// processOntologyV2V3 processes infos for different cgmes versions and returns a CIMOntology struct.
func processOntologyV2V3(descriptions []map[string]interface{}) CIMOntology {
	profile := ""
	for _, v := range descriptions {
		objType := extractResource(v, "rdf:type")
		if strings.Contains(objType, "http://www.w3.org/2002/07/owl#Ontology") { // NOSONAR
			// cgmes_3.0.0 has a real ontology
			return processOntology(v)
		} else if strings.Contains(objType, "http://iec.ch/TC57/1999/rdf-schema-extensions-19990926#ClassCategory") { // NOSONAR
			// cgmes_2.4.15 has profile infos spread over several description entries
			pack := extractURIEnd(extractValue(v, "@rdf:about"))
			if strings.HasPrefix(pack, "Package_") && strings.HasSuffix(pack, "Profile") {
				profile = strings.TrimSuffix(strings.TrimPrefix(pack, "Package_"), "Profile")
			}
		}
	}

	// Search profile infos for cgmes_2.4.15
	uris := make([]string, 0)
	shortName := ""
	for _, v := range descriptions {
		objType := extractResource(v, "rdf:type")
		if strings.Contains(objType, "http://www.w3.org/1999/02/22-rdf-syntax-ns#Property") && // NOSONAR
			extractStringOrResource(v["cims:stereotype"]) == "http://iec.ch/TC57/NonStandard/UML#attribute" { // NOSONAR
			about := extractValue(v, "@rdf:about")
			uriPath := extractURIPath(about)
			if (uriPath == "" || uriPath == "http://entsoe.eu/CIM/SchemaExtension/3/1") && // NOSONAR
				strings.HasPrefix(extractURIEnd(about), profile) {
				suffix := strings.TrimPrefix(extractURIEnd(about), profile)
				if suffix == "Version.shortName" {
					shortName = extractText(v, "cims:isFixed")
				} else if strings.HasPrefix(suffix, "Version.entsoeURI") {
					uris = append(uris, extractText(v, "cims:isFixed"))
				}
			}
		}
	}
	return CIMOntology{
		Name:    profile,
		Keyword: shortName,
		Uris:    uris,
	}
}

// processClass processes a map representing a CIM class and returns a CIMType struct.
func processClass(classMap map[string]interface{}) CIMType {
	id := extractURIEnd(extractValue(classMap, "@rdf:about"))
	label := extractText(classMap, "rdfs:label")
	if id != label {
		fmt.Printf("Warning: CIMType Id '%s' and Label '%s' do not match\n", id, label)
	}
	return CIMType{
		Id:            id, // same as Label
		SuperType:     extractURIEnd(extractResource(classMap, "rdfs:subClassOf")),
		Comment:       cleanText(extractText(classMap, "rdfs:comment")),
		Namespace:     extractURIPath(extractValue(classMap, "@rdf:about")),
		CIMStereotype: extractURIEnd(extractStringOrResource(classMap["cims:stereotype"])),
		RDFType:       extractURIEnd(extractResource(classMap, "rdf:type")),
		CIMCategories: []string{extractURIEnd(extractResource(classMap, "cims:belongsToCategory"))},
		Attributes:    make([]*CIMAttribute, 0),
	}
}

// processPrimitives processes a map representing a CIM class and returns a CIMPrimitive struct.
func processPrimitives(classMap map[string]interface{}) CIMPrimitive {
	id := extractURIEnd(extractValue(classMap, "@rdf:about"))
	label := extractText(classMap, "rdfs:label")
	if id != label {
		fmt.Printf("Warning: CIMPrimitive Id '%s' and Label '%s' do not match\n", id, label)
	}
	return CIMPrimitive{
		Id:            id, // same as Label
		Comment:       cleanText(extractText(classMap, "rdfs:comment")),
		Namespace:     extractURIPath(extractValue(classMap, "@rdf:about")),
		CIMStereotype: extractURIEnd(extractStringOrResource(classMap["cims:stereotype"])),
		RDFType:       extractURIEnd(extractResource(classMap, "rdf:type")),
	}
}

// processCIMDatatypes processes a map representing a CIM class and returns a CIMDatatypes struct.
func processCIMDatatypes(classMap map[string]interface{}) CIMDatatype {
	id := extractURIEnd(extractValue(classMap, "@rdf:about"))
	label := extractText(classMap, "rdfs:label")
	if id != label {
		fmt.Printf("Warning: CIMDatatype Id '%s' and Label '%s' do not match\n", id, label)
	}
	return CIMDatatype{
		Id:            id, // same as Label
		Comment:       cleanText(extractText(classMap, "rdfs:comment")),
		Namespace:     extractURIPath(extractValue(classMap, "@rdf:about")),
		CIMStereotype: extractURIEnd(extractStringOrResource(classMap["cims:stereotype"])),
		RDFType:       extractURIEnd(extractResource(classMap, "rdf:type")),
		CIMCategory:   extractURIEnd(extractResource(classMap, "cims:belongsToCategory")),
	}
}

// processProperty processes a map representing a CIM property and returns a CIMAttribute struct or an error.
func processProperty(classMap map[string]interface{}) (CIMAttribute, error) {
	about := extractValue(classMap, "@rdf:about")
	if !strings.Contains(about, "#") {
		return CIMAttribute{}, fmt.Errorf("Attribute without namespace: %s", about)
	}
	associationUsed := strings.ToLower(extractStringOrResource(classMap["cims:AssociationUsed"]))
	return CIMAttribute{
		Id:                 extractURIEnd(about),
		Namespace:          extractURIPath(about),
		Label:              extractText(classMap, "rdfs:label"),
		Comment:            cleanText(extractText(classMap, "rdfs:comment")),
		CIMStereotype:      extractURIEnd(extractStringOrResource(classMap["cims:stereotype"])),
		RDFDomain:          extractURIEnd(extractResource(classMap, "rdfs:domain")),
		CIMDataType:        extractURIEnd(extractResource(classMap, "cims:dataType")),
		RDFRange:           extractURIEnd(extractResource(classMap, "rdfs:range")),
		RDFType:            extractURIEnd(extractResource(classMap, "rdf:type")),
		CIMAssociationUsed: associationUsed,
		IsAssociationUsed:  isAssociationUsed(associationUsed),
		CIMInverseRole:     extractURIEnd(extractResource(classMap, "cims:inverseRoleName")),
		CIMMultiplicity:    extractResource(classMap, "cims:multiplicity"),
		IsList:             isListAttribute(extractResource(classMap, "cims:multiplicity")),
		CIMIsFixed:         extractText(classMap, "cims:isFixed"),
	}, nil
}

func isListAttribute(multiplicity string) bool {
	return multiplicity == "http://iec.ch/TC57/1999/rdf-schema-extensions-19990926#M:0..n" || // NOSONAR
		multiplicity == "http://iec.ch/TC57/1999/rdf-schema-extensions-19990926#M:1..n" || // NOSONAR
		multiplicity == "http://iec.ch/TC57/1999/rdf-schema-extensions-19990926#M:2..n" || // NOSONAR
		multiplicity == "http://iec.ch/TC57/1999/rdf-schema-extensions-19990926#M:0..2" // NOSONAR
}

func isAssociationUsed(associationUsed string) bool {
	return associationUsed == "yes" || associationUsed == ""
}

func cleanText(htmlString string) string {
	plainText, err := stripTagsManual(htmlString)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return ""
	}

	// Replace special characters
	// We might want to enable some of these replacements in the future
	//plainText = strings.ReplaceAll(plainText, "’", "'")
	//plainText = strings.ReplaceAll(plainText, "“", "'")
	//plainText = strings.ReplaceAll(plainText, "”", "'")
	plainText = strings.ReplaceAll(plainText, "\"", "'")
	plainText = strings.ReplaceAll(plainText, "–", "-")

	// Remove line breaks and extra spaces
	plainText = strings.ReplaceAll(plainText, "\n", " ")
	plainText = strings.ReplaceAll(plainText, "\r", " ")
	plainText = strings.Join(strings.Fields(plainText), " ")

	// Clean up leading/trailing whitespace and normalize spacing
	return strings.TrimSpace(plainText)
}

// stripTagsManual parses HTML from a string and extracts only the plain text content.
func stripTagsManual(htmlInput string) (string, error) {
	// Use strings.NewReader to create an io.Reader from the input string
	doc, err := html.Parse(strings.NewReader(htmlInput))
	if err != nil {
		return "", fmt.Errorf("failed to parse HTML: %w", err)
	}

	var builder strings.Builder
	// Call the recursive function to traverse the nodes and extract text
	traverseAndExtractText(doc, &builder)

	return builder.String(), nil
}

// traverseAndExtractText recursively walks the HTML node tree and appends text nodes to a strings.Builder.
func traverseAndExtractText(n *html.Node, builder *strings.Builder) {
	// If the node is a TextNode, append its data to the builder
	if n.Type == html.TextNode {
		builder.WriteString(n.Data)
	}

	// Recurse through all child nodes
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		traverseAndExtractText(c, builder)
	}
}

// processEnum processes a map representing a CIM enumeration and returns a CIMEnum struct.
func processEnum(classMap map[string]interface{}) CIMEnum {
	id := extractURIEnd(extractValue(classMap, "@rdf:about"))
	label := extractText(classMap, "rdfs:label")
	if id != label {
		fmt.Printf("Warning: CIMEnum Id '%s' and Label '%s' do not match\n", id, label)
	}
	return CIMEnum{
		Id:            id,
		Comment:       cleanText(extractText(classMap, "rdfs:comment")),
		Namespace:     extractURIPath(extractValue(classMap, "@rdf:about")),
		CIMStereotype: extractURIEnd(extractStringOrResource(classMap["cims:stereotype"])),
		RDFType:       extractURIEnd(extractResource(classMap, "rdf:type")),
	}
}

// processEnumValue processes a map representing a CIM enumeration value and returns a CIMEnumValue struct.
func processEnumValue(classMap map[string]interface{}) CIMEnumValue {
	return CIMEnumValue{
		Id:            extractURIEnd(extractValue(classMap, "@rdf:about")),
		Label:         extractText(classMap, "rdfs:label"),
		Comment:       cleanText(extractText(classMap, "rdfs:comment")),
		CIMStereotype: extractURIEnd(extractStringOrResource(classMap["cims:stereotype"])),
		RDFType:       extractURIEnd(extractResource(classMap, "rdf:type")),
	}
}

// processOntology processes a map representing a CIM ontology and returns a CIMOntology struct.
func processOntology(classMap map[string]interface{}) CIMOntology {
	namespace := extractURIPath(extractValue(classMap, "@rdf:about"))
	name := strings.TrimSuffix(namespace, "-EU")
	if idx := strings.LastIndex(name, "/"); idx != -1 {
		name = name[idx+1:]
	}
	owlVersionIRI := extractResource(classMap, "owl:versionIRI")
	return CIMOntology{
		Id:             extractURIEnd(extractValue(classMap, "@rdf:about")),
		Namespace:      namespace,
		RDFType:        extractURIEnd(extractResource(classMap, "rdf:type")),
		OWLVersionIRI:  owlVersionIRI,
		OWLVersionInfo: extractText(classMap, "owl:versionInfo"),
		Keyword:        extractValue(classMap, "dcat:keyword"),
		Name:           name,
		Uris:           []string{owlVersionIRI},
	}
}

// assignAttributesToTypes assigns attributes to their corresponding CIM types based on RDFDomain.
func assignAttributesToTypes(cimTypes map[string]*CIMType, attributes []*CIMAttribute) {
	for _, attr := range attributes {
		if v, ok := cimTypes[attr.RDFDomain]; ok {
			attr.CIMCategories = v.CIMCategories
			v.Attributes = append(v.Attributes, attr)
		}
	}
}

func assignAttributesToCIMDataTypes(t map[string]*CIMDatatype, attributes []*CIMAttribute) {
	for _, attr := range attributes {
		if v, ok := t[attr.RDFDomain]; ok {
			v.Attributes = append(v.Attributes, attr)
		}
	}
}

// assignEnumValuesToEnums assigns enum values to their corresponding CIM enums based on RDFType.
func assignEnumValuesToEnums(cimEnums map[string]*CIMEnum, cimEnumValues []*CIMEnumValue) {
	for _, val := range cimEnumValues {
		if enum, ok := cimEnums[val.RDFType]; ok {
			enum.Values = append(enum.Values, val)
		}
	}
}

// mergeNamespaces merges two maps of namespaces.
// If two rdf files contain the same namespace key with different urls the second url is saved with key ns0, ns1, etc.
func mergeNamespaces(namespacesMerged, namespaces map[string]string) map[string]string {
	for k, v := range namespaces {
		if _, ok := namespacesMerged[k]; !ok {
			namespacesMerged[k] = v
		} else if namespacesMerged[k] != v {
			for idx := 0; ; idx++ {
				ns := fmt.Sprintf("ns%d", idx)
				if _, ok := namespacesMerged[ns]; !ok {
					namespacesMerged[ns] = v
					break
				} else if namespacesMerged[ns] == v {
					break
				}
			}
		}
	}
	return namespacesMerged
}

// mergeCimTypes merges two maps of CIM types, combining attributes and origins for types with the same Id.
func mergeCimTypes(typesMerged, types map[string]*CIMType) map[string]*CIMType {
	for k := range types {
		if v, ok := typesMerged[k]; ok {
			if v.SuperType == "" {
				v.SuperType = types[k].SuperType
			}

			if types[k].CIMStereotype != "" &&
				slices.Contains([]string{"", "abstract", "Description"}, v.CIMStereotype) {
				v.CIMStereotype = types[k].CIMStereotype
			}

			for _, cat := range types[k].CIMCategories {
				if !slices.Contains(v.CIMCategories, cat) {
					v.CIMCategories = append(v.CIMCategories, cat)
				}
			}

			origin := types[k].Origins[0]
			if origin != "" && !slices.Contains(v.Origins, origin) {
				v.Origins = append(v.Origins, origin)
			}

			for _, attr := range types[k].Attributes {
				if existingAttrIndex := FindCIMAttributeById(v.Attributes, attr.Id); existingAttrIndex != -1 {
					// If the attribute already exists, we can merge the attributes
					existingAttr := v.Attributes[existingAttrIndex]
					origin = attr.Origins[0]
					if origin != "" && !slices.Contains(existingAttr.Origins, origin) {
						existingAttr.Origins = append(existingAttr.Origins, origin)
					}
					for _, cat := range attr.CIMCategories {
						if !slices.Contains(existingAttr.CIMCategories, cat) {
							existingAttr.CIMCategories = append(existingAttr.CIMCategories, cat)
						}
					}
				} else {
					v.Attributes = append(v.Attributes, attr)
				}
			}
		} else {
			typesMerged[k] = types[k]
		}
	}
	return typesMerged
}

// FindCIMAttributeById searches for a CIMAttribute with the given Id in a slice.
func FindCIMAttributeById(attrs []*CIMAttribute, id string) int {
	for i, attr := range attrs {
		if attr.Id == id {
			return i
		}
	}
	return -1
}

// mergeCimEnums merges two maps of CIM enums, combining values and origins for enums with the same Id.
func mergeCimEnums(enumsMerged, enums map[string]*CIMEnum) map[string]*CIMEnum {
	for k := range enums {
		if v, ok := enumsMerged[k]; ok {
			if enumsMerged[k].CIMStereotype == "" {
				v.CIMStereotype = enums[k].CIMStereotype
			}

			origin := enums[k].Origins[0]
			if origin != "" && !slices.Contains(v.Origins, origin) {
				v.Origins = append(v.Origins, origin)
			}

			for _, val := range enums[k].Values {
				if FindCIMEnumValueById(v.Values, val.Id) == -1 {
					v.Values = append(v.Values, val)
				}
			}
		} else {
			enumsMerged[k] = enums[k]
		}
	}
	return enumsMerged
}

// FindCIMEnumValueById searches for a CIMEnumValue with the given Id in a slice.
func FindCIMEnumValueById(vals []*CIMEnumValue, id string) int {
	for i, val := range vals {
		if val.Id == id {
			return i
		}
	}
	return -1
}

func mergeCIMDatatypes(typesMerged, types map[string]*CIMDatatype) map[string]*CIMDatatype {
	for k := range types {
		if v, ok := typesMerged[k]; ok {
			if typesMerged[k].CIMStereotype == "" {
				v.CIMStereotype = types[k].CIMStereotype
			}

			origin := types[k].Origins[0]
			if origin != "" && !slices.Contains(v.Origins, origin) {
				v.Origins = append(v.Origins, origin)
			}

			for _, attr := range types[k].Attributes {
				if existingAttrIndex := FindCIMAttributeById(v.Attributes, attr.Id); existingAttrIndex != -1 {
					// If the attribute already exists, we can merge the attributes
					existingAttr := v.Attributes[existingAttrIndex]
					origin = attr.Origins[0]
					if origin != "" && !slices.Contains(existingAttr.Origins, origin) {
						existingAttr.Origins = append(existingAttr.Origins, origin)
					}
				} else {
					v.Attributes = append(v.Attributes, attr)
				}
			}
		} else {
			typesMerged[k] = types[k]
		}
	}
	return typesMerged
}

func mergePrimitives(typesMerged, types map[string]*CIMPrimitive) map[string]*CIMPrimitive {
	for k := range types {
		if v, ok := typesMerged[k]; ok {
			if typesMerged[k].CIMStereotype == "" {
				v.CIMStereotype = types[k].CIMStereotype
			}

			origin := types[k].Origins[0]
			if origin != "" && !slices.Contains(v.Origins, origin) {
				v.Origins = append(v.Origins, origin)
			}
		} else {
			typesMerged[k] = types[k]
		}
	}
	return typesMerged
}

// extractResource extracts the resource URI from a map object using the specified key.
// It returns an empty string if the key does not exist or the value is not a map.
func extractResource(obj map[string]interface{}, key string) string {
	if v, ok := obj[key]; ok {
		if l, ok := v.([]map[string]interface{}); ok && len(l) > 0 {
			v = l[0]
		}
		if m, ok := v.(map[string]interface{}); ok {
			return m["@rdf:resource"].(string)
		}
	}
	return ""
}

// extractStringOrResource extracts a string value or a resource URI from an interface{}.
// It handles cases where the input is a string, a slice of strings, a map with a resource, or a slice of maps.
// It returns an empty string if no valid value is found.
func extractStringOrResource(obj interface{}) string {
	switch item := obj.(type) {
	case string:
		return item
	case []string:
		if len(item) > 0 {
			return item[0]
		}
	case map[string]interface{}:
		return item["@rdf:resource"].(string)
	case []interface{}:
		for _, m := range item {
			if m, ok := m.(map[string]interface{}); ok {
				return m["@rdf:resource"].(string)
			}
		}
		for _, m := range item {
			if s, ok := m.(string); ok {
				return s
			}
		}
	}
	return ""
}

// extractText extracts the text value from a map object using the specified key.
// It handles lists of map entries like "_", and map entries like "_", and "@rdfs:Literal".
func extractText(obj map[string]interface{}, key string) string {
	if v, ok := obj[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
		if l, ok := v.([]string); ok {
			if len(l) > 0 {
				return l[0]
			}
		}
		if l, ok := v.([]map[string]interface{}); ok && len(l) > 0 {
			v = l[0]
		}
		if m, ok := v.(map[string]interface{}); ok {
			if t := extractValue(m, "_"); t != "" {
				return t
			}
			if t := extractValue(m, "@rdfs:Literal"); t != "" {
				return t
			}
		}
	}
	return ""
}

// extractValue extracts a string value from a map object using the specified key.
// It returns an empty string if the key does not exist.
func extractValue(obj map[string]interface{}, key string) string {
	if t, ok := obj[key]; ok {
		return t.(string)
	}
	return ""
}

// extractURIEnd extracts the fragment identifier from a URI (the part after the '#').
// It returns the complete string if there is no '#'.
func extractURIEnd(uri string) string {
	l := strings.Split(uri, "#")
	return l[len(l)-1]
}

// extractURIPath extracts the path part of a URI (the part before the '#').
// It returns an empty string if there is no '#'.
func extractURIPath(uri string) string {
	l := strings.Split(uri, "#")
	if len(l) > 1 {
		return l[0]
	}
	return ""
}
