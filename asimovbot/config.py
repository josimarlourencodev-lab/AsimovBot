"""Única fonte de padrões: defaults.json embutido no pacote."""

from __future__ import annotations

import json
import os
from pathlib import Path

PACKAGE_ROOT = Path(__file__).resolve().parent
PROJECT_ROOT = PACKAGE_ROOT.parent
DEFAULTS_FILE = PACKAGE_ROOT / "defaults.json"


def load() -> dict:
    """Carrega os padrões e aplica as variáveis de ambiente permitidas."""
    cfg = json.loads(DEFAULTS_FILE.read_text(encoding="utf-8"))
    cfg["listen"] = env_str("LISTEN", cfg["listen"])
    cfg["data_dir"] = env_str("DATA_DIR", cfg["data_dir"])
    cfg["plugin_dir"] = env_str("PLUGIN_DIR", cfg["plugin_dir"])
    cfg["gateway_url"] = env_str("GATEWAY_URL", cfg["gateway_url"])
    cfg["node_id"] = env_str("NODE_ID", cfg["node_id"])
    cfg["token"] = env_str("TOKEN", cfg["token"])
    cfg["max_steps"] = env_int("MAX_STEPS", cfg["max_steps"])
    cfg["poll_ms"] = env_int("POLL_MS", cfg["poll_ms"])
    cfg["edge_allowlist"] = env_list("EDGE_ALLOWLIST", cfg["edge_allowlist"])
    cfg["model"]["base_url"] = env_str("MODEL_BASE_URL", cfg["model"]["base_url"])
    cfg["model"]["api_key"] = env_str("MODEL_API_KEY", cfg["model"]["api_key"])
    cfg["model"]["name"] = env_str("MODEL_NAME", cfg["model"]["name"])
    return cfg


def env_str(key: str, default: str) -> str:
    return os.environ.get(key) or default


def env_int(key: str, default: int) -> int:
    value = os.environ.get(key, "")
    try:
        return int(value) if value else default
    except ValueError:
        return default


def env_list(key: str, default: list[str]) -> list[str]:
    value = os.environ.get(key, "")
    if not value:
        return default
    items = [part.strip() for part in value.split(",") if part.strip()]
    return items or default
