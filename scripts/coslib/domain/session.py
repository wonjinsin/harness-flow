"""One session that cos opened, and what its state is."""
from collections import namedtuple

KEPT_SECONDS = 3 * 24 * 60 * 60
SEATS = 13
ACTIVE_STEP = 60

STAGES = ("design", "build", "pr")
PHASES = STAGES + ("waiting", "author", "reply", "merge", "done")

# Everything that differs between the kinds is in this table.
Kind = namedtuple("Kind", "takes_seat options")
KINDS = {
    "ask": Kind(takes_seat=True, options=()),
}

DEFAULTS = {
    "kind": "",
    "repo": "",
    "title": "",
    "note": "",
    "phase": "working",
    "stage": "",
    "session_id": "",
    "active": 0,
    "state": "",
    "since": 0,
}


def one_line(text):
    return " ".join(text.split())


class Session:
    def __init__(self, **fields):
        self.__dict__.update(DEFAULTS)
        self.__dict__.update(fields)

    @property
    def rules(self):
        return KINDS[self.kind]

    def is_recent(self, now):
        return now - self.active < KEPT_SECONDS

    def report(self, phase, note):
        if phase in STAGES:
            self.stage, self.phase = phase, "working"
        else:
            self.phase = phase
        self.note = one_line(note)

    def observe(self, pane, now):
        state = self._judge(pane.status)
        if state != self.state:
            self.state, self.since = state, now
        self.session_id = pane.session_id or self.session_id
        if now - self.active >= ACTIVE_STEP:
            self.active = now

    def _judge(self, agent_status):
        if agent_status in ("working", "blocked"):
            return agent_status
        return "idle" if self.phase == "working" else self.phase
