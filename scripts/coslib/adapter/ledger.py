"""The file that remembers every session. One process changes it at a time."""
import fcntl
import json
import os

from coslib.adapter.files import read_file, replace_file
from coslib.domain.session import DEFAULTS, Session
from coslib.errors import CosError

ALWAYS = ("kind", "repo", "phase")


class Ledger:
    def __init__(self, path):
        self.path = path

    def read(self):
        return self._parse(read_file(self.path))

    def update(self, change):
        """Call change with the sessions, keep what it did to them, and return what it returned."""
        os.makedirs(os.path.dirname(self.path), exist_ok=True)
        with open(self.path + ".lock", "w") as lock:
            fcntl.flock(lock, fcntl.LOCK_EX)
            before = read_file(self.path)
            sessions = self._parse(before)
            result = change(sessions)
            after = json.dumps({pane: _entry(s) for pane, s in sessions.items()}, ensure_ascii=False, indent=1)
            if after != before and (sessions or before):
                replace_file(self.path, after)
            return result

    def _parse(self, text):
        if text is None:
            return {}
        try:
            return {pane: _session(entry) for pane, entry in json.loads(text).items()}
        except (ValueError, AttributeError):
            raise CosError("%s is not valid JSON, move it away to start over" % self.path)


def _entry(session):
    fields = vars(session)
    return {name: fields[name] for name in DEFAULTS if name in ALWAYS or fields[name] != DEFAULTS[name]}


def _session(entry):
    return Session(**{name: value for name, value in entry.items() if name in DEFAULTS})
