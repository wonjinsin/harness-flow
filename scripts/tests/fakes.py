"""Stand-ins for the programs around cos. They keep state, so tests assert on what is left behind."""
from coslib.domain.pane import Layout, Pane, Rect, Tab
from coslib.domain.session import Session
from coslib.errors import CosError
from coslib.service.tools import Tools

MAIN = "w1:p1"
AREA = Rect(0, 0, 200, 60)


class FakeHerdr:
    def __init__(self):
        self.tab_labels = {"w1:t1": "1"}
        self.rects = {"w1:t1": {MAIN: AREA}}
        self.agents = {}
        self.started = {}
        self.prompts = {}
        self.folders = {}
        self.events = []
        self.refuses = {}
        self.next_pane = 2

    def _maybe_refuse(self, action):
        if action in self.refuses:
            raise CosError(self.refuses[action])

    def _tab_of(self, pane):
        for tab, rects in self.rects.items():
            if pane in rects:
                return tab
        raise CosError("pane %s not found" % pane)

    def _new_pane(self):
        pane = "w1:p%d" % self.next_pane
        self.next_pane += 1
        return pane

    def panes(self):
        return [
            Pane(pane, tab, "w1", *self.agents.get(pane, ("", "unknown", "", "")))
            for tab, rects in self.rects.items()
            for pane in rects
        ]

    def tabs(self, workspace):
        return [Tab(tab, label, i + 1) for i, (tab, label) in enumerate(self.tab_labels.items())]

    def layout(self, pane):
        return Layout("w1", AREA, dict(self.rects[self._tab_of(pane)]))

    def split(self, pane, direction):
        rects = self.rects[self._tab_of(pane)]
        x, y, width, height = rects[pane]
        new = self._new_pane()
        if direction == "right":
            rects[pane] = Rect(x, y, width // 2, height)
            rects[new] = Rect(x + width // 2, y, width - width // 2, height)
        else:
            rects[pane] = Rect(x, y, width, height // 2)
            rects[new] = Rect(x, y + height // 2, width, height - height // 2)
        self.events.append(("made", new))
        return new

    def new_tab(self, workspace, label):
        tab = "w1:t%d" % (len(self.tab_labels) + 1)
        new = self._new_pane()
        self.tab_labels[tab] = label
        self.rects[tab] = {new: AREA}
        self.events.append(("made", new))
        return new

    def close(self, pane):
        self._maybe_refuse("close")
        self._maybe_refuse("close " + pane)
        del self.rects[self._tab_of(pane)][pane]
        self.agents.pop(pane, None)
        self.events.append(("closed", pane))

    def cd(self, pane, folder):
        self.folders[pane] = folder

    def start(self, pane, name, options):
        self._maybe_refuse("start")
        self.started[pane] = (name, list(options))
        self.agents[pane] = ("claude", "idle", "id-" + pane, "")

    def prompt(self, pane, text):
        self._maybe_refuse("prompt")
        self.prompts[pane] = text


class FakeLedger:
    def __init__(self, **sessions):
        self.sessions = {pane.replace("_", ":"): session for pane, session in sessions.items()}
        self.is_locked = False

    def read(self):
        return self.sessions

    def update(self, change):
        self.is_locked = True
        try:
            return change(self.sessions)
        finally:
            self.is_locked = False


class FakeRules:
    def path(self, kind):
        return "/state/%s-rules.txt" % kind


def make_tools(caller=MAIN, now=1000.0, herdr=None, **sessions):
    return Tools(herdr or FakeHerdr(), FakeLedger(**sessions), FakeRules(), lambda: now, caller)


def make_session(kind="ask", **fields):
    return Session(**dict({"kind": kind, "repo": "api", "title": "why", "active": 1000.0}, **fields))
