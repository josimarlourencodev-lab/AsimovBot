"""Conversão de descritores para o formato de ferramentas do modelo."""

from __future__ import annotations

import json

from asimovbot import protocol


def to_model_tools(descriptors: list[dict]) -> list[dict]:
    result = []
    for descriptor in descriptors:
        result.append({
            "type": "function",
            "function": {
                "name": descriptor["name"],
                "description": descriptor.get("description", ""),
                "parameters": protocol.schema(descriptor),
            },
        })
    return result


def tool_result_json(result: dict) -> str:
    return json.dumps(result, ensure_ascii=False)
