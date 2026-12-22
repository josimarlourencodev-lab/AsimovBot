"""Namespace <servidor>__<tool> para ferramentas MCP."""

from __future__ import annotations


def mcp_tool_name(server: str, tool: str, cfg: dict) -> str:
    mcp = cfg["mcp"]
    separator = mcp["namespace_separator"]
    prefix = sanitize(server, cfg)[: mcp["prefix_max_chars"]]
    name = prefix + separator + sanitize(tool, cfg)
    if len(name) > mcp["name_max_chars"]:
        name = name[: mcp["name_max_chars"]]
    return name or mcp["invalid_replacement"]


def unique_name(name: str, used: dict[str, int]) -> str:
    if name not in used:
        used[name] = 0
        return name
    used[name] += 1
    return f"{name}{used[name]}"


def sanitize(value: str, cfg: dict) -> str:
    replacement = cfg["mcp"]["invalid_replacement"]
    result = "".join(char if char.isascii() and (char.isalnum() or char in "_-") else replacement for char in value)
    return result or replacement
