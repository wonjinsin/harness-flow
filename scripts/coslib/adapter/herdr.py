"""The terminal: tabs, panes, and the Claude sessions in them."""
import json
import shlex
import time

from coslib.adapter.process import run, run_raw, why_of
from coslib.domain.pane import Layout, Pane, Rect, Tab, emoji_of
from coslib.errors import CosError

SECONDS = 5
START_SECONDS = 60
SHELL_SECONDS = 10
# herdr types the options of `agent start` into the shell of the pane.
MAX_TYPED_BYTES = 1024


class Herdr:
    def panes(self):
        return [_pane(pane) for pane in self._ask("pane", "list")["panes"]]

    def tabs(self, workspace):
        tabs = self._ask("tab", "list", "--workspace", workspace)["tabs"]
        return [Tab(tab["tab_id"], tab["label"], tab["number"]) for tab in tabs]

    def layout(self, pane):
        layout = self._ask("pane", "layout", "--pane", pane)["layout"]
        rects = {pane["pane_id"]: _rect(pane["rect"]) for pane in layout["panes"]}
        return Layout(layout["workspace_id"], _rect(layout["area"]), rects)

    def split(self, pane, direction):
        return self._ask("pane", "split", pane, "--direction", direction, "--no-focus")["pane"]["pane_id"]

    def new_tab(self, workspace, label):
        made = self._ask("tab", "create", "--workspace", workspace, "--label", label, "--no-focus")
        return made["root_pane"]["pane_id"]

    def close(self, pane):
        run(["herdr", "pane", "close", pane], SECONDS)

    def cd(self, pane, folder):
        run(["herdr", "pane", "run", pane, "cd %s" % shlex.quote(folder)], SECONDS)

    def start(self, pane, name, options):
        typed = shlex.join(options)
        if "\n" in typed or len(typed.encode()) > MAX_TYPED_BYTES:
            raise CosError("the options of claude are too long to type")
        limit = ["--timeout", str(START_SECONDS * 1000)]
        args = ["herdr", "agent", "start", name, "--kind", "claude", "--pane", pane] + limit + ["--"] + options
        give_up = time.monotonic() + SHELL_SECONDS
        while True:
            result = run_raw(args, START_SECONDS + 5)
            if not result.returncode:
                return
            error = _error(result)
            # The shell of a new pane takes a moment to start.
            if error.get("code") != "agent_pane_busy" or time.monotonic() > give_up:
                raise CosError("herdr: %s" % error["message"] if "message" in error else why_of(args, result))
            time.sleep(0.2)

    def prompt(self, pane, text):
        run(["herdr", "agent", "prompt", pane, text], SECONDS)

    def _ask(self, *args):
        answer = run(["herdr"] + list(args), SECONDS)
        try:
            return json.loads(answer)["result"]
        except (ValueError, KeyError):
            raise CosError("herdr %s %s gave an answer cos cannot read" % args[:2])


def _pane(pane):
    session = pane.get("agent_session") or {}
    label = (pane.get("tokens") or {}).get("session_label")
    return Pane(
        pane["pane_id"],
        pane["tab_id"],
        pane["workspace_id"],
        pane.get("agent") or "",
        pane.get("agent_status") or "",
        session.get("value") or "",
        emoji_of(label),
    )


def _rect(rect):
    return Rect(rect["x"], rect["y"], rect["width"], rect["height"])


def _error(result):
    try:
        return json.loads(result.stderr)["error"]
    except (ValueError, KeyError):
        return {}
