import unittest

from coslib.domain.session import SEATS
from coslib.errors import CosError
from coslib.service.open import ask
from tests.fakes import FakeHerdr, make_session, make_tools


def open_one(tools, title="why", options=()):
    said = []
    ask(tools, "/repos/api", "api", "why does it fail?", title, options, said.append)
    return said[0]


class Ask(unittest.TestCase):
    def test_ask_opens_a_session_and_sends_it_the_request_as_written(self):
        tools = make_tools()
        pane = open_one(tools, title=" why \n now ")
        self.assertEqual(tools.herdr.prompts, {pane: "why does it fail?"})
        self.assertEqual(tools.herdr.folders, {pane: "/repos/api"})
        session = tools.ledger.sessions[pane]
        self.assertEqual((session.kind, session.repo, session.title, session.active), ("ask", "api", "why now", 1000.0))

    def test_an_asked_session_is_given_its_rules_as_a_file_not_as_text(self):
        tools = make_tools()
        pane = open_one(tools)
        self.assertEqual(
            tools.herdr.started[pane], ("ask-w1-p2", ["--append-system-prompt-file", "/state/ask-rules.txt"])
        )

    def test_the_model_and_effort_chosen_for_a_session_reach_claude(self):
        tools = make_tools()
        pane = open_one(tools, options=("--model", "sonnet", "--effort", "high"))
        self.assertEqual(tools.herdr.started[pane][1][-4:], ["--model", "sonnet", "--effort", "high"])

    def test_the_pane_is_said_before_claude_starts(self):
        tools = make_tools()
        started = []
        ask(tools, "/repos/api", "api", "x", "x", (), lambda pane: started.append(dict(tools.herdr.started)))
        self.assertEqual(started, [{}])

    def test_the_pane_is_recorded_before_the_lock_is_let_go(self):
        tools = make_tools()
        herdr, ledger = tools.herdr, tools.ledger
        start = herdr.start

        def check(pane, name, options):
            self.assertFalse(ledger.is_locked)
            self.assertIn(pane, ledger.sessions)
            start(pane, name, options)

        herdr.start = check
        open_one(tools)

    def test_a_new_session_whose_claude_does_not_start_leaves_no_pane(self):
        tools = make_tools()
        tools.herdr.refuses["start"] = "no luck"
        with self.assertRaisesRegex(CosError, "no luck"):
            open_one(tools)
        self.assertEqual(tools.ledger.sessions, {})
        self.assertEqual([p.pane_id for p in tools.herdr.panes()], ["w1:p1"])

    def test_a_pane_that_cannot_be_closed_again_stays_recorded(self):
        tools = make_tools()
        tools.herdr.refuses.update(start="no luck", close="stuck")
        with self.assertRaisesRegex(CosError, "no luck; still open: w1:p2"):
            open_one(tools)
        self.assertIn("w1:p2", tools.ledger.sessions)

    def test_ask_reports_a_request_that_could_not_be_sent(self):
        tools = make_tools()
        tools.herdr.refuses["prompt"] = "blocked"
        with self.assertRaisesRegex(CosError, "w1:p2 is open, but the request was not sent: blocked"):
            open_one(tools)
        self.assertIn("w1:p2", tools.ledger.sessions)


class Seat(unittest.TestCase):
    def test_a_session_opens_in_a_tab_of_its_own_while_main_is_alone_in_its_tab(self):
        tools = make_tools()
        for _ in range(5):
            open_one(tools)
        herdr = tools.herdr
        self.assertEqual(list(herdr.tab_labels.values()), ["1", "cos 2", "cos 3"])
        self.assertEqual([len(rects) for rects in herdr.rects.values()], [1, 4, 1])

    def test_a_session_that_opens_another_fills_the_free_slot_of_its_own_tab(self):
        tools = make_tools()
        first = open_one(tools)
        second = open_one(tools._replace(caller=first))
        self.assertIn(second, tools.herdr.rects["w1:t2"])

    def test_a_tab_of_the_user_is_left_alone(self):
        herdr = FakeHerdr()
        herdr.new_tab("w1", "notes")
        tools = make_tools(herdr=herdr)
        open_one(tools)
        self.assertEqual(len(herdr.rects["w1:t2"]), 1)

    def test_every_slot_taken_opens_nothing(self):
        herdr = FakeHerdr()
        panes = [herdr.new_tab("w1", "cos %d" % (n + 2)) for n in range(SEATS)]
        tools = make_tools(herdr=herdr, **{pane.replace(":", "_"): make_session() for pane in panes})
        with self.assertRaisesRegex(CosError, "every slot is taken \\(13\\)"):
            open_one(tools)
        self.assertEqual(len(herdr.panes()), 1 + SEATS)

    def test_closed_sessions_take_no_slot(self):
        tools = make_tools(**{"w9_p%d" % n: make_session() for n in range(SEATS)})
        open_one(tools)
