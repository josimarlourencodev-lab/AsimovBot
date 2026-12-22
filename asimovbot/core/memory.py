"""Memória persistente em JSONL com recuperação por palavras em comum."""

from __future__ import annotations

import json
import threading
import time
import unicodedata
from pathlib import Path

from asimovbot.collections import contains


class Memory:
    def __init__(self, path: str | Path) -> None:
        self.path = Path(path)
        self._lock = threading.Lock()
        self.items: list[dict] = self._load()

    def _load(self) -> list[dict]:
        if not self.path.exists():
            return []
        items = []
        for line in self.path.read_text(encoding="utf-8").splitlines():
            try:
                items.append(json.loads(line))
            except json.JSONDecodeError:
                continue
        return items

    def remember(self, role: str, text: str, session: str) -> None:
        item = {"role": role, "text": text, "session": session, "ts": int(time.time())}
        with self._lock:
            self.items.append(item)
            self.path.parent.mkdir(parents=True, exist_ok=True)
            with self.path.open("a", encoding="utf-8") as file:
                file.write(json.dumps(item, ensure_ascii=False) + "\n")

    def recall(self, query: str, limit: int) -> list[dict]:
        query_words = words(query)
        with self._lock:
            scored = []
            for item in self.items:
                score = 1
                if query_words:
                    item_words = words(str(item.get("text", "")))
                    score = sum(1 for word in query_words if contains(item_words, word))
                scored.append((score, int(item.get("ts", 0)), item))
        scored.sort(key=lambda entry: (-entry[0], entry[1]))
        if limit <= 0:
            limit = len(scored)
        return [entry[2] for entry in scored[:limit]]


def words(text: str) -> list[str]:
    normalized = unicodedata.normalize("NFKD", text.lower())
    normalized = "".join(char for char in normalized if not unicodedata.combining(char))
    result: list[str] = []
    current: list[str] = []
    for char in normalized + " ":
        if char.isalnum():
            current.append(char)
        elif current:
            result.append("".join(current))
            current = []
    return result
