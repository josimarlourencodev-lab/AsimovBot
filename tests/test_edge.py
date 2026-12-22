import unittest

from asimovbot import config
from asimovbot.edge import Edge


class EdgeTests(unittest.TestCase):
    def setUp(self):
        self.cfg = config.load()
        self.agent = Edge(self.cfg)

    def test_local_info(self):
        payload = '{"tool": "local.info", "args": {}}'
        answer = self.agent.execute({"payload_json": payload})
        self.assertTrue(answer["ok"])
        self.assertIn("hostname=", answer["output"])
        self.assertIn("os=", answer["output"])

    def test_local_exec_respects_allowlist(self):
        allowed = '{"tool": "local.exec", "args": {"command": "hostname"}}'
        answer = self.agent.execute({"payload_json": allowed})
        self.assertTrue(answer["ok"])
        self.assertTrue(answer["output"].strip())

        blocked = '{"tool": "local.exec", "args": {"command": "comando_inexistente"}}'
        answer = self.agent.execute({"payload_json": blocked})
        self.assertFalse(answer["ok"])
        self.assertEqual(answer["error"], "comando não permitido")

    def test_invalid_payload(self):
        answer = self.agent.execute({"payload_json": "{"})
        self.assertFalse(answer["ok"])
        self.assertTrue(answer["error"])


if __name__ == "__main__":
    unittest.main()
