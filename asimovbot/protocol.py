"""Descritores de ferramentas e mensagens JSON-RPC 2.0."""

from __future__ import annotations

import json
from typing import Any

METADATA_FIELDS = (
    "optional",
    "sideEffecting",
    "replaySafe",
    "loading",
    "workspaceAccess",
    "policyOperations",
)


def default_schema() -> dict:
    return {"type": "object"}


def schema(descriptor: dict) -> dict:
    """Normaliza parameters (OpenClaw) e inputSchema (MCP)."""
    return descriptor.get("parameters") or descriptor.get("inputSchema") or default_schema()


def new_request(id_: int, method: str, params: Any = None) -> dict:
    return {"jsonrpc": "2.0", "id": id_, "method": method, "params": params if params is not None else {}}


def new_notification(method: str, params: Any = None) -> dict:
    return {"jsonrpc": "2.0", "method": method, "params": params if params is not None else {}}


def new_tool(name: str, description: str, parameters: dict | None = None) -> dict:
    return {
        "name": name,
        "description": description,
        "parameters": parameters or default_schema(),
    }


def new_openclaw_tool(name: str, description: str, parameters: dict | None, metadata: dict) -> dict:
    tool = new_tool(name, description, parameters)
    for field in METADATA_FIELDS:
        value = metadata.get(field)
        if value:
            tool[field] = value
    return tool


def text_result(text: str) -> dict:
    return {"content": [{"type": "text", "text": text}], "isError": False}


def error_result(message: str) -> dict:
    return {"content": [{"type": "text", "text": message}], "isError": True}


def encode(message: dict) -> str:
    return json.dumps(message, ensure_ascii=False)
