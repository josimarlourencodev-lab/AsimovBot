import unittest

from asimovbot import config
from asimovbot.plugins.manager import Manager


class ManagerTests(unittest.TestCase):
    def test_loads_example_plugin(self):
        cfg = config.load()
        manager = Manager(cfg)
        manager.load()
        try:
            tools = manager.tools()
            self.assertEqual([item["name"] for item in tools], ["echo"])
            self.assertTrue(tools[0]["replaySafe"])
            self.assertEqual(tools[0]["loading"], "always")
            result = manager.call("echo", {"input": "oi"})
            self.assertEqual(result["content"][0]["text"], "oi")
            self.assertEqual(manager.owner("echo"), "echo-tool")
            with self.assertRaises(KeyError):
                manager.call("desconhecida", {})
        finally:
            manager.close()


if __name__ == "__main__":
    unittest.main()
