"""Loop recall -> modelo -> tools -> remember."""

from __future__ import annotations

import threading
from pathlib import Path

from asimovbot import protocol
from asimovbot.core.memory import Memory
from asimovbot.core.model import Model
from asimovbot.core.skills import Skills
from asimovbot.core.tools import to_model_tools, tool_result_json


class Engine:
    def __init__(self, cfg: dict, runner) -> None:
        self.cfg = cfg
        self.runner = runner
        self._lock = threading.Lock()
        data_dir = Path(cfg["data_dir"])
        self.memory = Memory(data_dir / cfg["data_files"]["memory"])
        self.skills = Skills(data_dir / cfg["data_files"]["skills"], cfg)
        self.model = Model(cfg)

    def run(self, request: dict) -> dict:
        with self._lock:
            session = request.get("session_id") or self.cfg["session_default"]
            prompt = request.get("input", "")
            max_steps = request.get("max_steps") or self.cfg["max_steps"]
            roles = self.cfg["roles"]

            messages = [
                {"role": roles["assistant"], "content": self._system_prompt(prompt)},
                {"role": roles["user"], "content": prompt},
            ]
            used: list[str] = []
            answer = ""

            for _ in range(max_steps):
                message = self.model.chat(messages, to_model_tools(self.runner.tools()))
                calls = message.get("tool_calls") or []
                if not calls:
                    answer = message.get("content", "")
                    break
                messages.append(message)
                for call in calls:
                    function = call.get("function", {})
                    name = function.get("name", "")
                    arguments = function.get("arguments", "{}")
                    used.append(name)
                    try:
                        result = self.runner.call(name, arguments)
                    except Exception as error:
                        result = protocol.error_result(str(error))
                    messages.append({
                        "role": "tool",
                        "tool_call_id": call.get("id", ""),
                        "content": tool_result_json(result),
                    })

            self.memory.remember(roles["user"], prompt, session)
            self.memory.remember(roles["assistant"], answer, session)
            return {
                "session_id": session,
                "output": answer,
                "steps": len(used),
                "tools": used,
                "skill": self.skills.record(used),
            }

    def _system_prompt(self, input_text: str) -> str:
        prompt = self.cfg["prompt"]
        lines = [prompt["system"], "", prompt["memory_prefix"]]
        for item in self.memory.recall(input_text, self.cfg["learning"]["memory_limit"]):
            lines.append(str(item.get("text", "")))
        lines.extend(["", self.skills.context()])
        return "\n".join(lines)

    def remember(self, role: str, text: str, session: str) -> None:
        self.memory.remember(role, text, session)

    def recall(self, query: str, limit: int) -> list[dict]:
        return self.memory.recall(query, limit)

    def skills_all(self) -> list[dict]:
        return self.skills.all()

    def create_skill(self, name: str, steps: list[str]) -> dict:
        return self.skills.create(name, steps)

    def apply_skill(self, name: str) -> list[str] | None:
        return self.skills.apply(name)
