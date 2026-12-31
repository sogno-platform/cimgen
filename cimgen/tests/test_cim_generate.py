# SPDX-FileCopyrightText: 2026 SOGNO
#
# SPDX-License-Identifier: Apache-2.0

import base64
import hashlib
import os
from pathlib import Path
from types import ModuleType

import pytest

from cimgen.cimgen import cim_generate
from cimgen.languages.go import lang_pack as go_lang_pack
from cimgen.languages.java import lang_pack as java_lang_pack

TEST_DIR = Path(__file__).parent
CGMES2 = "cgmes_v2_4_15"
CGMES3 = "cgmes_v3_0_0"
CGMES2_SCHEMA = "../../cgmes-application-profiles-library/CGMES/PastReleases/v2-4/Original/RDFS/*.rdf"
CGMES3_SCHEMA = "../../cgmes-application-profiles-library/CGMES/CurrentRelease/RDFS/*.rdf"


@pytest.mark.parametrize(
    "lang_pack, version, schema, expected_hash",
    [
        (go_lang_pack, CGMES2, CGMES2_SCHEMA, "h1:CxewZkO7yhbxlKrKZDS0Gobcfv0J2iw1LeSjF8wDDcY="),
        (go_lang_pack, CGMES3, CGMES3_SCHEMA, "h1:VgSwzOxFbLAR7kXnWcMVI60tZq3tUhqujVMqIq5GClI="),
        (java_lang_pack, CGMES2, CGMES2_SCHEMA, "h1:bJ+Rlz5PizXVgNrfPxpr9C+fM4Xs9mE9DWdG+bPPc4o="),
        (java_lang_pack, CGMES3, CGMES3_SCHEMA, "h1:4tk15exwLuE4hhGpIgW2E/oGjyqpUEb9HDKV0GgrBPQ="),
    ],
)
def test_generate(tmp_path: Path, lang_pack: ModuleType, version: str, schema: str, expected_hash: str) -> None:
    _generate(tmp_path, lang_pack, version, _rel_path(schema), expected_hash)


def _generate(output_path: Path, lang_pack: ModuleType, version: str, schema: Path, expected_hash: str) -> None:
    """CIM code generation test"""
    print(f"Schema pattern: {schema}")
    print(f"Generated source files in: {output_path}")

    cim_generate(str(schema), str(output_path), version, lang_pack)

    # Test directory hash
    dir_hash = _compute_dirhash_h1(output_path)
    assert dir_hash == expected_hash


def _rel_path(path: str) -> Path:
    """Get the relative path to the current directory for a path relative to this test file.

    :param path:  Path relative to this test file
    :return:      Path relative to the current directory
    """
    return Path(os.path.relpath(TEST_DIR / path, "."))


def _compute_dirhash_h1(dir: Path) -> str:
    """Python implementatation of Go's dirhash.Hash1 (golang.org/x/mod/sumdb/dirhash)

    :param dir:  Directory, for which the hash has to be computed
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
