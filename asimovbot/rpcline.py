"""Cliente JSON-RPC sobre stdio, uma linha por mensagem."""

from __future__ import annotations

import json
import subprocess
import threading
from typing import Any

from asimovbot import protocol


class RpcLine:
    def __init__(self, command: list[str], env: dict | None = None) -> None:
        self.process = subprocess.Popen(
            command,
            stdin=subprocess.PIPE,
            stdout=subprocess.PIPE,
            stderr=subprocess.DEVNULL,
            text=True,
            encoding="utf-8",
            bufsize=1,
            env=env,
        )
        self._lock = threading.Lock()
        self._next_id = 0

    def call(self, method: str, params: Any = None) -> dict | None:
        with self._lock:
            self._next_id += 1
            id_ = self._next_id
            self.process.stdin.write(protocol.encode(protocol.new_request(id_, method, params)) + "\n")
            self.process.stdin.flush()
            return self._read_response(id_, method)

    def notify(self, method: str, params: Any = None) -> None:
        with self._lock:
            self.process.stdin.write(protocol.encode(protocol.new_notification(method, params)) + "\n")
            self.process.stdin.flush()

    def _read_response(self, id_: int, method: str) -> dict | None:
        while True:
            line = self.process.stdout.readline()
            if not line:
                raise RuntimeError(f"plugin encerrou durante {method}")
            try:
                message = json.loads(line)
            except json.JSONDecodeError:
                continue
            if message.get("id") != id_:
                continue
            error = message.get("error")
            if error:
                raise RuntimeError(f"rpc {method}: {error.get('message', error)}")
            return message.get("result")

    def close(self) -> None:
        with self._lock:
            try:
                self.process.stdin.close()
            except OSError:
                pass
            try:
                self.process.stdout.close()
            except OSError:
                pass
            self.process.wait(timeout=5)
