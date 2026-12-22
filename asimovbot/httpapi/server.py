"""API HTTP (WSGI): rotas, autenticação e fila de tarefas edge."""

from __future__ import annotations

import json
import threading
from typing import Any
from urllib.parse import parse_qs

from asimovbot.agui.agui import AGUI


class Server:
    def __init__(self, cfg: dict, engine, manager) -> None:
        self.cfg = cfg
        self.engine = engine
        self.manager = manager
        self.agui = AGUI(EngineRunner(engine), cfg)
        self._lock = threading.Lock()
        self._seq = 0
        self._tasks: dict[str, dict] = {}
        self._results: dict[str, dict] = {}
        self._nodes: set[str] = set()

    def __call__(self, environ: dict, start_response):
        method = environ["REQUEST_METHOD"]
        path = environ["PATH_INFO"]
        if self.cfg["token"]:
            expected = f"{self.cfg['model']['auth_scheme']} {self.cfg['token']}"
            if environ.get("HTTP_AUTHORIZATION") != expected:
                return _respond(start_response, "401 Unauthorized", {"error": "unauthorized"})

        routes = self.cfg["routes"]
        if path.startswith(routes["edge_tasks_prefix"]):
            return self._task_result(method, path, environ, start_response)
        if path.startswith(routes["result_prefix"]):
            return self._get_result(method, path, start_response)
        if path == routes["agui"]:
            return self._agui(method, environ, start_response)

        table = {
            (("GET",), routes["health"]): self._health,
            (("POST",), routes["run"]): self._run,
            (("POST",), routes["webhook"]): self._webhook,
            (("GET",), routes["tools"]): self._tools,
            (("POST",), routes["tools_call"]): self._call_tool,
            (("POST",), routes["memory_remember"]): self._remember,
            (("GET",), routes["memory_recall"]): self._recall,
            (("GET",), routes["skills"]): self._skills,
            (("POST",), routes["skills_create"]): self._create_skill,
            (("POST",), routes["skills_apply"]): self._apply_skill,
            (("POST",), routes["edge_register"]): self._register_edge,
            (("GET", "POST"), routes["edge_tasks"]): self._edge_tasks,
        }
        for (methods, route), handler in table.items():
            if path == route:
                if method not in methods:
                    return _error(start_response, "405 Method Not Allowed", "method not allowed")
                return self._safe(handler, environ, start_response)
        return _error(start_response, "404 Not Found", "rota não encontrada")

    def _safe(self, handler, environ: dict, start_response):
        try:
            return handler(environ, start_response)
        except ValueError as error:
            return _error(start_response, "400 Bad Request", str(error))
        except KeyError as error:
            return _error(start_response, "404 Not Found", str(error))

    def _agui(self, method: str, environ: dict, start_response):
        if method != "POST":
            return _error(start_response, "405 Method Not Allowed", "method not allowed")
        try:
            payload = _read_json(environ)
        except (ValueError, json.JSONDecodeError) as error:
            return _error(start_response, "400 Bad Request", str(error))
        start_response("200 OK", [
            ("Content-Type", "text/event-stream"),
            ("Cache-Control", "no-cache"),
            ("Connection", "keep-alive"),
        ])
        return self.agui.stream(payload)

    def _health(self, environ: dict, start_response):
        return _respond(start_response, "200 OK", {"ok": True, "tools": len(self.manager.tools())})

    def _run(self, environ: dict, start_response):
        request = _read_json(environ)
        return _respond(start_response, "200 OK", self.engine.run(self._normalize_run(request)))

    def _webhook(self, environ: dict, start_response):
        """Webhook simples para n8n: aceita chatInput/sessionId e devolve output."""
        request = _read_json(environ)
        result = self.engine.run(self._normalize_run(request))
        response = {"output": result.get("output", ""), "session_id": result.get("session_id", "")}
        if "steps" in request or "tools" in request:
            response["steps"] = result.get("steps", 0)
            response["tools"] = result.get("tools", [])
        return _respond(start_response, "200 OK", response)

    def _normalize_run(self, request: dict) -> dict:
        """Aceita formato nativo e aliases usados por automação (n8n)."""
        input_text = request.get("input") or request.get("chatInput") or request.get("message") or ""
        session = request.get("session_id") or request.get("sessionId") or self.cfg["session_default"]
        return {
            "session_id": session,
            "input": input_text,
            "max_steps": request.get("max_steps") or request.get("maxSteps") or 0,
        }

    def _tools(self, environ: dict, start_response):
        return _respond(start_response, "200 OK", {"tools": self.manager.tools()})

    def _call_tool(self, environ: dict, start_response):
        request = _read_json(environ)
        result = self.manager.call(request.get("name", ""), request.get("arguments", {}))
        return _respond(start_response, "200 OK", result)

    def _remember(self, environ: dict, start_response):
        request = _read_json(environ)
        role = request.get("role") or self.cfg["roles"]["user"]
        session = request.get("session") or self.cfg["session_default"]
        self.engine.remember(role, request.get("text", ""), session)
        return _respond(start_response, "200 OK", {"ok": True})

    def _recall(self, environ: dict, start_response):
        query = parse_qs(environ.get("QUERY_STRING", ""))
        text = query.get("q", [""])[0]
        limit = self.cfg["learning"]["memory_limit"]
        if "limit" in query:
            limit = int(query["limit"][0])
        return _respond(start_response, "200 OK", {"items": self.engine.recall(text, limit)})

    def _skills(self, environ: dict, start_response):
        return _respond(start_response, "200 OK", {"skills": self.engine.skills_all()})

    def _create_skill(self, environ: dict, start_response):
        request = _read_json(environ)
        return _respond(start_response, "200 OK", self.engine.create_skill(request.get("name", ""), request.get("steps", [])))

    def _apply_skill(self, environ: dict, start_response):
        name = _read_json(environ).get("name", "")
        steps = self.engine.apply_skill(name)
        if steps is None:
            return _error(start_response, "404 Not Found", "skill não encontrada")
        return _respond(start_response, "200 OK", {"name": name, "steps": steps})

    def _register_edge(self, environ: dict, start_response):
        node_id = _read_json(environ).get("node_id") or self.cfg["node_id"]
        with self._lock:
            self._nodes.add(node_id)
        return _respond(start_response, "200 OK", {"node_id": node_id, "ok": True})

    def _edge_tasks(self, environ: dict, start_response):
        if environ["REQUEST_METHOD"] == "GET":
            return self._next_task(environ, start_response)
        return self._enqueue_task(environ, start_response)

    def _enqueue_task(self, environ: dict, start_response):
        request = _read_json(environ)
        with self._lock:
            self._seq += 1
            task = {
                "id": f"{self.cfg['task_id_prefix']}{self._seq}",
                "node_id": request.get("node_id") or self.cfg["node_id"],
                "kind": request.get("kind") or self.cfg["tasks"]["default_kind"],
                "payload_json": request.get("payload_json", ""),
                "status": self.cfg["tasks"]["pending"],
            }
            self._tasks[task["id"]] = task
        return _respond(start_response, "200 OK", task)

    def _next_task(self, environ: dict, start_response):
        node = parse_qs(environ.get("QUERY_STRING", "")).get("node", [""])[0]
        with self._lock:
            for task in self._tasks.values():
                if task["status"] != self.cfg["tasks"]["pending"]:
                    continue
                if node and task["node_id"] != node:
                    continue
                task["status"] = self.cfg["tasks"]["running"]
                return _respond(start_response, "200 OK", task)
        return _respond(start_response, "200 OK", {"task": None})

    def _task_result(self, method: str, path: str, environ: dict, start_response):
        if method != "POST":
            return _error(start_response, "405 Method Not Allowed", "method not allowed")
        prefix = self.cfg["routes"]["edge_tasks_prefix"]
        suffix = "/" + self.cfg["edge_result_suffix"]
        task_id = path[len(prefix) :]
        if task_id.endswith(suffix):
            task_id = task_id[: -len(suffix)]
        request = _read_json(environ)
        record = {
            "task_id": task_id,
            "node_id": request.get("node_id", ""),
            "ok": bool(request.get("ok", False)),
        }
        if request.get("output"):
            record["output"] = request["output"]
        if request.get("error"):
            record["error"] = request["error"]
        with self._lock:
            self._results[task_id] = record
            if task_id in self._tasks:
                status = self.cfg["tasks"]["done"] if record["ok"] else self.cfg["tasks"]["failed"]
                self._tasks[task_id]["status"] = status
        return _respond(start_response, "200 OK", record)

    def _get_result(self, method: str, path: str, start_response):
        if method != "GET":
            return _error(start_response, "405 Method Not Allowed", "method not allowed")
        task_id = path[len(self.cfg["routes"]["result_prefix"]) :]
        with self._lock:
            record = self._results.get(task_id)
        if record is None:
            return _error(start_response, "404 Not Found", "resultado não encontrado")
        return _respond(start_response, "200 OK", record)


class EngineRunner:
    """Adaptador entre AG-UI e Engine."""

    def __init__(self, engine) -> None:
        self.engine = engine

    def run(self, session_id: str, input_text: str) -> str:
        return self.engine.run({"session_id": session_id, "input": input_text})["output"]


def _read_json(environ: dict) -> dict:
    length = int(environ.get("CONTENT_LENGTH") or 0)
    if length <= 0:
        return {}
    body = environ["wsgi.input"].read(length)
    decoded = json.loads(body.decode("utf-8"))
    if not isinstance(decoded, dict):
        raise ValueError("corpo JSON inválido")
    return decoded


def _respond(start_response, status: str, value: Any):
    body = json.dumps(value, ensure_ascii=False).encode("utf-8")
    start_response(status, [
        ("Content-Type", "application/json"),
        ("Content-Length", str(len(body))),
    ])
    return [body]


def _error(start_response, status: str, message: str):
    return _respond(start_response, status, {"error": message})
