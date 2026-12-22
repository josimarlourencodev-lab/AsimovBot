import tempfile
import unittest
from pathlib import Path

from asimovbot import config
from asimovbot.core.memory import Memory, words
from asimovbot.core.skills import Skills


class MemoryTests(unittest.TestCase):
    def test_persists_and_recalls(self):
        with tempfile.TemporaryDirectory() as tmp:
            path = Path(tmp) / "memory.jsonl"
            memory = Memory(path)
            memory.remember("user", "gatos e cachorros", "ana")
            memory.remember("user", "receita de bolo", "ana")
            reloaded = Memory(path)
            items = reloaded.recall("gatos", 5)
            self.assertEqual(len(items), 2)
            self.assertEqual(items[0]["text"], "gatos e cachorros")

    def test_words_ignore_punctuation(self):
        self.assertEqual(words("Olá, gatos!"), ["ola", "gatos"])


class SkillsTests(unittest.TestCase):
    def test_created_by_repetition(self):
        cfg = config.load()
        with tempfile.TemporaryDirectory() as tmp:
            skills = Skills(Path(tmp) / "skills.json", cfg)
            sequence = ["echo", "echo"]
            name = ""
            for _ in range(cfg["learning"]["repeat_threshold"]):
                name = skills.record(sequence)
            self.assertTrue(name)
            self.assertEqual(len(skills.all()), 1)
            self.assertEqual(skills.apply(name), sequence)

    def test_short_sequences_are_ignored(self):
        with tempfile.TemporaryDirectory() as tmp:
            skills = Skills(Path(tmp) / "skills.json", config.load())
            self.assertEqual(skills.record(["echo"]), "")


if __name__ == "__main__":
    unittest.main()
