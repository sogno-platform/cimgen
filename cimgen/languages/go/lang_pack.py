# SPDX-FileCopyrightText: 2026 SOGNO
#
# SPDX-License-Identifier: Apache-2.0

import logging
from importlib.resources import files
from pathlib import Path

import chevron

logger = logging.getLogger(__name__)


# Setup called only once: make output directory, create base class, create profile class, etc.
# This just makes sure we have somewhere to write the classes.
# cgmes_profile_details contains index, names and uris for each profile.
# We don't use that here because we aren't exporting into separate profiles.
def setup(
    output_path: str, version: str, cgmes_profile_details: list[dict], namespaces: dict[str, str]
) -> None:  # NOSONAR
    _init_concrete_classes()
    dest_dir = Path(output_path)
    dest_dir.mkdir(parents=True, exist_ok=True)
    for file in dest_dir.glob("**/*.go"):
        file.unlink()
    _create_constants(dest_dir, version, namespaces)


# These are the files that are used to generate the go files.
struct_template_file = {"filename": "go_struct.mustache", "ext": ".go"}
type_alias_template_file = {"filename": "go_type_alias.mustache", "ext": ".go"}
enum_template_file = {"filename": "go_enum.mustache", "ext": ".go"}
constants_template_file = {"filename": "go_constants.mustache", "ext": ".go"}
struct_lists_template_file = {"filename": "go_classlist.mustache", "ext": ".go"}

_concrete_classes: list[str] = []


def get_base_class() -> str:
    return ""


def get_class_location(class_name: str, class_map: dict, version: str) -> str:  # NOSONAR
    return ""


# This is the function that runs the template.
def run_template(output_path: str, class_details: dict) -> None:
    # Add some attribute infos
    for attribute in class_details["attributes"]:
        attribute["capitalized_variable_name"] = _capitalized_variable_name(attribute["label"])
        attribute["lang_type"] = _lang_type(attribute)

    if class_details["is_a_primitive_class"]:
        return
    if class_details["is_a_datatype_class"]:
        class_details["lang_type"] = _datatype_lang_type()
        template = type_alias_template_file
    elif class_details["is_an_enum_class"]:
        template = enum_template_file
    else:
        template = struct_template_file
        if class_details["stereotype"] == "concrete":
            _add_concrete_class(class_details["class_name"])
    class_file = Path(output_path) / (class_details["class_name"] + template["ext"])
    _write_templated_file(class_file, class_details, template["filename"])


def _write_templated_file(class_file: Path, class_details: dict, template_filename: str) -> None:
    with class_file.open("w", newline="", encoding="utf-8") as file:
        templates = files("cimgen.languages.go.templates")
        with templates.joinpath(template_filename).open(encoding="utf-8") as f:
            args = {
                "data": class_details,
                "template": f,
            }
            output = chevron.render(**args)
        file.write(output)


def _create_constants(output_path: Path, version: str, namespaces: dict[str, str]) -> None:
    class_file = output_path / ("cim_constants" + constants_template_file["ext"])
    namespaces_list = [{"ns": ns, "uri": uri} for ns, uri in sorted(namespaces.items())]
    class_details = {"version": version, "namespaces": namespaces_list}
    _write_templated_file(class_file, class_details, constants_template_file["filename"])


def _capitalized_variable_name(label: str) -> str:
    """Get the name of the label used as variable name with upper case first character.

    Prevent collision of "Name" with "name" in IdentifiedObject, NameType, NamingAuthority.

    :param label:  Original label
    :return:       Capitalized variable name
    """
    if label[0].islower():
        label = label[0].upper() + label[1:]
    elif label == "Name":
        label += "_"
    return label


def _lang_type(attribute: dict) -> str:
    """Get the go type of the attribute.

    :param attribute:  Dictionary with information about an attribute of a class.
    :return:           Go type
    """
    if attribute["is_datatype_attribute"]:
        return _datatype_lang_type()
    if attribute["is_enum_attribute"]:
        return "string"
    if attribute["is_class_attribute"]:
        return "string"
    if attribute["is_list_attribute"]:
        return "[]string"
    # primitive attribute
    if attribute["attribute_class"] == "Integer":
        return "int"
    if attribute["attribute_class"] == "Boolean":
        return "bool"
    if attribute["attribute_class"] in ("Float", "Decimal"):
        return "float64"
    # primitive string attribute
    return "string"


def _datatype_lang_type() -> str:
    """Get the go type of datatypes.

    :return:  Go type
    """
    return "float64"


def _init_concrete_classes() -> None:
    _concrete_classes.clear()


def _add_concrete_class(class_name: str) -> None:
    _concrete_classes.append(class_name)


def _get_concrete_classes() -> list[str]:
    return sorted(_concrete_classes)


# The code below this line is used after the main cim_generate phase to generate cim_struct_lists.go.


def resolve_headers(path: str, version: str) -> None:  # NOSONAR
    classlist_file = Path(path) / ("cim_struct_lists" + struct_lists_template_file["ext"])
    _write_templated_file(classlist_file, {"classes": _get_concrete_classes()}, struct_lists_template_file["filename"])
