"""Plugin Python de exemplo: responde tools/list e tools/call por JSON-RPC."""

from __future__ import annotations

import json
import sys

from asimovbot import config, protocol


def tools() -> list[dict]:
    return [protocol.new_tool("echo", "Tool echo (OpenClaw)")]


def call(params: dict) -> dict:
    name = params.get("name")
    if name != tools()[0]["name"]:
        return protocol.error_result(f"tool desconhecida: {name}")
    arguments = params.get("arguments") or {}
    return protocol.text_result(str(arguments.get("input", "")))


def main() -> None:
    cfg = config.load()
    for line in sys.stdin:
        try:
            request = json.loads(line)
        except json.JSONDecodeError:
            continue
        method = request.get("method")
        if method == cfg["methods"]["tools_list"]:
            result = {"tools": tools()}
        elif method == cfg["methods"]["tools_call"]:
            result = call(request.get("params") or {})
        else:
            continue
        response = {"jsonrpc": "2.0", "id": request.get("id"), "result": result}
        sys.stdout.write(protocol.encode(response) + "\n")
        sys.stdout.flush()


if __name__ == "__main__":
    main()
