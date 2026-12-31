# SPDX-FileCopyrightText: 2026 SOGNO
#
# SPDX-License-Identifier: Apache-2.0

import logging
import os

import pytest


def pytest_configure(config: pytest.Config) -> None:
    env_level = os.getenv("CIMGEN_LOG_LEVEL") or os.getenv("LOG_LEVEL")
    if env_level:
        level_name = env_level.upper()
        if not getattr(logging, level_name, None):
            level_name = "INFO"
        config.option.log_level = level_name
        config.option.log_cli_level = level_name
        config.option.log_cli = True
