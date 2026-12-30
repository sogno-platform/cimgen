# SPDX-FileCopyrightText: 2019 SOGNO
#
# SPDX-License-Identifier: Apache-2.0

import html
import logging
import os
import re
from pathlib import Path
from time import time
from types import ModuleType

import xmltodict


def _init_logging():
    level = logging.INFO
    env_level = os.getenv("CIMGEN_LOG_LEVEL") or os.getenv("LOG_LEVEL")
    if env_level:
        level = getattr(logging, env_level.upper(), None)
        if not isinstance(level, int):
            level = logging.INFO
            logging.warning(f"Invalid log level: {env_level}, fallback to INFO")
    logging.basicConfig(level=level)


_init_logging()
logger = logging.getLogger(__name__)


class RDFSEntry:
    def __init__(self, json_object: dict):
        self.json_definition = json_object

    def as_json(self) -> dict[str, str]:
        json_object = {}
        if self.about():
            json_object["about"] = self.about()
        if self.namespace():
            json_object["namespace"] = self.namespace()
        if self.comment():
            json_object["comment"] = self.comment()
        if self.datatype():
            json_object["datatype"] = self.datatype()
        if self.domain():
            json_object["domain"] = self.domain()
        if self.is_fixed():
            json_object["is_fixed"] = self.is_fixed()
        if self.label():
            json_object["label"] = self.label()
        if self.multiplicity():
            json_object["multiplicity"] = self.multiplicity()
        if self.range():
            json_object["range"] = self.range()
        if self.stereotype():
            json_object["stereotype"] = self.stereotype()
        if self.type():
            json_object["type"] = self.type()
        if self.subclass_of():
            json_object["subclass_of"] = self.subclass_of()
        if self.inverse_role():
            json_object["inverse_role"] = self.inverse_role()
        json_object["is_used"] = _get_bool_string(self.is_used())
        return json_object

    def about(self) -> str:
        if "$rdf:about" in self.json_definition:
            return _get_rid_of_hash(RDFSEntry._get_about_or_resource(self.json_definition["$rdf:about"]))
        else:
            return ""

    def namespace(self) -> str:
        if "$rdf:about" in self.json_definition:
            about = RDFSEntry._get_about_or_resource(self.json_definition["$rdf:about"])
            return about[: -len(self.about())]
        else:
            return ""

    # Capitalized True/False is valid in python but not in json.
    # Do not use this function in combination with json.load()
    def is_used(self) -> bool:
        if "cims:AssociationUsed" in self.json_definition:
            return "yes" == RDFSEntry._extract_string(self.json_definition["cims:AssociationUsed"]).lower()
        else:
            return True

    def comment(self) -> str:
        if "rdfs:comment" in self.json_definition:
            comment = RDFSEntry._extract_text(self.json_definition["rdfs:comment"])
            decoded = html.unescape(comment)
            plain_text = _strip_tags(decoded)
            one_line = _strip_white_space(plain_text)
            return one_line.replace('"', "'").replace("–", "-")
        else:
            return ""

    def datatype(self) -> str:
        if "cims:dataType" in self.json_definition:
            return _get_rid_of_hash(RDFSEntry._extract_string(self.json_definition["cims:dataType"]))
        else:
            return ""

    def domain(self) -> str:
        if "rdfs:domain" in self.json_definition:
            return _get_rid_of_hash(RDFSEntry._extract_string(self.json_definition["rdfs:domain"]))
        else:
            return ""

    def is_fixed(self) -> str:
        if "cims:isFixed" in self.json_definition:
            return RDFSEntry._extract_text(self.json_definition["cims:isFixed"])
        else:
            return ""

    def keyword(self) -> str:
        if "dcat:keyword" in self.json_definition:
            return self.json_definition["dcat:keyword"]
        else:
            return ""

    def inverse_role(self) -> str:
        if "cims:inverseRoleName" in self.json_definition:
            return _get_rid_of_hash(RDFSEntry._extract_string(self.json_definition["cims:inverseRoleName"]))
        else:
            return ""

    def label(self) -> str:
        if "rdfs:label" in self.json_definition:
            return RDFSEntry._extract_text(self.json_definition["rdfs:label"])
        else:
            return ""

    def multiplicity(self) -> str:
        if "cims:multiplicity" in self.json_definition:
            return _get_rid_of_hash(RDFSEntry._extract_string(self.json_definition["cims:multiplicity"]))
        else:
            return ""

    def range(self) -> str:
        if "rdfs:range" in self.json_definition:
            return _get_rid_of_hash(RDFSEntry._extract_string(self.json_definition["rdfs:range"]))
        else:
            return ""

    def stereotype(self) -> str:
        if "cims:stereotype" in self.json_definition:
            return RDFSEntry._extract_string(self.json_definition["cims:stereotype"])
        else:
            return ""

    def type(self) -> str:
        if "rdf:type" in self.json_definition:
            return RDFSEntry._extract_string(self.json_definition["rdf:type"])
        else:
            return ""

    def version_iri(self) -> str:
        if "owl:versionIRI" in self.json_definition:
            return RDFSEntry._extract_string(self.json_definition["owl:versionIRI"])
        else:
            return ""

    def subclass_of(self) -> str:
        if "rdfs:subClassOf" in self.json_definition:
            return _get_rid_of_hash(RDFSEntry._extract_string(self.json_definition["rdfs:subClassOf"]))
        else:
            return ""

    # Extracts the text out of the list or dictionary after xmltodict, text is labeled by key '_'
    @staticmethod
    def _extract_text(json_object) -> str:
        if isinstance(json_object, list) and len(json_object) > 0:
            json_object = json_object[0]
        if isinstance(json_object, str):
            return json_object
        if isinstance(json_object, dict):
            if "_" in json_object.keys():
                return json_object["_"]
            if "$rdfs:Literal" in json_object.keys():
                return json_object["$rdfs:Literal"]
        return ""

    # Extract String out of list or dictionary
    @staticmethod
    def _extract_string(json_object) -> str:
        if isinstance(json_object, list) and len(json_object) > 0:
            for d in json_object:
                if isinstance(d, dict) and "$rdf:resource" in d:
                    return d["$rdf:resource"]
            for s in json_object:
                if isinstance(s, str):
                    return s
            return RDFSEntry._get_about_or_resource(json_object[0])
        return RDFSEntry._get_about_or_resource(json_object)

    # The definitions are often contained within a string with a name
    # such as "$rdf:about" or "$rdf:resource", this extracts the
    # useful bit
    @staticmethod
    def _get_about_or_resource(json_object) -> str:
        if "$rdf:resource" in json_object:
            return json_object["$rdf:resource"]
        elif "$rdf:about" in json_object:
            return json_object["$rdf:about"]
        elif "$rdfs:Literal" in json_object:
            return json_object["$rdfs:Literal"]
        elif type(json_object) is str:
            return json_object
        return ""


class CIMComponentDefinition:
    def __init__(self, rdfs_entry: RDFSEntry):
        self.about: str = rdfs_entry.about()
        self.attribute_list: list[dict] = []
        self.comment: str = rdfs_entry.comment()
        self.enum_instance_list: list[dict] = []
        self.profile_list: list[str] = []
        self.superclass: str = rdfs_entry.subclass_of()
        self.superclass_list: list[str] = []
        self.subclass_list: list[str] = []
        self.stereotype: str = rdfs_entry.stereotype()
        self.namespace: str = rdfs_entry.namespace()

    def attributes(self) -> list[dict]:
        return self.attribute_list

    def add_attribute(self, attribute: dict) -> None:
        self.attribute_list.append(attribute)

    def is_an_enum_class(self) -> bool:
        return len(self.enum_instance_list) > 0

    def enum_instances(self) -> list[dict]:
        return self.enum_instance_list

    def add_enum_instance(self, instance: dict) -> None:
        instance["index"] = len(self.enum_instance_list)
        self.enum_instance_list.append(instance)

    def profiles(self) -> list[str]:
        return self.profile_list

    def add_profile(self, profile: str) -> None:
        self.profile_list.append(profile)

    def subclass_of(self) -> str:
        return self.superclass

    def set_subclass_of(self, name: str) -> None:
        self.superclass = name

    def superclasses(self) -> list[str]:
        return self.superclass_list

    def set_superclasses(self, classes: list[str]) -> None:
        self.superclass_list = classes

    def subclasses(self) -> list[str]:
        return self.subclass_list

    def set_subclasses(self, classes: list[str]) -> None:
        self.subclass_list = classes

    def is_a_primitive_class(self) -> bool:
        return self.stereotype == "Primitive"

    def is_a_datatype_class(self) -> bool:
        return self.stereotype == "CIMDatatype"


def wrap_and_indent(text: str, width: int, indent: int) -> str:
    """
    Wrap a string to lines with a maximum of characters.
    It is used for comments: make them fit within <width> characters, including indentation.
    The string contains no line breaks and no extra spaces.
    """
    if indent < 0:
        indent = 0
    max_len = width - indent
    if max_len < 1:
        max_len = 1
    pad = " " * indent
    result_lines: list[str] = []
    while len(text) > max_len:
        split_index = text.rfind(" ", 0, max_len + 1)
        if split_index == -1:
            result_lines.append(pad + text[:max_len])
            text = text[max_len:]
        else:
            result_lines.append(pad + text[:split_index])
            text = text[split_index + 1 :]
    result_lines.append(pad + text)
    return "\n".join(result_lines)


long_profile_names: dict[str, str]
package_listed_by_short_name: dict[str, list[str]]
all_namespaces: dict[str, str]


def init_globals() -> None:
    global long_profile_names, package_listed_by_short_name, all_namespaces
    long_profile_names = {}
    package_listed_by_short_name = {}
    all_namespaces = {"md": "http://iec.ch/TC57/61970-552/ModelDescription/1#"}  # NOSONAR


def _rdfs_entry_types(rdfs_entry: RDFSEntry, version: str) -> list[str]:
    """
    Determine the types of RDFS entry. In some case an RDFS entry can be of more than 1 type.
    """
    entry_types: list[str] = []
    if rdfs_entry.type():
        if rdfs_entry.type() == "http://www.w3.org/2000/01/rdf-schema#Class":  # NOSONAR
            entry_types.append("class")
        elif rdfs_entry.type() == "http://www.w3.org/1999/02/22-rdf-syntax-ns#Property":  # NOSONAR
            entry_types.append("property")
        elif rdfs_entry.type() not in (
            "http://iec.ch/TC57/1999/rdf-schema-extensions-19990926#ClassCategory",  # NOSONAR
            "http://www.w3.org/2002/07/owl#Ontology",  # NOSONAR
        ):
            entry_types.append("rest_non_class_category")

    if version == "cgmes_v2_4_13" or version == "cgmes_v2_4_15":
        entry_types.extend(_entry_types_version_2(rdfs_entry))
    elif version == "cgmes_v3_0_0":
        entry_types.extend(_entry_types_version_3(rdfs_entry))
    else:
        raise ValueError(
            f"Got version '{version}', but only 'cgmes_v2_4_13', 'cgmes_v2_4_15' and 'cgmes_v3_0_0' are supported."
        )

    return entry_types


def _entry_types_version_2(rdfs_entry: RDFSEntry) -> list[str]:
    entry_types: list[str] = []
    if rdfs_entry.stereotype():
        if rdfs_entry.stereotype() == "Entsoe" and rdfs_entry.about().endswith("Version"):
            entry_types.append("profile_name_v2_4")
        if (
            rdfs_entry.stereotype() == "http://iec.ch/TC57/NonStandard/UML#attribute"  # NOSONAR
            and rdfs_entry.label().startswith("entsoeURI")
        ):
            entry_types.append("profile_iri_v2_4")
        if rdfs_entry.label() == "shortName":
            entry_types.append("short_profile_name_v2_4")
    return entry_types


def _entry_types_version_3(rdfs_entry: RDFSEntry) -> list[str]:
    if rdfs_entry.about() == "Ontology":
        return ["profile_name_v3", "short_profile_name_v3", "profile_iri_v3"]
    return []


def _add_class(classes_map: dict[str, CIMComponentDefinition], rdfs_entry: RDFSEntry) -> None:
    """
    Add class component to classes map
    """
    # Exclude DifferenceModel definitions
    if rdfs_entry.namespace() == all_namespaces.get("dm"):
        return
    class_name = rdfs_entry.about()
    if class_name in classes_map:
        logger.error(f"Class {class_name} already exists.")
    classes_map[class_name] = CIMComponentDefinition(rdfs_entry)


def _add_profile_to_packages(profile_name: str, short_profile_name: str, profile_uri_list: list[str]) -> None:
    """
    Add profile_uris and set long profile_name.
    """
    uri_list = package_listed_by_short_name.setdefault(short_profile_name, [])
    for uri in profile_uri_list:
        if uri not in uri_list:
            uri_list.append(uri)
    long_profile_names[short_profile_name] = profile_name.removesuffix("Version").removesuffix("Profile")


def _parse_rdf(input_dict: dict, version: str) -> dict[str, dict[str, CIMComponentDefinition]]:  # NOSONAR
    classes_map: dict[str, CIMComponentDefinition] = {}
    profile_name: str = ""
    short_profile_name: str = ""
    profile_uri_list: list[str] = []
    attributes: list[dict] = []
    enum_instances: list[dict] = []

    _parse_namespaces(input_dict["rdf:RDF"])

    # Generates list with dictionaries as elements
    descriptions: list[dict] = input_dict["rdf:RDF"]["rdf:Description"]

    # Iterate over list elements
    for list_elem in descriptions:
        rdfs_entry = RDFSEntry(list_elem)
        object_dict = rdfs_entry.as_json()
        entry_types = _rdfs_entry_types(rdfs_entry, version)

        if "class" in entry_types:
            _add_class(classes_map, rdfs_entry)
        if "property" in entry_types:
            attributes.append(object_dict)
        if "rest_non_class_category" in entry_types:
            enum_instances.append(object_dict)
        if not profile_name:
            if "profile_name_v2_4" in entry_types:
                profile_name = rdfs_entry.about()
            if "profile_name_v3" in entry_types:
                profile_name = rdfs_entry.namespace().removesuffix("#").removesuffix("-EU").rsplit("/", 1)[-1]
        if not short_profile_name:
            if "short_profile_name_v2_4" in entry_types and rdfs_entry.is_fixed():
                short_profile_name = rdfs_entry.is_fixed()
            if "short_profile_name_v3" in entry_types:
                short_profile_name = rdfs_entry.keyword()
        if "profile_iri_v2_4" in entry_types and rdfs_entry.is_fixed():
            profile_uri_list.append(rdfs_entry.is_fixed())
        if "profile_iri_v3" in entry_types:
            profile_uri_list.append(rdfs_entry.version_iri())

    if not short_profile_name or short_profile_name in ("FH", "DH", "DM"):
        return {}

    _add_profile_to_packages(profile_name, short_profile_name, profile_uri_list)

    # Add attributes to corresponding class
    for attribute in attributes:
        if _check_attribute_for_class(classes_map, attribute):
            class_infos = classes_map[attribute["domain"]]
            for attr in class_infos.attributes():
                if attr["label"] == attribute["label"]:
                    if attr["namespace"] == attribute["namespace"]:
                        logger.warning(f"Attribute '{attr['label']}' already exists in class '{class_infos.about}'.")
                    else:
                        logger.warning(
                            f"Attribute '{attr['label']}' already exists in class '{class_infos.about}'"
                            + f" with different namespace: '{attribute['namespace']}' != '{attr['namespace']}'."
                        )
                    break
            else:
                class_infos.add_attribute(attribute)

    # Add enum instances to corresponding class
    for instance in enum_instances:
        class_name = _get_rid_of_hash(instance["type"])
        if class_name and class_name in classes_map:
            classes_map[class_name].add_enum_instance(instance)
        else:
            logger.error(f"Class '{class_name}' for enum instance {instance} not found.")

    return {short_profile_name: classes_map}


# This function extracts all information needed for the creation of the class files like the comments or the
# class name. After the extraction the function _write_files is called to write the files with the template engine
# chevron
def _write_all_files(
    elem_dict: dict[str, CIMComponentDefinition], lang_pack: ModuleType, output_path: str, version: str
) -> None:
    # Setup called only once: make output directory, create base class, create profile class, etc.
    lang_pack.setup(
        output_path, version, _get_profile_details(package_listed_by_short_name), _get_used_namespaces(elem_dict)
    )

    recommended_class_profiles = _get_recommended_class_profiles(elem_dict)

    for class_name in elem_dict.keys():
        class_details = {
            "attributes": elem_dict[class_name].attributes(),
            "class_location": lang_pack.get_class_location(class_name, elem_dict, version),
            "class_name": class_name,
            "class_profile": _get_sorted_profile_keys(elem_dict[class_name].profiles()),
            "class_namespace": _get_namespace(elem_dict[class_name].namespace),
            "enum_instances": elem_dict[class_name].enum_instances(),
            "is_an_enum_class": elem_dict[class_name].is_an_enum_class(),
            "is_a_primitive_class": elem_dict[class_name].is_a_primitive_class(),
            "is_a_datatype_class": elem_dict[class_name].is_a_datatype_class(),
            "lang_pack": lang_pack,
            "subclass_of": elem_dict[class_name].subclass_of(),
            "superclasses": elem_dict[class_name].superclasses(),
            "subclasses": elem_dict[class_name].subclasses(),
            "recommended_class_profile": recommended_class_profiles[class_name],
            "stereotype": _get_rid_of_hash(elem_dict[class_name].stereotype),
        }

        # Exclude ModelDescription and DifferenceModel definitions
        if class_details["class_namespace"] in (all_namespaces.get("md"), all_namespaces.get("dm")):
            continue

        # extract comments
        if elem_dict[class_name].comment:
            class_details["class_comment"] = elem_dict[class_name].comment
            class_details["wrapped_class_comment"] = wrap_and_indent(
                elem_dict[class_name].comment,
                width=120,
                indent=4,
            )

        for attribute in class_details["attributes"]:
            if "comment" in attribute:
                attribute["wrapped_comment"] = wrap_and_indent(
                    attribute["comment"],
                    width=120,
                    indent=4,
                )
            attribute_class = _get_attribute_class(attribute)
            attribute_type = _get_attribute_type(attribute, elem_dict[attribute_class])
            attribute["is_class_attribute"] = _get_bool_string(attribute_type == "class")
            attribute["is_enum_attribute"] = _get_bool_string(attribute_type == "enum")
            attribute["is_list_attribute"] = _get_bool_string(attribute_type == "list")
            attribute["is_primitive_attribute"] = _get_bool_string(attribute_type == "primitive")
            attribute["is_datatype_attribute"] = _get_bool_string(attribute_type == "datatype")
            attribute["attribute_class"] = attribute_class
            attribute["attribute_namespace"] = _get_namespace(attribute["namespace"])
            attribute["variable_name"] = _get_variable_name(attribute["label"], class_details["class_name"])
            attribute["capitalized_variable_name"] = _get_capitalized_variable_name(attribute["variable_name"])
            attribute["capitalized_inverse_role"] = _get_capitalized_inverse_role(attribute.get("inverse_role"))
            attribute["is_attribute_with_inverse_list"] = _get_bool_string(
                _is_attribute_with_inverse_list(attribute, elem_dict)
            )
            attribute["attr_profile"] = _get_sorted_profile_keys(attribute["attr_profile"])
            _check_inverse_role_used(attribute, elem_dict)

        class_details["attributes"].sort(key=lambda d: d["label"])
        _write_files(class_details, output_path)


# Some names are encoded as #name or http://some-url#name
# This function returns the name
def _get_rid_of_hash(name: str) -> str:
    tokens = name.split("#")
    if len(tokens) == 1:
        return tokens[0]
    if len(tokens) > 1:
        return tokens[1]
    return name


def _write_files(class_details: dict, output_path: str) -> None:
    if not class_details["subclass_of"]:
        # If class has no subclass_of key it is a subclass of the Base class
        class_details["subclass_of"] = class_details["lang_pack"].get_base_class()
        class_details["super_init"] = False
    else:
        # If class is a subclass a super().__init__() is needed
        class_details["super_init"] = True

    class_details["lang_pack"].run_template(output_path, class_details)


def _merge_profiles_and_classes(
    profiles_array: list[dict[str, dict[str, CIMComponentDefinition]]],
) -> dict[str, CIMComponentDefinition]:
    """Merge class infos of all profiles.

    This function merges the classes defined in more than one profile file into one class
    with all attributes defined in any profile.
    The profile of the class definitions and the profile of the attributes of a class are tracked
    and used to generate the possible profile list used for the serialization.

    :param profiles_array: List of profiles containing class infos.
    :return:               Map of class name to class infos.
    """
    class_dict: dict[str, CIMComponentDefinition] = {}
    # Iterate through array elements
    for elem_dict in profiles_array:
        # Iterate over profile names
        for profile, new_class_dict in elem_dict.items():
            # Iterate over classes and check for multiple class definitions
            for class_key, new_class_infos in new_class_dict.items():
                if class_key in class_dict:
                    _merge_class_infos(class_dict[class_key], new_class_infos, profile)
                else:
                    # store new class and profile
                    new_class_infos.add_profile(profile)
                    for attr in new_class_infos.attributes():
                        attr["attr_profile"] = [profile]
                    class_dict[class_key] = new_class_infos
    return class_dict


def _merge_class_infos(
    class_infos: CIMComponentDefinition, new_class_infos: CIMComponentDefinition, profile: str
) -> None:
    """Merge infos of a class with class infos from another profile file.

    Some information is missing in one of the profile files (e.g. comment), i.e.
    if the information is missing in class_infos it is taken from new_class_infos.
    The merged results are written to class_infos.

    :param class_infos:     Information about a class.
    :param new_class_infos: Information about a class from another profile file.
    """
    # some inheritance information is stored only in one of the packages. Therefore it has to be checked
    # if the subclass_of attribute is set. See for example TopologicalNode definitions in SV and TP.
    if not class_infos.subclass_of():
        class_infos.set_subclass_of(new_class_infos.subclass_of())
    if not class_infos.comment:
        class_infos.comment = new_class_infos.comment
    if class_infos.stereotype in ("", "abstract", "Description") and new_class_infos.stereotype:
        class_infos.stereotype = new_class_infos.stereotype
    if profile not in class_infos.profiles():
        class_infos.add_profile(profile)
    _check_merge_class(class_infos, new_class_infos)
    for new_attr in new_class_infos.attributes():
        for attr in class_infos.attributes():
            if attr["label"] == new_attr["label"]:
                # attribute already in attributes list, check if profile is new
                profile_list = attr["attr_profile"]
                if profile not in profile_list:
                    profile_list.append(profile)
                _check_merge_attribute(class_infos.about, attr, new_attr)
                break
        else:
            # new attribute
            new_attr["attr_profile"] = [profile]
            class_infos.add_attribute(new_attr)
    for new_enum in new_class_infos.enum_instances():
        for enum in class_infos.enum_instances():
            if new_enum["label"] == enum["label"]:
                _check_merge_enum(class_infos.about, enum, new_enum)
                break
        else:
            class_infos.add_enum_instance(new_enum)


def _add_superclasses_of_superclasses(class_dict: dict[str, CIMComponentDefinition]) -> None:
    """Set the list of superclasses for each class.

    The algorithm searches superclasses of superclasses recursively. The resulting lists are set as attribute
    superclasses in the class definition. They are sorted upwards according to the hierarchy.

    :param class_dict:  Dictionary with all class definitions.
    """
    for class_name in class_dict:
        superclass_list = []
        superclass = class_dict[class_name].subclass_of()
        while superclass:
            superclass_list.append(superclass)
            superclass = class_dict[superclass].subclass_of()
        class_dict[class_name].set_superclasses(superclass_list)


def _add_subclasses_of_subclasses(class_dict: dict[str, CIMComponentDefinition]) -> None:
    """Set the list of subclasses for each class.

    The algorithm searches subclasses of subclasses using the attribute superclasses of all classes. The superclasses
    lists must therefore have been filled beforehand. The resulting lists are set as attribute subclasses in the class
    definition. They are sorted alphabetically.

    :param class_dict:  Dictionary with all class definitions.
    """
    subclasses_map: dict[str, set[str]] = {}
    for class_name in class_dict:
        for superclass in class_dict[class_name].superclasses():
            subclasses_map.setdefault(superclass, set()).add(class_name)
    for class_name in class_dict:
        class_dict[class_name].set_subclasses(sorted(subclasses_map.get(class_name, set())))


def cim_generate(schema_patterns: str, output_path: str, version: str, lang_pack: ModuleType) -> None:
    """Generates cgmes classes from cgmes ontology

    This function uses package xmltodict to parse the RDF files. The _parse_rdf function sorts the classes to
    the corresponding packages. Since multiple files can be read, e.g. Equipment Core and Equipment Short Circuit, the
    classes of these profiles are merged into one profile with _merge_profiles. After that the _merge_classes
    function merges classes defined in multiple profiles into one class and tracks the profile of the class and their
    attributes. This information is stored in the class variable possibleProfileList and used for serialization.
    For more information see the cimexport function in the cimpy package. Finally the _write_all_files function
    extracts all information needed for the creation of the language specific files and creates them
    with the template engine chevron. The attribute version of this function defines the name of the folder where the
    created classes are stored. This folder should not exist and is created in the class generation procedure.

    :param schema_patterns: file pattern of RDF files containing cgmes ontology,
                            e.g. schema_patterns = "./examples/cgmes_v2_4_15_schema/*.rdf",
                            or several patterns, separated by commas.
                            The files within a pattern are processed in alphabetical order.
    :param output_path:     The output directory
    :param version:         CGMES version, e.g. version = "cgmes_v2_4_15"
    :param lang_pack:       python module containing language specific functions
    """
    init_globals()
    profiles_array: list[dict[str, dict[str, CIMComponentDefinition]]] = []

    t0 = time()

    # Iterate over the pattern list to read RDF files
    rdf_files: list[Path] = []
    for pattern in schema_patterns.split(","):
        rdf_files.extend(sorted(Path().glob(pattern)))

    for file in rdf_files:
        logger.debug(f"Start of parsing file '{file}'.")

        xmlstring = _clean_comments(file.read_text(encoding="utf-8"))

        # parse RDF files and create a dictionary from the RDF file
        parse_result = xmltodict.parse(xmlstring, attr_prefix="$", cdata_key="_", dict_constructor=dict)
        parsed = _parse_rdf(parse_result, version)
        profiles_array.append(parsed)

    # merge classes from different profiles into one class and track profile of the classes and their attributes
    class_dict_with_profiles = _merge_profiles_and_classes(profiles_array)

    # Filter out attributes with invalid attribute type or invalid inverse roles
    _check_attributes(class_dict_with_profiles)

    # recursively add the superclasses of superclasses and the subclasses of subclasses
    _add_superclasses_of_superclasses(class_dict_with_profiles)
    _add_subclasses_of_subclasses(class_dict_with_profiles)

    # get information for writing language specific files and write these files
    _write_all_files(class_dict_with_profiles, lang_pack, output_path, version)

    lang_pack.resolve_headers(output_path, version)

    logger.debug(f"Elapsed Time: {time() - t0}s")


def _get_profile_details(cgmes_profile_uris: dict[str, list[str]]) -> list[dict]:
    profile_details: list[dict] = []
    sorted_profile_keys = _get_sorted_profile_keys(list(cgmes_profile_uris.keys()))
    for index, profile in enumerate(sorted_profile_keys):
        profile_info = {
            "index": index,
            "short_name": profile,
            "long_name": long_profile_names[profile],
            "uris": [{"uri": uri} for uri in cgmes_profile_uris[profile]],
        }
        profile_details.append(profile_info)
    return profile_details


def _get_sorted_profile_keys(profile_key_list: list[str]) -> list[str]:
    """Sort profiles alphabetically, but "EQ" to the first place.

    Profiles should be always used in the same order when they are written into the enum class Profile.
    The same order should be used if one of several possible profiles is to be selected.

    :param profile_key_list: List of short profile names.
    :return:                 Sorted list of short profile names.
    """
    return sorted(profile_key_list, key=lambda p: "0" if p == "EQ" else p)


def _get_recommended_class_profiles(elem_dict: dict[str, CIMComponentDefinition]) -> dict[str, str]:
    """Get the recommended profiles for all classes.

    This function searches for the recommended profile of each class.
    If the class contains attributes for different profiles not all data of the object could be written into one file.
    To write the data to as few as possible files the class profile should be that with most of the attributes.
    But some classes contain a lot of rarely used special attributes, i.e. attributes for a special profile
    (e.g. TopologyNode has many attributes for TopologyBoundary, but the class profile should be Topology).
    That's why attributes that only belong to one profile are skipped in the search algorithm.

    :param elem_dict: Information about all classes.
                      Used are here possible class profiles (elem_dict[class_name].profiles()),
                      possible attribute profiles (elem_dict[class_name].attributes()[*]["attr_profile"])
                      and the superclass of each class (elem_dict[class_name].subclass_of()).
    :return:          Mapping of class to profile.
    """
    recommended_class_profiles: dict[str, str] = {}
    for class_name in elem_dict.keys():
        class_profiles = elem_dict[class_name].profiles()
        if len(class_profiles) == 1:
            recommended_class_profiles[class_name] = class_profiles[0]
            continue

        # Count profiles of all attributes of this class and its superclasses
        profile_count_map = {}
        name = class_name
        while name:
            for attribute in elem_dict[name].attributes():
                profiles = attribute["attr_profile"]
                ambiguous_profile = len(profiles) > 1
                for profile in profiles:
                    # Use condition attribute["is_used"]? For CGMES 2.4.13/2.4.15/3.0.0 the results wouldn't change!
                    if ambiguous_profile and profile in class_profiles:
                        profile_count_map.setdefault(profile, []).append(attribute["label"])
            name = elem_dict[name].subclass_of()

        # Set the profile with most attributes as recommended profile for this class
        if profile_count_map:
            max_count = max(len(v) for v in profile_count_map.values())
            filtered_profiles = [k for k, v in profile_count_map.items() if len(v) == max_count]
            recommended_class_profiles[class_name] = _get_sorted_profile_keys(filtered_profiles)[0]
        else:
            recommended_class_profiles[class_name] = _get_sorted_profile_keys(class_profiles)[0]
    return recommended_class_profiles


def _get_attribute_class(attribute: dict) -> str:
    """Get the class name of an attribute.

    :param attribute: Dictionary with information about an attribute of a class.
    :return:          Class name of the attribute.
    """
    return attribute.get("range") or attribute.get("datatype") or ""


def _get_attribute_type(attribute: dict, class_infos: CIMComponentDefinition) -> str:
    """Get the type of an attribute: "class", "datatype", "enum", "list", or "primitive".

    :param attribute:        Dictionary with information about an attribute of a class.
    :param class_infos:      Information about the attribute class.
    :return:                 Type of the attribute.
    """
    attribute_type = "class"
    if class_infos.is_a_datatype_class():
        attribute_type = "datatype"
    elif class_infos.is_a_primitive_class():
        attribute_type = "primitive"
    elif class_infos.is_an_enum_class():
        attribute_type = "enum"
    elif _is_list_attribute(attribute.get("multiplicity")):
        attribute_type = "list"
    return attribute_type


def _get_namespace(parsed_namespace: str) -> str:
    if parsed_namespace == "#":
        namespace = all_namespaces["cim"]
    else:
        namespace = parsed_namespace
    return namespace


def _get_bool_string(bool_value: bool) -> str:
    """Convert boolean value into a string which is usable in both Python and Json.

    Valid boolean values in Python are capitalized True/False.
    But these values are not valid in Json.
    Strings with value "true" and "" are recognized as True/False in both languages.

    :param bool_value: Valid boolean value.
    :return:           String "true" for True and "" for False.
    """
    if bool_value:
        return "true"
    else:
        return ""


def _is_attribute_with_inverse_list(attribute: dict, elem_dict: dict[str, CIMComponentDefinition]) -> bool:
    """Check if the inverse role of the attribute is a list.

    :param attribute: Dictionary with information about an attribute of a class.
    :param elem_dict: Information about all classes.
    :return:          Is the inverse role of the attribute a list?
    """
    if "inverse_role" in attribute:
        inverse_class, inverse_label = attribute["inverse_role"].split(".")
        for inverse_attribute in elem_dict[inverse_class].attributes():
            if inverse_attribute["label"] == inverse_label:
                attribute_class = _get_attribute_class(inverse_attribute)
                attribute_type = _get_attribute_type(inverse_attribute, elem_dict[attribute_class])
                return attribute_type == "list"
    return False


def _parse_namespaces(namespace_dict: dict) -> None:
    """Parse the namespaces of the rdf file and save these in the global dictionary all_namespaces.

    If two rdf files contain the same namespace key with different urls the second url is saved with key ns0, ns1, etc.

    :param namespace_dict: Dictionary which contains the namespace urls with keys "$xmlns:<ns>".
    """
    global all_namespaces
    for k, v in namespace_dict.items():
        if k.startswith("$xmlns:"):
            ns = k.split(":")[1]
            url = v if v.endswith("#") else v + "#"
            used = ns in all_namespaces and all_namespaces[ns] != url
            idx = 0
            while used:
                ns = f"ns{idx}"
                used = ns in all_namespaces and all_namespaces[ns] != url
                idx += 1
            all_namespaces[ns] = url


def _get_used_namespaces(classes_map: dict[str, CIMComponentDefinition]) -> dict[str, str]:
    """Construct a dictionary with the namespaces of the classes using keys from all_namespaces.

    If a namespace url is not found in all_namespaces it will be added to all_namespaces with key ns0, ns1, etc.

    :return: Dictionary of used namespaces.
    """
    global all_namespaces
    used_namespace_urls: set[str] = set()
    for class_infos in classes_map.values():
        if not class_infos.is_a_primitive_class() and not class_infos.is_a_datatype_class():
            used_namespace_urls.add(_get_namespace(class_infos.namespace))
            for attr in class_infos.attributes():
                used_namespace_urls.add(_get_namespace(attr["namespace"]))
    for url in sorted(used_namespace_urls):
        if url not in all_namespaces.values():
            used = True
            idx = 0
            while used:
                ns = f"ns{idx}"
                if ns not in all_namespaces:
                    used = False
                idx += 1
            all_namespaces[ns] = url
    namespaces = {}
    for ns in all_namespaces:
        if ns in ("rdf", "md", "cim"):
            namespaces[ns] = all_namespaces[ns]
    for url in used_namespace_urls:
        for ns in sorted(all_namespaces):
            if url == all_namespaces[ns]:
                namespaces[ns] = url
                break
    return namespaces


def _check_attribute_for_class(classes_map: dict[str, CIMComponentDefinition], attribute: dict) -> bool:
    """Check if the attribute could be added to the corresponding class.

    :param classes_map: Information about all classes.
    :param attribute:   Dictionary with information about an attribute of a class.
    :return:            Is the attribute okay?
    """
    # Exclude ModelDescription and DifferenceModel definitions
    if "namespace" not in attribute or attribute["namespace"] in (all_namespaces.get("md"), all_namespaces.get("dm")):
        return False
    about = attribute["about"]
    domain = attribute["domain"]
    label = attribute["label"]
    attribute_class = _get_attribute_class(attribute)
    if not domain or not classes_map.get(domain):
        logger.error(f"Class '{domain}' for attribute '{about}' not found.")
        return False
    if not attribute_class:
        logger.error(f"Type of attribute '{about}' not defined.")
        return False
    if about != domain + "." + label:
        logger.error(f"Skip attribute '{about}' of domain '{domain}' because of wrong or missing class.")
        return False
    return True


def _check_attributes(class_dict: dict[str, CIMComponentDefinition]) -> None:
    """Filter out attributes with invalid attribute types.

    :param class_dict:  Dictionary with all class definitions.
    """
    while True:
        deleted = False
        for class_infos in class_dict.values():
            orig_len = len(class_infos.attribute_list)
            class_infos.attribute_list = [
                attr
                for attr in class_infos.attribute_list
                if _check_attribute_type(attr, class_dict) and _check_inverse_inverse_role(attr, class_dict)
            ]
            if len(class_infos.attribute_list) < orig_len:
                deleted = True
        if not deleted:
            break


def _check_attribute_type(attribute: dict, elem_dict: dict[str, CIMComponentDefinition]) -> bool:
    """Check if the attribute type is valid.

    :param attribute: Dictionary with information about an attribute of a class.
    :param elem_dict: Information about all classes.
    :return:          Is the attribute type okay?
    """
    about = attribute["about"]
    attribute_class = _get_attribute_class(attribute)
    if not attribute_class or attribute_class not in elem_dict:
        logger.error(f"Class '{attribute_class}' as type of attribute '{about}' not found.")
        return False
    return True


def _check_inverse_inverse_role(attribute: dict, elem_dict: dict[str, CIMComponentDefinition]) -> bool:
    """Check if the inverse role of an attribute and its reciprocal inverse role are valid.

    :param attribute: Dictionary with information about an attribute of a class.
    :param elem_dict: Information about all classes.
    :return:          Is the inverse role of the inverse role okay?
    """
    about = attribute["about"]
    if "inverse_role" in attribute:
        inverse_role = attribute["inverse_role"]
        inverse_class, inverse_label = inverse_role.split(".")
        if inverse_class not in elem_dict:
            logger.error(f"Class '{inverse_class}' for inverse role '{inverse_role}' not found.")
            return False
        for inverse_attribute in elem_dict[inverse_class].attributes():
            if inverse_attribute["label"] == inverse_label:
                inverse_inverse_role = inverse_attribute.get("inverse_role", "")
                if inverse_inverse_role != about:
                    logger.error(
                        f"Wrong inverse role of inverse role for attribute '{about}': '{inverse_inverse_role}'."
                    )
                    return False
                attribute_class = _get_attribute_class(inverse_attribute)
                if attribute_class != about.split(".")[0]:
                    logger.error(
                        f"Wrong type '{attribute_class}' of inverse role of inverse role for attribute '{about}'."
                    )
                    return False
                return True
        logger.error(
            f"Attribute '{inverse_label}' in class '{inverse_class}' not found for inverse role '{inverse_role}'."
        )
        return False
    return True


def _check_inverse_role_used(attribute: dict, elem_dict: dict[str, CIMComponentDefinition]) -> bool:
    """Check if exactly one side of attribute and inverse role is used.

    :param attribute: Dictionary with information about an attribute of a class.
    :param elem_dict: Information about all classes.
    :return:          Is the attribute and inverse role okay?
    """
    ok = True
    about = attribute["about"]
    if "inverse_role" in attribute:
        inverse_role = attribute["inverse_role"]
        inverse_class, inverse_label = inverse_role.split(".")
        for inverse_attribute in elem_dict[inverse_class].attributes():
            if inverse_attribute["label"] == inverse_label:
                if attribute["is_used"] and inverse_attribute["is_used"]:
                    logger.warning(f"Both sides used for attribute '{about}' with inverse role '{inverse_role}'.")
                    ok = False
                elif not attribute["is_used"] and not inverse_attribute["is_used"]:
                    logger.error(f"No side used for attribute '{about}' with inverse role '{inverse_role}'.")
                    ok = False
    elif not attribute["is_used"]:
        logger.error(f"Attribute '{about}' not used, but has no inverse role.")
        ok = False
    return ok


def _check_merge_class(class_infos: CIMComponentDefinition, new_class_infos: CIMComponentDefinition) -> None:
    """Check if there are differences after merging class infos.

    :param class_infos:     Information about a class.
    :param new_class_infos: Merged information about a class.
    """
    if class_infos.superclass != new_class_infos.superclass and new_class_infos.superclass:
        logger.error(
            "Different superclass for class"
            + f" '{class_infos.about}': '{class_infos.superclass}' != '{new_class_infos.superclass}'."
        )
    if _get_namespace(class_infos.namespace) != _get_namespace(new_class_infos.namespace):
        logger.error(
            "Different namespace for class"
            + f" '{class_infos.about}': '{class_infos.namespace}' != '{new_class_infos.namespace}'."
        )
    if class_infos.comment != new_class_infos.comment and new_class_infos.comment:
        logger.warning(
            "Different comment for class"
            + f" '{class_infos.about}': '{class_infos.comment}' != '{new_class_infos.comment}'."
        )
    if (
        class_infos.is_a_primitive_class() != new_class_infos.is_a_primitive_class()
        or class_infos.is_a_datatype_class() != new_class_infos.is_a_datatype_class()
    ):
        logger.warning(
            "Different stereotype for class"
            + f" '{class_infos.about}': '{class_infos.stereotype}' != '{new_class_infos.stereotype}'."
        )


def _check_merge_attribute(class_name: str, attr: dict, new_attr: dict) -> None:
    """Check if there are differences after merging attribute infos.

    :param class_name: Name of the class.
    :param attr:       Dictionary with information about an attribute.
    :param new_attr:   Merged dictionary with information about an attribute.
    """
    name = attr["label"]
    for k, v in attr.items():
        if k in ("attr_profile", "multiplicity", "stereotype"):
            continue
        v_new = new_attr.get(k)
        if v != v_new:
            logger.warning(f"Different {k} for attribute '{name}' of class '{class_name}': '{v}' != '{v_new}'.")
    if _is_list_attribute(attr["multiplicity"]) != _is_list_attribute(new_attr["multiplicity"]):
        logger.error(
            "Different multiplicity for attribute"
            + f" '{name}' of class '{class_name}': '{attr['multiplicity']}' != '{new_attr['multiplicity']}'."
        )


def _check_merge_enum(class_name: str, enum: dict, new_enum: dict) -> None:
    """Check if there are differences after merging enum value infos.

    :param class_name: Name of the class.
    :param enum:       Dictionary with information about an enum value.
    :param new_enum:   Merged dictionary with information about an enum value.
    """
    name = enum["label"]
    for k, v in enum.items():
        if k == "index":
            continue
        v_new = new_enum.get(k)
        if v != v_new:
            logger.warning(f"Different {k} for enum '{name}' of class '{class_name}': '{v}' != '{v_new}'.")


_RDFS_COMMENT_REGEX = re.compile(r"(<rdfs:comment[^>]*>)(.*?)(</rdfs:comment>)", flags=re.DOTALL)
_HTML_TAG_REGEX = re.compile(r"<[^ =>][^>]*>")
_WHITESPACES_REGEX = re.compile(r"\s+")
_MULTIPLICITY_LIST_REGEX = re.compile(r"^M:.\.\.[^01]$")


def _clean_comments(xml_text: str) -> str:
    """Remove HTML/XML formatting tags from rdfs:comment elements to prevent mixed-content issues.

    :param xml_text: String in XML syntax.
    :return:         String with cleaned comments.
    """
    return _RDFS_COMMENT_REGEX.sub(
        lambda m: m.group(1) + _strip_tags(m.group(2)) + m.group(3),
        xml_text,
    )


def _strip_tags(xml_text: str) -> str:
    """Remove HTML/XML formatting tags from xml text.

    :param xml_text: String with HTML/XML tags.
    :return:         String with HTML/XML tags removed.
    """
    return _HTML_TAG_REGEX.sub("", xml_text)


def _strip_white_space(text: str) -> str:
    """Replace runs of white space characters with one space.

    :param text: String with white space characters.
    :return:     One line string.
    """
    return _WHITESPACES_REGEX.sub(" ", text).strip()


def _is_list_attribute(multiplicity: str | None) -> bool:
    """Check if the multiplicity represents a list.

    :param multiplicity: Multiplicity string, e.g. 'M:0..n', 'M:1..2'.
    :return:             True if multiplicity defines a list, False otherwise.
    """
    if not multiplicity:
        return False
    return bool(_MULTIPLICITY_LIST_REGEX.match(multiplicity))


def _get_variable_name(label: str, class_name: str) -> str:
    """Get the name of the label used as variable name.

    Some label names are not allowed as name of a variable.
    Prevent collision of label and class_name (e.g. AvailabilitySchedule in profile AvailabilitySchedule).

    :param label:       Original label
    :param class_name:  Original class name
    :return:            Variable name
    """
    if label in ("switch", "IdentifiedObject", class_name):
        label += "_"
    return label


def _get_capitalized_variable_name(variable_name: str) -> str:
    """Get the variable name with upper case first character.

    Prevent collision of "Name" with "name" in IdentifiedObject, NameType, NamingAuthority.
    The capitalized variable name is used as name part of getter/setter in Java, and as exported Go identifier.

    :param variable_name:  Original variable name
    :return:               Capitalized variable name
    """
    if variable_name[0].islower():
        variable_name = variable_name[0].upper() + variable_name[1:]
    elif variable_name == "Name":
        variable_name += "_"
    return variable_name


def _get_capitalized_inverse_role(inverse_role: str | None) -> list[str]:
    """Get the inverse role name with upper case first character.

    :param inverse_role:  Original inverse role name
    :return:              Capitalized inverse role name as list with one element,
                          or empty list if there is no inverse role
    """
    if inverse_role and "." in inverse_role:
        inverse_class, inverse_label = inverse_role.split(".")
        return [_get_capitalized_variable_name(_get_variable_name(inverse_label, inverse_class))]
    return []
