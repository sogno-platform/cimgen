// SPDX-FileCopyrightText: 2025 SOGNO
//
// SPDX-License-Identifier: Apache-2.0

package cimgen

import (
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strings"
)

// postprocess performs various post-processing steps on the CIMSpecification.
func (cimSpec *CIMSpecification) postprocess() {
	cimSpec.determineDataTypes()
	cimSpec.checkDataTypes()
	cimSpec.checkInverseRoles()
	cimSpec.addOriginsOfAttributes()
	cimSpec.setProfilePriorities()

	//cimSpec.fixMissingMRIDs()
	// This needs to be handled only for golang code generation
	//cimSpec.renameIdentifiedObjectAttributes()
	cimSpec.reorderOrigins()
	cimSpec.setMainOrigin()

	cimSpec.setHasInverseRole()
	cimSpec.setHasClassAttributes()
	cimSpec.setIsFixedAttributes()
	cimSpec.setMissingNamespaces()
	cimSpec.sortAttributes()
	cimSpec.setIsInverseRoleAttributeList()
	cimSpec.setVariableName()
	cimSpec.setCapitalizedVariableName()
	cimSpec.removeCircularDependencies()
	cimSpec.setSuperTypesOfSuperTypes()
	cimSpec.setSubTypesOfSubTypes()
	cimSpec.setTableName()
	cimSpec.setColumnName()
}

// removeCircularDependencies removes circular dependencies in the CIM specification
// by using ID references for attributes that cause circular dependencies.
// It iterates over all CIMTypes and their attributes, and if an attribute's data
// type cannot be mapped to a primitive type, it marks the attribute to use an ID reference
// instead of a direct reference to the CIMType. This helps to break circular dependencies
// and allows for successful code generation.
func (cimSpec *CIMSpecification) removeCircularDependencies() {
	for _, t := range cimSpec.Types {
		for _, attr := range t.Attributes {
			if !attr.IsPrimitive && !attr.IsEnumValue && !attr.IsCIMDatatype {
				attr.UseIDReference = true
			}
		}
	}
}

// determineDataTypes determines the data types of attributes and marks them as primitive if applicable.
func (cimSpec *CIMSpecification) determineDataTypes() {
	// first, set PrimitiveType for CIMDatatypes
	for _, t := range cimSpec.CIMDatatypes {
		if t.CIMStereotype == "Compound" {
			// Compound CIMDatatypes cannot be mapped to a single primitive type
			continue
		}
		for _, attr := range t.Attributes {
			if attr.Label == "value" {
				if attr.CIMDataType == DataTypeDecimal {
					t.PrimitiveType = DataTypeFloat
				} else {
					t.PrimitiveType = attr.CIMDataType
				}
				attr.DataType = attr.CIMDataType
			} else if isEnumType(attr.RDFRange, cimSpec) {
				attr.IsEnumValue = true
				attr.DataType = attr.RDFRange
			} else {
				attr.DataType = attr.RDFRange
			}
		}
	}

	// then, determine attribute data types
	for _, t := range cimSpec.Types {
		for _, attr := range t.Attributes {
			if isPrimitiveType(attr.CIMDataType, cimSpec) {
				attr.IsPrimitive = true
				if attr.CIMDataType == DataTypeDecimal {
					attr.DataType = DataTypeFloat
				} else {
					attr.DataType = attr.CIMDataType
				}
				attr.IsList = false // TODO list of primitives currently not supported
			} else if attr.CIMStereotype == "CIMDatatype" || isCIMDatatype(attr.CIMDataType, cimSpec) {
				attr.IsCIMDatatype = true
				attr.DataType = cimSpec.CIMDatatypes[attr.CIMDataType].PrimitiveType
			} else if isEnumType(attr.RDFRange, cimSpec) {
				attr.IsEnumValue = true
				attr.DataType = attr.RDFRange
			} else if !attr.IsList && (attr.CIMDataType == DataTypeObject || attr.CIMDataType == "") {
				attr.IsClass = true
				attr.DataType = attr.RDFRange
			} else if !attr.IsList && (attr.CIMDataType != "") {
				// For Compound type attributes TODO check if this is correct
				attr.IsClass = true
				attr.DataType = attr.CIMDataType
			} else {
				attr.DataType = attr.RDFRange
			}
		}
	}

	// finally, set DataType for PrimitiveTypes
	for _, t := range cimSpec.PrimitiveTypes {
		switch t.Id {
		case DataTypeString:
			t.DataType = DataTypeString
		case DataTypeInteger:
			t.DataType = DataTypeInteger
		case DataTypeBoolean:
			t.DataType = DataTypeBoolean
		case DataTypeFloat:
			t.DataType = DataTypeFloat
		case DataTypeDecimal:
			t.DataType = DataTypeFloat
		default:
			t.DataType = DataTypeString
		}
	}

	// collect PrimitiveTypes and CIMDatatypes from attributes only once
	// and assign this to the PrimitiveTypes and CIMDatatypes slices
	for _, t := range cimSpec.Types {
		primitiveTypeSet := make(map[string]struct{})
		CIMDatatypeSet := make(map[string]struct{})
		enumTypeSet := make(map[string]struct{})
		for _, attr := range t.Attributes {
			if attr.IsPrimitive {
				primitiveTypeSet[attr.DataType] = struct{}{}
			} else if attr.IsCIMDatatype {
				CIMDatatypeSet[attr.CIMDataType] = struct{}{}
			} else if attr.IsEnumValue {
				enumTypeSet[attr.RDFRange] = struct{}{}
			}
		}
		t.PrimitiveTypes = make([]string, 0, len(primitiveTypeSet))
		for pt := range primitiveTypeSet {
			t.PrimitiveTypes = append(t.PrimitiveTypes, pt)
		}
		sort.Strings(t.PrimitiveTypes)

		t.CIMDatatypes = make([]string, 0, len(CIMDatatypeSet))
		for dt := range CIMDatatypeSet {
			t.CIMDatatypes = append(t.CIMDatatypes, dt)
		}
		sort.Strings(t.CIMDatatypes)
		t.EnumTypes = make([]string, 0, len(enumTypeSet))
		for et := range enumTypeSet {
			t.EnumTypes = append(t.EnumTypes, et)
		}
		sort.Strings(t.EnumTypes)
	}
}

// checkDataTypes filters out attributes with not existing datatype.
func (cimSpec *CIMSpecification) checkDataTypes() {
	for _, t := range cimSpec.Types {
		t.Attributes = slices.DeleteFunc(t.Attributes, func(attr *CIMAttribute) bool {
			if attr.IsClass || attr.IsList {
				if _, ok := cimSpec.Types[attr.DataType]; !ok {
					slog.Error("Class as type of attribute not found", "class", attr.DataType, "attribute", attr.Id)
					return true // delete attribute because of not existing datatype
				}
			}
			return false
		})
	}
}

// checkInverseRoles filters out attributes with invalid inverse roles.
func (cimSpec *CIMSpecification) checkInverseRoles() {
	for {
		deleted := false
		for _, t := range cimSpec.Types {
			origLen := len(t.Attributes)
			t.Attributes = slices.DeleteFunc(t.Attributes, func(attr *CIMAttribute) bool {
				return !cimSpec.checkInverseInverseRole(attr)
			})
			if len(t.Attributes) < origLen {
				deleted = true
			}
		}
		if !deleted {
			break
		}
	}
}

// checkInverseInverseRole checks if the inverse role of an attribute and its reciprocal inverse role are valid.
func (cimSpec *CIMSpecification) checkInverseInverseRole(attr *CIMAttribute) bool {
	if attr.CIMInverseRole == "" {
		return true
	}
	parts := strings.Split(attr.CIMInverseRole, ".")
	if len(parts) != 2 {
		slog.Error("CIMInverseRole for attribute invalid", "inverseRole", attr.CIMInverseRole, "attribute", attr.Id)
		return false
	}
	inverseClass := parts[0]
	inverseLabel := parts[1]

	targetType, ok := cimSpec.Types[inverseClass]
	if !ok {
		slog.Error("Class for inverse role not found", "class", inverseClass, "inverseRole", attr.CIMInverseRole)
		return false
	}

	for _, inverseAttr := range targetType.Attributes {
		if inverseAttr.Label == inverseLabel {
			if inverseAttr.CIMInverseRole != attr.Id {
				slog.Error("Wrong inverse role of inverse role",
					"attribute", attr.Id, "inverseRole", inverseAttr.CIMInverseRole)
				return false
			}
			if inverseAttr.DataType != strings.Split(attr.Id, ".")[0] {
				slog.Error("Wrong type of inverse role of inverse role",
					"dataType", inverseAttr.DataType, "attribute", attr.Id)
				return false
			}
			return true
		}
	}
	slog.Error("Attribute in class not found for inverse role",
		"attribute", inverseLabel, "class", inverseClass, "inverseRole", attr.CIMInverseRole)
	return false
}

// isPrimitiveType checks if the given type string is a known primitive type.
func isPrimitiveType(typeStr string, cimSpec *CIMSpecification) bool {
	if _, ok := cimSpec.PrimitiveTypes[typeStr]; ok {
		return true
	}
	return false
}

// isCIMDatatype checks if the given type string is a known CIM data type.
func isCIMDatatype(typeStr string, cimSpec *CIMSpecification) bool {
	if _, ok := cimSpec.CIMDatatypes[typeStr]; ok {
		return true
	}
	return false
}

// isEnumType checks if the given type string is a known enumeration type.
func isEnumType(typeStr string, cimSpec *CIMSpecification) bool {
	if _, ok := cimSpec.Enums[typeStr]; ok {
		return true
	}
	return false
}

// addOriginsOfAttributes adds the origins of attributes to their parent CIMType's Origins field.
func (cimSpec *CIMSpecification) addOriginsOfAttributes() {
	for _, t := range cimSpec.Types {
		originSet := make(map[string]struct{})
		// add origins of CIMType first
		for _, origin := range t.Origins {
			originSet[origin] = struct{}{}
		}
		// add origins of attributes
		for _, attr := range t.Attributes {
			for _, origin := range attr.Origins {
				originSet[origin] = struct{}{}
			}
		}
		// convert set to slice
		t.Origins = make([]string, 0, len(originSet))
		for origin := range originSet {
			t.Origins = append(t.Origins, origin)
		}
	}
}

// sortOrigins sorts a slice of ontology keywords based on ontology priority.
func (cimSpec *CIMSpecification) sortOrigins(origins []string) {
	sort.Slice(origins, func(i, j int) bool {
		var priorityI, priorityJ int
		if ont, ok := cimSpec.Ontologies[origins[i]]; ok && ont != nil {
			priorityI = ont.Priority
		}
		if ont, ok := cimSpec.Ontologies[origins[j]]; ok && ont != nil {
			priorityJ = ont.Priority
		}
		return priorityI < priorityJ
	})
}

// reorderOrigins reorders the Origins field of CIMTypes, CIMDatatypes, and CIMPrimitives
// based on the priority of the ontologies, as well as the Origins field of their attributes.
func (cimSpec *CIMSpecification) reorderOrigins() {
	for _, t := range cimSpec.Types {
		cimSpec.sortOrigins(t.Origins)
		// reorder the Origins field of each attribute
		for _, attr := range t.Attributes {
			cimSpec.sortOrigins(attr.Origins)
		}
	}
	for _, et := range cimSpec.Enums {
		cimSpec.sortOrigins(et.Origins)
	}
	for _, dt := range cimSpec.CIMDatatypes {
		cimSpec.sortOrigins(dt.Origins)
		for _, attr := range dt.Attributes {
			cimSpec.sortOrigins(attr.Origins)
		}
	}
	for _, pt := range cimSpec.PrimitiveTypes {
		cimSpec.sortOrigins(pt.Origins)
	}
}

// setMainOrigin selects the main origin for each CIMType based on the Origins field of the attributes.
// The origin that appears most frequently in the Origins field of the attributes is selected as the main origin.
// If there is a tie, the first origin in the list is selected.
// Only the attributes are considered that have more than one entry in the Origins field.
// If "EQ" is among the most frequent origins, it is selected as the main origin.
// Otherwise, the first origin in alphabetical order is selected.
// This function updates the MainOrigin field of each CIMType accordingly.
func (cimSpec *CIMSpecification) setMainOrigin() {
	for _, t := range cimSpec.Types {

		originCount := make(map[string]int)
		tmpType := t
		id := t.Id
		for id != "" {
			for _, attr := range tmpType.Attributes {
				if len(attr.Origins) > 1 {
					for _, origin := range attr.Origins {
						if contains(t.Origins, origin) {
							originCount[origin]++
						}

					}
				}
			}
			// Move to the super type to check its attributes
			if tmpType.SuperType != "" {
				if superType, ok := cimSpec.Types[tmpType.SuperType]; ok {
					tmpType = superType
					id = tmpType.Id
				} else {
					break
				}
			} else {
				break
			}
		}

		filteredOrigins := make([]string, 0, len(t.Origins))
		if len(originCount) > 0 {
			maxCount := 0
			for _, count := range originCount {
				if count > maxCount {
					maxCount = count
				}
			}

			for origin, count := range originCount {
				if count == maxCount {
					filteredOrigins = append(filteredOrigins, origin)
				}
			}
		} else {
			filteredOrigins = t.Origins
		}

		if contains(filteredOrigins, "EQ") {
			t.MainOrigin = "EQ"
		} else {
			sort.Strings(filteredOrigins)
			t.MainOrigin = filteredOrigins[0]
		}
	}
}

// contains checks if a string slice contains a specific string.
func contains(slice []string, str string) bool {
	for _, v := range slice {
		if v == str {
			return true
		}
	}
	return false
}

// sortAttributes sorts the attributes of each CIMType and CIMDatatype by their Id.
func (cimSpec *CIMSpecification) sortAttributes() {
	for _, t := range cimSpec.Types {
		sort.Slice(t.Attributes, func(i, j int) bool {
			return t.Attributes[i].Id < t.Attributes[j].Id
		})
	}
	for _, t := range cimSpec.CIMDatatypes {
		sort.Slice(t.Attributes, func(i, j int) bool {
			return t.Attributes[i].Id < t.Attributes[j].Id
		})
	}
}

// setHasInverseRole iterates over all CIMTypes and attributes
// and sets the HasInverseRole flag if the InverseRole field is not empty.
// It also extracts the InverseRoleAttribute from the InverseRole field.
func (cimSpec *CIMSpecification) setHasInverseRole() {
	for _, t := range cimSpec.Types {
		for _, attr := range t.Attributes {
			if attr.CIMInverseRole != "" {
				attr.HasInverseRole = true
				parts := strings.Split(attr.CIMInverseRole, ".")
				if len(parts) == 2 {
					attr.InverseRoleAttribute = capitalizedVariableName(parts[1])
				}
			}
		}
	}
}

// setHasClassAttributes sets the IsClass flag for attributes based on their CIMDataType.
func (cimSpec *CIMSpecification) setHasClassAttributes() {
	for _, t := range cimSpec.Types {
		for _, attr := range t.Attributes {
			if attr.IsClass && !attr.IsList {
				t.HasClassAttributes = true
			}
		}
	}
}

// setIsFixedAttributes sets the IsFixed flag for attributes based on the CIMIsFixed field.
func (cimSpec *CIMSpecification) setIsFixedAttributes() {
	for _, t := range cimSpec.CIMDatatypes {
		for _, attr := range t.Attributes {
			if attr.CIMIsFixed != "" {
				attr.IsFixed = true
			}
		}
	}
}

// setMissingNamespaces fills in missing namespaces for types and their attributes and enums using the base URI.
// It stores the used namespaces in the ProfileNamespaces map, including "rdf", "md", and "cim" namespaces.
func (cimSpec *CIMSpecification) setMissingNamespaces() {

	usedNamespacesSet := make(map[string]bool)
	for _, t := range cimSpec.Types {
		t.Namespace = cimSpec.setMissingNamespace(t.Namespace)
		usedNamespacesSet[t.Namespace] = true
		for _, attr := range t.Attributes {
			attr.Namespace = cimSpec.setMissingNamespace(attr.Namespace)
			usedNamespacesSet[attr.Namespace] = true
		}
	}
	for _, e := range cimSpec.Enums {
		e.Namespace = cimSpec.setMissingNamespace(e.Namespace)
		usedNamespacesSet[e.Namespace] = true
	}
	sortedNamespaceUrls := make([]string, 0, len(usedNamespacesSet))
	for url := range usedNamespacesSet {
		sortedNamespaceUrls = append(sortedNamespaceUrls, url)
	}
	sort.Strings(sortedNamespaceUrls)

	// store namespaces in map where value and key are reversed
	revNamespaces := make(map[string]string)
	namespaceKeys := make([]string, 0, len(cimSpec.SpecificationNamespaces))
	for key := range cimSpec.SpecificationNamespaces {
		if key != "base" {
			namespaceKeys = append(namespaceKeys, key)
		}
	}
	sort.Strings(namespaceKeys)
	for _, key := range namespaceKeys {
		value := cimSpec.SpecificationNamespaces[key]
		if _, ok := revNamespaces[value]; !ok {
			revNamespaces[value] = key
		}
	}

	// If a namespace url is unknown it will be added with key ns0, ns1, etc.
	for _, url := range sortedNamespaceUrls {
		if _, ok := revNamespaces[url]; !ok {
			for idx := 0; ; idx++ {
				ns := fmt.Sprintf("ns%d", idx)
				if _, ok := cimSpec.SpecificationNamespaces[ns]; !ok {
					cimSpec.SpecificationNamespaces[ns] = url
					revNamespaces[url] = ns
					break
				} else if cimSpec.SpecificationNamespaces[ns] == url {
					break
				}
			}
		}
	}

	// fill UsedNamespaces map
	for ns, url := range cimSpec.SpecificationNamespaces {
		if ns == "rdf" || ns == "md" || ns == "cim" {
			cimSpec.ProfileNamespaces[ns] = url
		}
	}
	for _, url := range sortedNamespaceUrls {
		cimSpec.ProfileNamespaces[revNamespaces[url]] = url
	}
}

func (cimSpec *CIMSpecification) setMissingNamespace(namespace string) string {
	if !strings.HasSuffix(namespace, "#") {
		namespace += "#"
	}
	if namespace == "#" {
		namespace = cimSpec.SpecificationNamespaces["base"]
	}
	return namespace
}

func (cimSpec *CIMSpecification) setProfilePriorities() {
	if _, ok := cimSpec.Ontologies["EQ"]; ok {
		cimSpec.Ontologies["EQ"].Priority = 1
		cimSpec.OntologyList = append(cimSpec.OntologyList, cimSpec.Ontologies["EQ"])
	}

	// assign remaining ontologies priorities based on alphabetical order of their keywords
	keywords := make([]string, 0, len(cimSpec.Ontologies))
	for k := range cimSpec.Ontologies {
		if k != "EQ" {
			keywords = append(keywords, k)
		}
	}
	sort.Strings(keywords)
	priority := 2
	for _, k := range keywords {
		cimSpec.Ontologies[k].Priority = priority
		cimSpec.OntologyList = append(cimSpec.OntologyList, cimSpec.Ontologies[k])
		priority++
	}
}

// setIsInverseRoleAttributeList sets the IsInverseRoleAttributeList flag for attributes
// based on whether their inverse role attribute is a list.
func (cimSpec *CIMSpecification) setIsInverseRoleAttributeList() {
	for _, t := range cimSpec.Types {
		for _, attr := range t.Attributes {
			if cimSpec.isAttributeWithInverseList(attr) {
				attr.IsInverseRoleAttributeList = true
			}
		}
	}
}

// isAttributeWithInverseList checks if the given attribute has an inverse role that is a list.
func (cimSpec *CIMSpecification) isAttributeWithInverseList(a *CIMAttribute) bool {
	if a.CIMInverseRole != "" {
		parts := strings.Split(a.CIMInverseRole, ".")
		if len(parts) != 2 {
			slog.Warn("CIMInverseRole for attribute invalid", "inverseRole", a.CIMInverseRole, "attribute", a.Id)
			return false
		}
		inverseType := parts[0]
		inverseLabel := parts[1]

		if t, ok := cimSpec.Types[inverseType]; ok {
			for _, inverseAttr := range t.Attributes {
				if inverseAttr.Label == inverseLabel {
					if inverseAttr.IsList {
						return true
					}
				}
			}
		} else {
			slog.Warn("inverseType not found for CIMInverseRole",
				"inverseType", inverseType, "inverseRole", a.CIMInverseRole, "attribute", a.Id)
			return false
		}
	}
	return false
}

// setVariableName sets the name of the label used as variable name.
// Some label names are not allowed as name of a variable.
// Prevent collision of attribute and class name (e.g. AvailabilitySchedule in profile AvailabilitySchedule).
func (cimSpec *CIMSpecification) setVariableName() {
	for _, t := range cimSpec.Types {
		for _, attr := range t.Attributes {
			if attr.Label == "switch" || attr.Label == t.Id {
				attr.VariableName = attr.Label + "_"
			} else {
				attr.VariableName = attr.Label
			}
		}
	}
}

// setCapitalizedVariableName sets the name of the label used as variable name with upper case first character.
// Prevent collision of "Name" with "name" in IdentifiedObject, NameType, NamingAuthority.
// CapitalizedVariableName is used as name part of getter/setter in Java, and as exported Go identifier.
func (cimSpec *CIMSpecification) setCapitalizedVariableName() {
	for _, t := range cimSpec.Types {
		for _, attr := range t.Attributes {
			attr.CapitalizedVariableName = capitalizedVariableName(attr.Label)
		}
	}
}

func capitalizedVariableName(label string) string {
	if label == "Name" {
		label += "_"
	} else if len(label) > 0 {
		label = strings.ToUpper(label[:1]) + label[1:]
	}
	return label
}

// setTableName name of the database table for a class name.
// Some class names are not allowed as name of a database table.
func (cimSpec *CIMSpecification) setTableName() {
	for _, t := range cimSpec.Types {
		if t.Id == "Limit" || t.Id == "Resource" {
			t.TableName = t.Id + "_"
		} else {
			t.TableName = t.Id
		}
	}
}

// setColumnName sets the name of the database column for a label.
// Some label names are not allowed as name of a database column.
func (cimSpec *CIMSpecification) setColumnName() {
	for _, t := range cimSpec.Types {
		for _, attr := range t.Attributes {
			if attr.Label == "mode" || attr.Label == "number" || attr.Label == "order" || attr.Label == "value" {
				attr.ColumnName = attr.Label + "_"
			} else {
				attr.ColumnName = attr.Label
			}
		}
	}
}

// setSuperTypesOfSuperTypes sets the list of supertypes for each type.
// The algorithm searches supertypes of supertypes recursively. The resulting lists are set as
// attribute SuperTypes in the type definition. They are sorted upwards according to the hierarchy.
func (cimSpec *CIMSpecification) setSuperTypesOfSuperTypes() {
	for _, t := range cimSpec.Types {
		superTypes := make([]string, 0)
		visited := make(map[string]bool)
		current := t.SuperType
		for current != "" && !visited[current] {
			visited[current] = true
			superTypes = append(superTypes, current)
			if parent, ok := cimSpec.Types[current]; ok {
				current = parent.SuperType
			} else {
				break
			}
		}
		t.SuperTypes = superTypes
	}
}

// setSubTypesOfSubTypes sets the list of subtypes for each type.
// The algorithm searches subtypes of subtypes using the attribute SuperTypes of all types. The
// supertypes lists must therefore have been filled beforehand. The resulting lists are set as
// attribute SubTypes in the type definition. They are sorted alphabetically.
func (cimSpec *CIMSpecification) setSubTypesOfSubTypes() {
	subTypesMap := make(map[string][]string)
	for _, t := range cimSpec.Types {
		for _, superType := range t.SuperTypes {
			subTypesMap[superType] = append(subTypesMap[superType], t.Id)
		}
	}
	for _, t := range cimSpec.Types {
		if subs, ok := subTypesMap[t.Id]; ok {
			sort.Strings(subs)
			t.SubTypes = subs
		} else {
			t.SubTypes = make([]string, 0)
		}
	}
}
