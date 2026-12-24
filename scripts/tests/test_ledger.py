import json
import os
import tempfile
import threading
import unittest

from coslib.adapter.ledger import Ledger
from coslib.errors import CosError
from tests.fakes import make_session


class LedgerTest(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.path = os.path.join(folder.name, "state", "ledger.json")
        self.ledger = Ledger(self.path)

    def write(self, text):
        os.makedirs(os.path.dirname(self.path), exist_ok=True)
        with open(self.path, "w") as f:
            f.write(text)

    def text(self):
        with open(self.path) as f:
            return f.read()

    def test_no_file_is_no_session(self):
        self.assertEqual(self.ledger.read(), {})

    def test_a_session_comes_back_as_it_was(self):
        session = make_session(note="왜?", phase="waiting", stage="build", session_id="abc", since=5.5)
        self.ledger.update(lambda sessions: sessions.update({"w1:p2": session}))
        self.assertEqual(vars(self.ledger.read()["w1:p2"]), vars(session))

    def test_an_entry_of_the_first_version_can_be_read(self):
        self.write('{"w1:p2": {"kind": "ask", "repo": "api", "phase": "working"}}')
        session = self.ledger.read()["w1:p2"]
        self.assertEqual((session.title, session.session_id, session.active), ("", "", 0))

    def test_an_entry_of_a_later_version_can_be_read(self):
        self.write('{"w1:p2": {"kind": "ask", "repo": "api", "phase": "working", "mood": "good"}}')
        self.assertEqual(self.ledger.read()["w1:p2"].repo, "api")

    def test_a_change_that_fails_leaves_the_file_as_it_was(self):
        self.ledger.update(lambda sessions: sessions.update(a=make_session()))
        before = self.text()

        def change(sessions):
            sessions.clear()
            raise CosError("no")

        with self.assertRaises(CosError):
            self.ledger.update(change)
        self.assertEqual(self.text(), before)

    def test_a_change_of_nothing_writes_nothing(self):
        self.ledger.update(lambda sessions: sessions.update(a=make_session()))
        before = os.stat(self.path).st_ino
        self.ledger.update(lambda sessions: None)
        self.assertEqual(os.stat(self.path).st_ino, before)

    def test_changes_at_the_same_time_all_stay(self):
        def add(name):
            Ledger(self.path).update(lambda sessions: sessions.update({name: make_session()}))

        threads = [threading.Thread(target=add, args=("p%d" % i,)) for i in range(20)]
        for thread in threads:
            thread.start()
        for thread in threads:
            thread.join()
        self.assertEqual(len(json.loads(self.text())), 20)

    def test_a_broken_file_is_reported_and_kept(self):
        for text in ("{oops", "[]", '{"a": 1}'):
            self.write(text)
            with self.assertRaisesRegex(CosError, "is not valid JSON, move it away to start over"):
                self.ledger.update(lambda sessions: sessions.clear())
            self.assertEqual(self.text(), text)
