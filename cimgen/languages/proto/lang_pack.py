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
    dest_dir = Path(output_path)
    dest_dir.mkdir(parents=True, exist_ok=True)
    for file in dest_dir.glob("**/*.proto"):
        file.unlink()


# These are the files that are used to generate the proto files.
struct_template_file = {"filename": "proto_struct.mustache", "ext": ".proto"}
enum_template_file = {"filename": "proto_enum.mustache", "ext": ".proto"}


def get_base_class() -> str:
    return ""


def get_class_location(class_name: str, class_map: dict, version: str) -> str:  # NOSONAR
    return ""


# This is the function that runs the template.
def run_template(output_path: str, class_details: dict) -> None:
    # Add some attribute infos
    field_tag = 1 if class_details["subclass_of"] else 0
    for attribute in class_details["attributes"]:
        field_tag += 1
        attribute["field_tag"] = field_tag
        attribute["lang_type"] = _lang_type(attribute)

    if class_details["is_a_primitive_class"] or class_details["is_a_datatype_class"]:
        return
    if class_details["is_an_enum_class"]:
        template = enum_template_file
        _set_proto_enum_values(class_details["enum_instances"])
    else:
        template = struct_template_file
        class_details["proto_imports"] = _get_proto_imports(class_details["attributes"])
    class_file = Path(output_path) / (class_details["class_name"] + template["ext"])
    _write_templated_file(class_file, class_details, template["filename"])


def _write_templated_file(class_file: Path, class_details: dict, template_filename: str) -> None:
    with class_file.open("w", newline="", encoding="utf-8") as file:
        templates = files("cimgen.languages.proto.templates")
        with templates.joinpath(template_filename).open(encoding="utf-8") as f:
            args = {
                "data": class_details,
                "template": f,
            }
            output = chevron.render(**args)
        file.write(output)


def _get_proto_imports(attributes: list[dict]) -> list[str]:
    """Get list of imports for protobuf.

    :param attributes:  List of infos about attributes
    :return:            List of imports
    """
    class_set = set()
    for attribute in attributes:
        if attribute["is_used"] and attribute["is_enum_attribute"]:
            class_set.add(attribute["attribute_class"])
    return sorted(class_set)


def _set_proto_enum_values(enum_instances: list[dict]) -> None:
    """Set enum values for protobuf.

    Append _u to enum values if they only differ in case from each other to avoid conflicts.

    :param enum_instances:  List of infos about enum values
    """
    lower_case_map: dict[str, list[dict]] = {}
    for instance in enum_instances:
        instance["proto_enum_value"] = instance["label"]
        lower = instance["label"].lower()
        lower_case_map.setdefault(lower, []).append(instance)

    for instances in lower_case_map.values():
        if len(instances) > 1:
            for instance in instances:
                if instance["label"].upper() == instance["label"]:
                    instance["proto_enum_value"] += "_u"


def _lang_type(attribute: dict) -> str:
    """Get the proto type of the attribute.

    :param attribute:  Dictionary with information about an attribute of a class.
    :return:           Proto type
    """
    if attribute["is_datatype_attribute"]:
        return "double"
    if attribute["is_enum_attribute"]:
        return attribute["attribute_class"]
    if attribute["is_class_attribute"]:
        return "string"
    if attribute["is_list_attribute"]:
        return "string"
    # primitive attribute
    if attribute["attribute_class"] == "Integer":
        return "int64"
    if attribute["attribute_class"] == "Boolean":
        return "bool"
    if attribute["attribute_class"] in ("Float", "Decimal"):
        return "double"
    # primitive string attribute
    return "string"


def resolve_headers(path: str, version: str) -> None:  # NOSONAR
    pass
