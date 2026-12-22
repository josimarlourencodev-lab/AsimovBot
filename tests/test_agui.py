import unittest

from asimovbot import config
from asimovbot.agui.agui import AGUI


class FakeRunner:
    def __init__(self, output="", error=None):
        self.output = output
        self.error = error

    def run(self, session_id, input_text):
        if self.error:
            raise RuntimeError(self.error)
        return self.output


class AGUITests(unittest.TestCase):
    def setUp(self):
        self.cfg = config.load()

    def test_emits_ordered_events(self):
        stream = b"".join(AGUI(FakeRunner("resposta longa o suficiente"), self.cfg).stream({
            "threadId": "ana",
            "runId": "run-1",
            "messages": [{"role": "user", "content": "oi"}],
        })).decode("utf-8")
        self.assertIn("event: RUN_STARTED", stream)
        self.assertIn("event: TEXT_MESSAGE_START", stream)
        self.assertIn("event: TEXT_MESSAGE_CONTENT", stream)
        self.assertIn("event: TEXT_MESSAGE_END", stream)
        self.assertIn("event: RUN_FINISHED", stream)
        self.assertLess(stream.index("RUN_STARTED"), stream.index("RUN_FINISHED"))

    def test_emits_error(self):
        stream = b"".join(AGUI(FakeRunner(error="falha"), self.cfg).stream({"messages": []})).decode("utf-8")
        self.assertIn("event: RUN_ERROR", stream)
        self.assertIn("event: RUN_FINISHED", stream)


if __name__ == "__main__":
    unittest.main()
