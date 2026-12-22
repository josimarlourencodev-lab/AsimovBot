"""Carrega plugins, aplica policy e despacha chamadas de tools."""

from __future__ import annotations

from pathlib import Path
from typing import Any

from asimovbot import protocol
from asimovbot.plugins import manifest as manifest_mod
from asimovbot.plugins import path as path_mod
from asimovbot.plugins import policy, provider


class Manager:
    def __init__(self, cfg: dict) -> None:
        self.cfg = cfg
        self.providers: list[provider.Provider] = []
        self.registry: dict[str, provider.Provider] = {}
        self.owners: dict[str, str] = {}
        self.descriptors: list[dict] = []

    def load(self) -> None:
        root = Path(self.cfg["plugin_dir"])
        if not root.exists():
            return
        pattern = self.cfg["plugin"]["manifest_file"]
        for path in sorted(root.rglob(pattern)):
            self._load_one(path.parent)

        self.descriptors.sort(key=lambda item: item["name"])

    def _load_one(self, directory: Path) -> None:
        runtime = manifest_mod.load_runtime(directory, self.cfg)
        if runtime is None:
            return
        plugin_id = runtime["id"]
        openclaw = manifest_mod.load_openclaw(directory, runtime["manifest"], self.cfg)
        if not _on_startup(runtime, openclaw):
            return

        command = path_mod.resolve_command(directory, runtime.get("command", ""))
        if runtime["kind"] == self.cfg["plugin"]["kind_mcp"]:
            instance = provider.Provider.start_mcp(runtime, command, self.cfg)
        else:
            instance = provider.Provider.start_python(runtime, command, self.cfg)

        instance.descriptors = provider.apply_metadata(instance.descriptors, openclaw, self.cfg)
        runtime_names = manifest_mod.tool_names(instance.descriptors)
        try:
            manifest_mod.validate_declared(runtime_names, openclaw)
        except ValueError:
            instance.close()
            raise

        self.providers.append(instance)
        for descriptor in policy.exposed_tools(instance.descriptors, openclaw, self.cfg):
            name = descriptor["name"]
            if name in self.registry:
                continue
            self.registry[name] = instance
            self.owners[name] = plugin_id
            self.descriptors.append(descriptor)

    def tools(self) -> list[dict]:
        return list(self.descriptors)

    def call(self, name: str, arguments: Any) -> dict:
        instance = self.registry.get(name)
        if instance is None:
            raise KeyError(f"tool não encontrada: {name}")
        return instance.call(name, arguments, self.cfg)

    def owner(self, name: str) -> str:
        return self.owners.get(name, "")

    def close(self) -> None:
        for instance in self.providers:
            instance.close()


def _on_startup(runtime: dict, openclaw: dict | None) -> bool:
    if runtime.get("activation", {}).get("onStartup"):
        return True
    return bool(openclaw and openclaw.get("activation", {}).get("onStartup"))
