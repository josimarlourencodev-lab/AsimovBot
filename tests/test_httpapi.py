import io
import json
import unittest
from unittest import mock

from asimovbot import config
from asimovbot.httpapi.server import Server
from asimovbot.plugins.manager import Manager


def call_wsgi(app, method, path, body=None, headers=None):
    route, _, query = path.partition("?")
    environ = {
        "REQUEST_METHOD": method,
        "PATH_INFO": route,
        "QUERY_STRING": query,
        "CONTENT_LENGTH": str(len(body)) if body else "0",
        "wsgi.input": io.BytesIO(body or b""),
    }
    for key, value in (headers or {}).items():
        environ[key] = value
    captured = {}

    def start_response(status, response_headers):
        captured["status"] = status
        captured["headers"] = dict(response_headers)

    result = b"".join(app(environ, start_response))
    return captured["status"], result


class HttpApiTests(unittest.TestCase):
    def setUp(self):
        self.cfg = config.load()
        self.manager = Manager(self.cfg)
        self.manager.load()
        self.engine = mock.Mock()
        self.engine.run.return_value = {"session_id": "ana", "output": "olá", "steps": 0, "tools": [], "skill": ""}
        self.app = Server(self.cfg, self.engine, self.manager)

    def tearDown(self):
        self.manager.close()

    def test_health_and_tools(self):
        status, body = call_wsgi(self.app, "GET", "/healthz")
        self.assertEqual(status, "200 OK")
        self.assertEqual(json.loads(body), {"ok": True, "tools": 1})
        status, body = call_wsgi(self.app, "GET", "/api/v1/tools")
        self.assertEqual(json.loads(body)["tools"][0]["name"], "echo")

    def test_call_tool(self):
        body = json.dumps({"name": "echo", "arguments": {"input": "oi"}}).encode("utf-8")
        status, response = call_wsgi(self.app, "POST", "/api/v1/tools/call", body)
        self.assertEqual(status, "200 OK")
        self.assertEqual(json.loads(response)["content"][0]["text"], "oi")

    def test_edge_task_flow(self):
        body = json.dumps({"node_id": "edge-1", "kind": "info", "payload_json": "{}"}).encode("utf-8")
        _, response = call_wsgi(self.app, "POST", "/edge/tasks", body)
        task_id = json.loads(response)["id"]
        _, response = call_wsgi(self.app, "GET", "/edge/tasks?node=edge-1")
        self.assertEqual(json.loads(response)["id"], task_id)
        result = json.dumps({"node_id": "edge-1", "ok": True, "output": "ok"}).encode("utf-8")
        _, response = call_wsgi(self.app, "POST", f"/edge/tasks/{task_id}/result", result)
        self.assertEqual(json.loads(response)["task_id"], task_id)
        _, response = call_wsgi(self.app, "GET", f"/api/v1/results/{task_id}")
        self.assertEqual(json.loads(response)["output"], "ok")

    def test_auth_token(self):
        self.cfg["token"] = "segredo"
        app = Server(self.cfg, self.engine, self.manager)
        status, _ = call_wsgi(app, "GET", "/healthz")
        self.assertEqual(status, "401 Unauthorized")
        status, _ = call_wsgi(app, "GET", "/healthz", headers={"HTTP_AUTHORIZATION": "Bearer segredo"})
        self.assertEqual(status, "200 OK")

    def test_webhook_aliases_for_n8n(self):
        body = json.dumps({"chatInput": "oi", "sessionId": "n8n"}).encode("utf-8")
        status, response = call_wsgi(self.app, "POST", "/api/v1/webhook", body)
        self.assertEqual(status, "200 OK")
        self.assertEqual(json.loads(response), {"output": "olá", "session_id": "ana"})
        self.engine.run.assert_called_with({"session_id": "n8n", "input": "oi", "max_steps": 0})


if __name__ == "__main__":
    unittest.main()
