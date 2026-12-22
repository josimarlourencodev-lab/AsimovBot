"""Leitura e validação de openclaw.plugin.json e hybrid.plugin.json."""

from __future__ import annotations

import json
from pathlib import Path

from asimovbot.collections import contains


def load_runtime(dir_path: Path, cfg: dict) -> dict | None:
    path = dir_path / cfg["plugin"]["manifest_file"]
    if not path.exists():
        return None
    manifest = json.loads(path.read_text(encoding="utf-8"))
    apply_defaults(manifest, cfg)
    return manifest


def apply_defaults(manifest: dict, cfg: dict) -> None:
    plugin = cfg["plugin"]
    manifest.setdefault("id", plugin["default_id"])
    manifest.setdefault("kind", plugin["kind_python"])
    manifest.setdefault("manifest", plugin["openclaw_manifest_file"])
    manifest.setdefault("args", [])


def load_openclaw(dir_path: Path, filename: str, cfg: dict) -> dict | None:
    path = dir_path / filename
    if not path.exists():
        return None
    manifest = json.loads(path.read_text(encoding="utf-8"))
    if not manifest.get("id"):
        raise ValueError("id obrigatório no manifesto OpenClaw")
    if manifest.get("configSchema") is None:
        raise ValueError("configSchema obrigatório no manifesto OpenClaw")
    if contains(cfg["plugin"]["reserved_ids"], manifest["id"]):
        raise ValueError(f"id reservado: {manifest['id']}")
    return manifest


def validate_declared(runtime_names: list[str], manifest: dict | None) -> None:
    if manifest is None:
        return
    declared = manifest.get("contracts", {}).get("tools", [])
    for name in declared:
        if name not in runtime_names:
            raise ValueError(f"tool declarada sem implementação: {name}")
    for name in runtime_names:
        if name not in declared:
            raise ValueError(f"tool não declarada no manifesto: {name}")


def tool_names(descriptors: list[dict]) -> list[str]:
    return [descriptor["name"] for descriptor in descriptors]
