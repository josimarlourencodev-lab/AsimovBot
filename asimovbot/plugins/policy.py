"""Filtro de exposição de ferramentas conforme tool_policy."""

from __future__ import annotations

from asimovbot.collections import contains


def exposed_tools(descriptors: list[dict], manifest: dict | None, cfg: dict) -> list[dict]:
    return [item for item in descriptors if can_expose(item, manifest, cfg)]


def can_expose(descriptor: dict, manifest: dict | None, cfg: dict) -> bool:
    policy = cfg["tool_policy"]
    name = descriptor["name"]
    if contains(policy["deny"], name):
        return False
    if manifest is not None:
        declared = manifest.get("contracts", {}).get("tools", [])
        if not contains(declared, name):
            return False
    if policy["allow"] and not contains(policy["allow"], name):
        return False
    if descriptor.get("optional") and not policy["optional_allow"]:
        return False
    return True
