"""Aprendizado por repetição de sequências de ferramentas."""

from __future__ import annotations

import json
import threading
from pathlib import Path


class Skills:
    def __init__(self, path: str | Path, cfg: dict) -> None:
        self.path = Path(path)
        self.cfg = cfg["learning"]
        self.prompt = cfg["prompt"]
        self._lock = threading.Lock()
        self.items: list[dict] = self._load()
        self.history: list[list[str]] = []

    def _load(self) -> list[dict]:
        if not self.path.exists():
            return []
        try:
            return json.loads(self.path.read_text(encoding="utf-8"))
        except json.JSONDecodeError:
            return []

    def record(self, sequence: list[str]) -> str:
        with self._lock:
            if len(sequence) < self.cfg["min_steps"]:
                return ""
            self.history.append(list(sequence))
            repetitions = sum(1 for item in self.history if item == sequence)
            if repetitions < self.cfg["repeat_threshold"]:
                return ""

            for item in self.items:
                if item["steps"] == sequence:
                    item["uses"] += 1
                    self._save()
                    return item["name"]

            raw_name = self.cfg["auto_prefix"] + self.cfg["name_separator"].join(sequence)
            name = raw_name[: self.cfg["name_max_chars"]]
            self.items.append({"name": name, "steps": list(sequence), "uses": repetitions})
            self._save()
            return name

    def context(self) -> str:
        with self._lock:
            if not self.items:
                return self.prompt["no_skills"]
            lines = [self.prompt["skills_header"]]
            limit = self.cfg["context_limit"] or len(self.items)
            for item in self.items[:limit]:
                steps = self.cfg["step_separator"].join(item["steps"])
                lines.append(f"{self.prompt['skill_bullet']}{item['name']}{self.cfg['step_separator']}{steps}\n")
            return "".join(lines)

    def all(self) -> list[dict]:
        with self._lock:
            return [dict(item) for item in self.items]

    def create(self, name: str, steps: list[str]) -> dict:
        with self._lock:
            item = {"name": name, "steps": list(steps), "uses": 0}
            self.items.append(item)
            self._save()
            return dict(item)

    def apply(self, name: str) -> list[str] | None:
        with self._lock:
            for item in self.items:
                if item["name"] == name:
                    return list(item["steps"])
            return None

    def _save(self) -> None:
        self.path.parent.mkdir(parents=True, exist_ok=True)
        self.path.write_text(
            json.dumps(self.items, ensure_ascii=False, indent=2) + "\n",
            encoding="utf-8",
        )
