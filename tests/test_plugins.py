import json
import tempfile
import unittest
from pathlib import Path

from asimovbot import config
from asimovbot.plugins import manifest as manifest_mod
from asimovbot.plugins import namespace, policy


class ManifestTests(unittest.TestCase):
    def setUp(self):
        self.cfg = config.load()

    def test_required_fields_and_reserved_ids(self):
        with tempfile.TemporaryDirectory() as tmp:
            directory = Path(tmp)
            path = directory / "openclaw.plugin.json"
            path.write_text(json.dumps({"id": "", "configSchema": {}}), encoding="utf-8")
            with self.assertRaises(ValueError):
                manifest_mod.load_openclaw(directory, path.name, self.cfg)

            path.write_text(json.dumps({"id": "echo", "configSchema": {}}), encoding="utf-8")
            self.assertEqual(manifest_mod.load_openclaw(directory, path.name, self.cfg)["id"], "echo")

            path.write_text(json.dumps({"id": "core", "configSchema": {}}), encoding="utf-8")
            with self.assertRaises(ValueError):
                manifest_mod.load_openclaw(directory, path.name, self.cfg)

    def test_validate_declared(self):
        declared = {"contracts": {"tools": ["echo"]}}
        manifest_mod.validate_declared(["echo"], declared)
        with self.assertRaises(ValueError):
            manifest_mod.validate_declared([], declared)
        with self.assertRaises(ValueError):
            manifest_mod.validate_declared(["echo", "extra"], declared)

    def test_apply_defaults(self):
        runtime = {}
        manifest_mod.apply_defaults(runtime, self.cfg)
        self.assertEqual(runtime["kind"], "python")
        self.assertEqual(runtime["manifest"], "openclaw.plugin.json")


class PolicyTests(unittest.TestCase):
    def setUp(self):
        self.cfg = config.load()
        self.cfg["tool_policy"]["deny"] = ["blocked"]
        self.cfg["tool_policy"]["allow"] = ["echo", "optional"]
        self.manifest = {"contracts": {"tools": ["echo", "optional"]}}

    def test_can_expose(self):
        self.assertTrue(policy.can_expose({"name": "echo"}, self.manifest, self.cfg))
        self.assertFalse(policy.can_expose({"name": "blocked"}, self.manifest, self.cfg))
        self.assertFalse(policy.can_expose({"name": "other"}, self.manifest, self.cfg))
        self.assertFalse(policy.can_expose({"name": "undeclared"}, self.manifest, self.cfg))

    def test_optional_allow_can_be_disabled(self):
        self.cfg["tool_policy"]["optional_allow"] = False
        self.assertFalse(policy.can_expose({"name": "optional", "optional": True}, self.manifest, self.cfg))


class NamespaceTests(unittest.TestCase):
    def test_mcp_naming_and_limits(self):
        cfg = config.load()
        name = namespace.mcp_tool_name("meu-server", "minha_tool", cfg)
        self.assertEqual(name, "meu-server__minha_tool")
        long_name = namespace.mcp_tool_name("a" * 100, "tool", cfg)
        self.assertLessEqual(len(long_name), cfg["mcp"]["name_max_chars"])
        self.assertEqual(namespace.unique_name("x", {"x": 0}), "x1")


if __name__ == "__main__":
    unittest.main()
