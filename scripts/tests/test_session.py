import unittest

from coslib.domain.pane import Pane
from tests.fakes import make_session


def agent(status="idle", session_id=""):
    return Pane("w1:p2", "w1:t2", "w1", "claude", status, session_id, "")


class Report(unittest.TestCase):
    def test_a_report_keeps_the_stage(self):
        session = make_session()
        session.report("build", "writing  the\n parser")
        self.assertEqual((session.stage, session.phase, session.note), ("build", "working", "writing the parser"))
        session.report("waiting", "which one?")
        self.assertEqual((session.stage, session.phase), ("build", "waiting"))


class Observe(unittest.TestCase):
    def test_herdr_comes_before_everything(self):
        for status in ("working", "blocked"):
            session = make_session(phase="done")
            session.observe(agent(status), 2000)
            self.assertEqual(session.state, status)

    def test_a_session_that_stopped_without_a_word_is_idle(self):
        session = make_session()
        session.observe(agent("done"), 2000)
        self.assertEqual(session.state, "idle")

    def test_a_session_can_wait_for_a_reply(self):
        session = make_session(phase="reply")
        session.observe(agent(), 2000)
        self.assertEqual(session.state, "reply")

    def test_the_state_keeps_the_time_it_began(self):
        session = make_session(phase="waiting")
        session.observe(agent(), 2000)
        session.observe(agent(), 3000)
        self.assertEqual(session.since, 2000)
        session.observe(agent("working"), 4000)
        self.assertEqual(session.since, 4000)

    def test_the_session_id_is_kept_when_herdr_does_not_say(self):
        session = make_session()
        session.observe(agent(session_id="abc"), 2000)
        session.observe(agent(session_id=""), 2000)
        self.assertEqual(session.session_id, "abc")

    def test_work_of_the_user_is_active_while_it_is_open(self):
        session = make_session(active=1000)
        session.observe(agent(), 1059)
        self.assertEqual(session.active, 1000)
        session.observe(agent(), 1060)
        self.assertEqual(session.active, 1060)
