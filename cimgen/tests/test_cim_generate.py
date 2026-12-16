# SPDX-FileCopyrightText: 2026 SOGNO
#
# SPDX-License-Identifier: Apache-2.0

import base64
import hashlib
from pathlib import Path
from types import ModuleType

from cimgen.cimgen import cim_generate
from cimgen.languages.go import lang_pack as go_lang_pack
from cimgen.languages.java import lang_pack as java_lang_pack

CGMES2 = "cgmes_v2_4_15"
CGMES3 = "cgmes_v3_0_0"
CGMES2_SCHEMA = "cgmes-application-profiles-library/CGMES/PastReleases/v2-4/Original/RDFS/*.rdf"
CGMES3_SCHEMA = "cgmes-application-profiles-library/CGMES/CurrentRelease/RDFS/*.rdf"


def test_cim_generate_go_cgmes2(tmp_path: Path) -> None:
    generate(tmp_path, go_lang_pack, CGMES2, CGMES2_SCHEMA, "h1:iRYj2pdWhaBTuagE+Z6vNbOL+9iJDyLLwsR+0031enM=")


def test_cim_generate_go_cgmes3(tmp_path: Path) -> None:
    generate(tmp_path, go_lang_pack, CGMES3, CGMES3_SCHEMA, "h1:rw1AOILg7xegHU3DXKWs4UwTUaHWOCWB9TDZrvpUVc4=")


def test_cim_generate_java_cgmes2(tmp_path: Path) -> None:
    generate(tmp_path, java_lang_pack, CGMES2, CGMES2_SCHEMA, "h1:i/63MhDAWvuMKnZQS02gVGPcXn7cbj7SgPzHSFtUuAY=")


def test_cim_generate_java_cgmes3(tmp_path: Path) -> None:
    generate(tmp_path, java_lang_pack, CGMES3, CGMES3_SCHEMA, "h1:pMLFZV8r+ArEzTKyzqc5JXks1omTLj4FIRYDgPJSUnA=")


def generate(tmp_path: Path, lang_pack: ModuleType, version: str, schema: str, expected_hash: str) -> None:
    """
    CIM code generation test
    """
    output_path = tmp_path
    print(f"Schema: {schema}")
    print(f"Generated source files in: {output_path}")

    cim_generate(schema, str(output_path), version, lang_pack)

    # Test directory hash
    dir_hash = compute_dirhash_h1(output_path)
    assert dir_hash == expected_hash


def compute_dirhash_h1(dir: Path) -> str:
    """
    Python implementatation of Go's dirhash.Hash1 (golang.org/x/mod/sumdb/dirhash)
    """
    files_dict: dict[str, Path] = {}
    for file in dir.rglob("*"):
        if file.is_file():
            rel_path: str = str(file.relative_to(dir).as_posix())
            files_dict[rel_path] = file

    lines: list[str] = []
    for rel_path, file in sorted(files_dict.items()):
        content = file.read_bytes()
        hash = hashlib.sha256(content).hexdigest()
        lines.append(f"{hash}  {rel_path}\n")

    summary = "".join(lines).encode("utf-8")
    top_hash = base64.b64encode(hashlib.sha256(summary).digest()).decode("ascii")
    return f"h1:{top_hash}"
