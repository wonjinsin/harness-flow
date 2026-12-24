#!/usr/bin/python3
"""Run the real cos against stand-ins for herdr and gh, in a home of its own."""
import json
import os
import shutil
import subprocess
import tempfile
import unittest

HERE = os.path.dirname(os.path.realpath(__file__))
COS = os.path.join(HERE, "cos")
MAIN = "w1:p1"


class CosTest(unittest.TestCase):
    def setUp(self):
        self.home = os.path.realpath(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.home)
        # cos takes requests only from a scratchpad of Claude, which has a fixed place.
        os.makedirs("/private/tmp/claude-%d" % os.getuid(), exist_ok=True)
        pad = tempfile.mkdtemp(prefix="cos-test-", dir="/private/tmp/claude-%d" % os.getuid())
        self.addCleanup(shutil.rmtree, pad)
        self.pad = os.path.join(pad, "scratchpad")
        os.makedirs(self.pad)
        self.repos = os.path.join(self.home, "repos")
        os.makedirs(os.path.join(self.repos, "api", ".git"))
        bin_folder = os.path.join(self.home, "bin")
        os.makedirs(bin_folder)
        os.symlink(os.path.join(HERE, "tests", "fake_herdr.py"), os.path.join(bin_folder, "herdr"))
        os.symlink(COS, os.path.join(bin_folder, "cos"))
        self.herdr_file = os.path.join(self.home, "herdr.json")
        rect = {"x": 0, "y": 0, "width": 200, "height": 60}
        main = {"tab_id": "w1:t1", "label": "1", "panes": {MAIN: {"rect": rect, "agent": {}}}}
        self.set_herdr(tabs=[main], next=1, calls=[], busy=0, refuses={})
        self.env = {
            "PATH": bin_folder + ":/usr/bin:/bin",
            "HOME": self.home,
            "HERDR_PANE_ID": MAIN,
            "COS_REPOS_ROOT": self.repos,
            "FAKE_HERDR": self.herdr_file,
        }

    def herdr(self):
        with open(self.herdr_file) as f:
            return json.load(f)

    def set_herdr(self, **changes):
        state = self.herdr() if os.path.exists(self.herdr_file) else {}
        with open(self.herdr_file, "w") as f:
            json.dump(dict(state, **changes), f)

    def calls(self, *action):
        return [call for call in self.herdr()["calls"] if call[: len(action)] == list(action)]

    def cos(self, *args, pane=MAIN, **env):
        env = dict(self.env, HERDR_PANE_ID=pane, **env)
        return subprocess.run(["cos"] + list(args), env=env, capture_output=True, encoding="utf-8", timeout=30)

    def ok(self, *args, **env):
        result = self.cos(*args, **env)
        self.assertEqual((result.returncode, result.stderr), (0, ""))
        return result.stdout.rstrip("\n")

    def fails(self, *args, code=1, **env):
        result = self.cos(*args, **env)
        self.assertEqual((result.returncode, result.stdout), (code, ""))
        return result.stderr

    def request(self, text="why?"):
        path = os.path.join(self.pad, "request.md")
        with open(path, "w") as f:
            f.write(text)
        return path


class Ask(CosTest):
    def test_ask_opens_a_session_and_sends_it_the_request_as_written(self):
        pane = self.ok("ask", "api", self.request('왜 "$HOME"?\n\n둘째 줄'), "why")
        self.assertEqual(self.calls("agent", "prompt"), [["agent", "prompt", pane, '왜 "$HOME"?\n\n둘째 줄']])
        self.assertEqual(self.calls("pane", "run"), [["pane", "run", pane, "cd %s/api" % self.repos]])
        self.assertEqual(self.ok("list").split("\t"), ["1", pane, "idle", "ask", "api", "why", "id-" + pane])

    def test_ask_tells_the_session_how_to_report(self):
        self.ok("ask", "api", self.request(), "why")
        [start] = self.calls("agent", "start")
        with open(start[start.index("--append-system-prompt-file") + 1]) as f:
            rules = f.read()
        self.assertLess(rules.index("cos status waiting"), rules.index("Then write your last message"))

    def test_a_session_opens_with_the_model_and_effort_asked_for(self):
        self.ok("ask", "api", self.request(), "why", "--model", "sonnet", "--effort", "high")
        self.assertEqual(self.calls("agent", "start")[0][-4:], ["--model", "sonnet", "--effort", "high"])

    def test_a_new_pane_is_waited_for_until_its_shell_is_ready(self):
        self.set_herdr(busy=2)
        self.ok("ask", "api", self.request(), "why")
        self.assertEqual(len(self.calls("agent", "start")), 3)

    def test_what_is_wrong_opens_nothing(self):
        for args, why in (
            (("api", self.pad + "/none.md", "why"), "No such file"),
            (("web", self.request(), "why"), "web is not a repository"),
            (("../repos/api", self.request(), "why"), "is not a repository"),
            (("api", self.request(), "why", "--model", "gpt"), "--model takes one of"),
        ):
            self.assertIn(why, self.fails("ask", *args))
        self.assertEqual(len(self.herdr()["tabs"]), 1)

    def test_a_request_that_could_not_be_sent_is_told_with_the_pane(self):
        self.set_herdr(refuses={"agent prompt": "agent_blocked"})
        result = self.cos("ask", "api", self.request(), "why")
        self.assertEqual((result.returncode, result.stdout), (1, "w1:p2\n"))
        self.assertIn("w1:p2 is open, but the request was not sent", result.stderr)

    def test_the_repositories_are_found_from_a_worktree_of_this_tool(self):
        del self.env["COS_REPOS_ROOT"]
        git = ["git", "-C", HERE, "worktree", "list", "--porcelain"]
        main_checkout = subprocess.run(git, capture_output=True, encoding="utf-8").stdout.split("\n")[0].split(" ", 1)[1]
        why = self.fails("ask", "no-such-repo", self.request(), "x")
        self.assertEqual(why, "cos: no-such-repo is not a repository in %s\n" % os.path.dirname(main_checkout))


class Status(CosTest):
    def test_a_session_reports_from_its_own_pane(self):
        pane = self.ok("ask", "api", self.request(), "why")
        self.assertEqual(self.ok("status", "waiting", "A or B?", pane=pane), "")
        self.assertIn("\twaiting\task\tapi\twhy · A or B?\t", self.ok("list"))
        self.assertIn("recommends closing", self.ok("status", "done", "answered", pane=pane))
        [row] = json.loads(self.ok("list", "--json"))
        self.assertEqual((row["state"], row["note"], row["emoji"]), ("done", "answered", "🚀"))

    def test_a_pane_cos_did_not_open_is_no_failure(self):
        self.assertEqual(self.ok("status", "done", "x"), "cos did not open this pane, nothing recorded")


class Usage(CosTest):
    def test_a_command_typed_wrong_tells_how_to_type_it(self):
        for args in ((), ("dance",), ("ask", "api"), ("status", "happy", "x"), ("list", "--all")):
            self.assertIn("usage: cos ", self.fails(*args, code=2))


if __name__ == "__main__":
    unittest.main()
