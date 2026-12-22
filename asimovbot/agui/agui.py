"""Stream SSE no formato AG-UI para integração com CopilotKit/OpenBot."""

from __future__ import annotations

import json


class AGUI:
    def __init__(self, runner, cfg: dict) -> None:
        self.runner = runner
        self.cfg = cfg

    def stream(self, request: dict):
        """Produz blocos de bytes prontos para enviar ao cliente."""
        events = self.cfg["agui"]["events"]
        thread_id = request.get("threadId") or self.cfg["session_default"]
        run_id = request.get("runId") or self.cfg["agui"]["default_run_id"]
        messages = request.get("messages") or []
        user_role = self.cfg["roles"]["user"]

        input_text = ""
        for message in reversed(messages):
            if message.get("role") == user_role:
                input_text = message.get("content", "")
                break

        yield self._event(events["run_started"], {"threadId": thread_id, "runId": run_id})
        try:
            output = self.runner.run(thread_id, input_text)
        except Exception as error:
            yield self._event(events["run_error"], {"message": str(error)})
            yield self._event(events["run_finished"], {"threadId": thread_id, "runId": run_id})
            return

        yield self._event(events["text_message_start"], {
            "messageId": run_id,
            "role": self.cfg["roles"]["assistant"],
        })
        size = self.cfg["agui"]["chunk_size"]
        for start in range(0, len(output), size):
            yield self._event(events["text_message_content"], {
                "messageId": run_id,
                "delta": output[start : start + size],
            })
        yield self._event(events["text_message_end"], {"messageId": run_id})
        yield self._event(events["run_finished"], {"threadId": thread_id, "runId": run_id})

    @staticmethod
    def _event(name: str, data: dict) -> bytes:
        encoded = json.dumps(data, ensure_ascii=False)
        return f"event: {name}\ndata: {encoded}\n\n".encode("utf-8")
