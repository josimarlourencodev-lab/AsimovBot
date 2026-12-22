"""Agente leve para Pi Zero 2 W ou VPS."""

from __future__ import annotations

import json
import logging
import platform
import subprocess
import time
import urllib.error
import urllib.request
from urllib.parse import quote

from asimovbot import config
from asimovbot.collections import contains


class Edge:
    def __init__(self, cfg: dict) -> None:
        self.cfg = cfg
        self.timeout = cfg["timeouts"]["request_seconds"]

    def endpoint(self, route: str) -> str:
        return self.cfg["gateway_url"].rstrip("/") + route

    def post(self, route: str, value: dict) -> dict:
        body = json.dumps(value, ensure_ascii=False).encode("utf-8")
        request = urllib.request.Request(
            self.endpoint(route),
            data=body,
            headers={"Content-Type": "application/json"},
            method="POST",
        )
        with urllib.request.urlopen(request, timeout=self.timeout) as response:
            return json.loads(response.read().decode("utf-8"))

    def get(self, route: str) -> dict:
        with urllib.request.urlopen(self.endpoint(route), timeout=self.timeout) as response:
            return json.loads(response.read().decode("utf-8"))

    def register(self) -> None:
        try:
            self.post(self.cfg["routes"]["edge_register"], {"node_id": self.cfg["node_id"]})
        except (urllib.error.URLError, OSError) as error:
            logging.warning("registro falhou: %s", error)

    def next_task(self) -> dict | None:
        route = self.cfg["routes"]["edge_tasks"] + "?node=" + quote(self.cfg["node_id"])
        try:
            return self.get(route).get("task")
        except (urllib.error.URLError, OSError) as error:
            logging.warning("consulta de tarefas falhou: %s", error)
            return None

    def execute(self, task: dict) -> dict:
        answer = {"node_id": self.cfg["node_id"], "ok": False, "output": "", "error": ""}
        try:
            payload = json.loads(task.get("payload_json") or "{}")
        except json.JSONDecodeError as error:
            answer["error"] = str(error)
            return answer

        tool = payload.get("tool")
        reserved = self.cfg["tasks"]["reserved"]
        if tool == reserved["local_info"]:
            answer["ok"] = True
            answer["output"] = (
                f"hostname={platform.node()} os={platform.system()} arch={platform.machine()}"
            )
        elif tool == reserved["local_exec"]:
            self._run_command(payload.get("args", {}).get("command", ""), answer)
        else:
            answer["error"] = f"tool desconhecida: {tool}"
        return answer

    def _run_command(self, command: str, answer: dict) -> None:
        fields = command.split()
        if not fields or not contains(self.cfg["edge_allowlist"], fields[0]):
            answer["error"] = "comando não permitido"
            return
        completed = subprocess.run(fields, capture_output=True, text=True, timeout=self.timeout)
        answer["output"] = completed.stdout + completed.stderr
        if completed.returncode == 0:
            answer["ok"] = True
        else:
            answer["error"] = f"código de saída {completed.returncode}"

    def report(self, task_id: str, answer: dict) -> None:
        path = self.cfg["routes"]["edge_tasks_prefix"] + quote(task_id) + "/" + self.cfg["edge_result_suffix"]
        try:
            self.post(path, answer)
        except (urllib.error.URLError, OSError) as error:
            logging.warning("envio de resultado falhou: %s", error)


def main() -> None:
    logging.basicConfig(level=logging.INFO)
    cfg = config.load()
    agent = Edge(cfg)
    agent.register()
    while True:
        task = agent.next_task()
        if task:
            agent.report(task["id"], agent.execute(task))
        time.sleep(cfg["poll_ms"] / 1000)


if __name__ == "__main__":
    main()
