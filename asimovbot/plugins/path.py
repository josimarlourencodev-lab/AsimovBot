"""Resolução do comando que inicia um adaptador."""

from __future__ import annotations

import shutil
import sys
from pathlib import Path


def resolve_command(dir_path: Path, command: str) -> str:
    """Usa o interpretador atual quando command está vazio."""
    if not command:
        return sys.executable
    candidate = Path(command)
    if not candidate.is_absolute():
        local = dir_path / candidate
        if local.exists():
            candidate = local
    return shutil.which(str(candidate)) or str(candidate)
