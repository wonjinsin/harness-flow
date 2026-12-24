import unittest

from coslib.service.board import look
from coslib.service.open import ask
from coslib.service.report import status
from tests.fakes import FakeHerdr, make_session, make_tools

DAY = 24 * 60 * 60


def with_open(*titles):
    tools = make_tools()
    panes = []
    for title in titles:
        ask(tools, "/repos/api", "api", "x", title, (), panes.append)
    return tools, panes


class Look(unittest.TestCase):
    def test_the_report_of_a_session_is_shown(self):
        tools, [pane] = with_open("why")
        status(tools._replace(caller=pane), "waiting", "A or B?")
        [row] = look(tools)
        self.assertEqual(
            (row["number"], row["pane"], row["state"], row["kind"], row["repo"], row["title"], row["note"], row["session"]),
            (1, pane, "waiting", "ask", "api", "why", "A or B?", "id-" + pane),
        )

    def test_numbers_follow_the_seats(self):
        tools, panes = with_open("a", "b", "c", "d")
        by_seat = {row["pane"]: row["number"] for row in look(tools)}
        # The third pane opened under the first one, the fourth under the second.
        self.assertEqual([by_seat[pane] for pane in panes], [1, 2, 3, 4])

    def test_open_sessions_come_first_and_a_starting_one_only_takes_its_number(self):
        tools, panes = with_open("a", "b", "c")
        del tools.herdr.agents[panes[1]]
        tools.ledger.sessions["w9:p9"] = make_session(session_id="old", active=990.0)
        self.assertEqual([(row["number"], row["state"]) for row in look(tools)], [(1, "idle"), (3, "idle"), (None, "closed")])

    def test_a_closed_session_is_shown_for_three_days_when_it_can_be_resumed(self):
        sessions = {
            "w9_p1": make_session(session_id="a", active=1000.0),
            "w9_p2": make_session(session_id="", active=1000.0),
            "w9_p3": make_session(session_id="c", active=1000.0 - DAY),
        }
        tools = make_tools(now=1000.0 + 3 * DAY - 1, **sessions)
        self.assertEqual([row["pane"] for row in look(tools)], ["w9:p1"])

    def test_nothing_recorded_asks_herdr_for_no_layout(self):
        herdr = FakeHerdr()
        herdr.layout = None
        self.assertEqual(look(make_tools(herdr=herdr)), [])


class Status(unittest.TestCase):
    def test_a_pane_cos_did_not_open_records_nothing(self):
        tools = make_tools()
        self.assertIsNone(status(tools, "done", "x"))
        self.assertEqual(tools.ledger.sessions, {})
