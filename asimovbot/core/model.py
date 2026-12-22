"""Cliente HTTP para APIs compatíveis com o formato de chat da OpenAI."""

from __future__ import annotations

import json
import urllib.error
import urllib.request


class Model:
    def __init__(self, cfg: dict) -> None:
        self.cfg = cfg["model"]
        self.timeout = cfg["timeouts"]["request_seconds"]

    def chat(self, messages: list[dict], tools: list[dict]) -> dict:
        body = {
            "model": self.cfg["name"],
            "messages": messages,
            "tools": tools,
            "tool_choice": self.cfg["tool_choice"],
            "temperature": self.cfg["temperature"],
        }
        address = self.cfg["base_url"].rstrip("/") + self.cfg["chat_path"]
        request = urllib.request.Request(
            address,
            data=json.dumps(body, ensure_ascii=False).encode("utf-8"),
            headers={"Content-Type": "application/json"},
            method="POST",
        )
        if self.cfg["api_key"]:
            request.add_header("Authorization", f"{self.cfg['auth_scheme']} {self.cfg['api_key']}")

        try:
            with urllib.request.urlopen(request, timeout=self.timeout) as response:
                decoded = json.loads(response.read().decode("utf-8"))
        except urllib.error.HTTPError as error:
            raise RuntimeError(f"modelo respondeu {error.code}") from error

        choices = decoded.get("choices", [])
        if not choices:
            raise RuntimeError("modelo não devolveu choices")
        return choices[0]["message"]
