"""Adaptadores Python nativos e MCP sobre JSON-RPC por stdio."""

from __future__ import annotations

import os
from typing import Any

from asimovbot import config, protocol
from asimovbot.plugins import namespace
from asimovbot.rpcline import RpcLine


class Provider:
    def __init__(self, client: RpcLine, runtime: dict, descriptors: list[dict], remote_names: dict | None = None) -> None:
        self.client = client
        self.runtime = runtime
        self.descriptors = sorted(descriptors, key=lambda item: item["name"])
        self.remote_names = remote_names or {}

    @classmethod
    def start_python(cls, runtime: dict, command: str, cfg: dict) -> "Provider":
        client = RpcLine(_build_command(command, runtime), env=_child_env())
        try:
            listed = client.call(cfg["methods"]["tools_list"], {}) or {}
        except Exception:
            client.close()
            raise
        return cls(client, runtime, listed.get("tools", []))

    @classmethod
    def start_mcp(cls, runtime: dict, command: str, cfg: dict) -> "Provider":
        client = RpcLine(_build_command(command, runtime), env=_child_env())
        mcp = cfg["mcp"]
        init_params = {
            "protocolVersion": mcp["protocol_version"],
            "capabilities": {},
            "clientInfo": {"name": mcp["client_name"], "version": mcp["client_version"]},
        }
        try:
            client.call(cfg["methods"]["initialize"], init_params)
            client.notify(cfg["methods"]["initialized_notification"], {})
            listed = client.call(cfg["methods"]["tools_list"], {}) or {}
        except Exception:
            client.close()
            raise

        used: dict[str, int] = {}
        remote_names: dict[str, str] = {}
        tools = []
        for descriptor in listed.get("tools", []):
            original = descriptor["name"]
            exposed = namespace.unique_name(namespace.mcp_tool_name(runtime["id"], original, cfg), used)
            descriptor = dict(descriptor)
            descriptor["name"] = exposed
            remote_names[exposed] = original
            tools.append(descriptor)
        return cls(client, runtime, tools, remote_names)

    def call(self, name: str, arguments: Any, cfg: dict) -> dict:
        remote = self.remote_names.get(name, name)
        result = self.client.call(cfg["methods"]["tools_call"], {"name": remote, "arguments": arguments})
        return result or protocol.text_result("")

    def close(self) -> None:
        self.client.close()


def _build_command(command: str, runtime: dict) -> list[str]:
    return [command, *runtime.get("args", [])]


def _child_env() -> dict:
    env = os.environ.copy()
    existing = env.get("PYTHONPATH", "")
    root = str(config.PROJECT_ROOT)
    env["PYTHONPATH"] = root if not existing else root + os.pathsep + existing
    return env


def apply_metadata(descriptors: list[dict], openclaw: dict | None, cfg: dict) -> list[dict]:
    if openclaw is None:
        return descriptors
    policy = cfg["tool_policy"]
    metadata_map = openclaw.get("toolMetadata", {})
    result = []
    for descriptor in descriptors:
        name = descriptor["name"]
        metadata = dict(metadata_map.get(name, {}))
        if not metadata.get("loading"):
            metadata["loading"] = policy["default_loading"]
        if name not in metadata_map:
            metadata["replaySafe"] = policy["default_replay_safe"]
        result.append(protocol.new_openclaw_tool(
            name,
            descriptor.get("description", ""),
            protocol.schema(descriptor),
            metadata,
        ))
    return result
