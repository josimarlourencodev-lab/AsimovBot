import unittest
from unittest import mock

from asimovbot import config


class ConfigTests(unittest.TestCase):
    def test_defaults_are_complete(self):
        cfg = config.load()
        self.assertTrue(cfg["listen"])
        self.assertTrue(cfg["routes"]["run"])
        self.assertTrue(cfg["methods"]["tools_call"])
        self.assertGreater(cfg["agui"]["chunk_size"], 0)
        self.assertTrue(cfg["mcp"]["namespace_separator"])
        self.assertTrue(cfg["plugin"]["reserved_ids"])
        self.assertTrue(cfg["roles"]["user"])

    def test_env_overrides(self):
        with mock.patch.dict("os.environ", {
            "LISTEN": ":9999",
            "MAX_STEPS": "9",
            "EDGE_ALLOWLIST": "echo, date",
        }):
            cfg = config.load()
        self.assertEqual(cfg["listen"], ":9999")
        self.assertEqual(cfg["max_steps"], 9)
        self.assertEqual(cfg["edge_allowlist"], ["echo", "date"])


if __name__ == "__main__":
    unittest.main()
