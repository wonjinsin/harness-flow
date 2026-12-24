"""The commands of cos. Each one imports only what it uses: the board runs `cos list` every five seconds."""
import os
import re
import sys

from coslib.errors import CosError, UsageError

CHOICES = {
    "--model": ("sonnet", "opus", "haiku", "fable"),
    "--effort": ("low", "medium", "high", "xhigh", "max"),
}


def split_options(args):
    """Options count only as the last arguments, so a title may look like one."""
    rest, options = list(args), []
    while len(rest) > 2 and rest[-2] in CHOICES:
        name, value = rest[-2:]
        if value not in CHOICES[name]:
            raise CosError("%s takes one of %s" % (name, ", ".join(CHOICES[name])))
        options = [name, value] + options
        rest = rest[:-2]
    return rest, options


def ask(args):
    """ask <repo> <file> "<title>" [--model <model>] [--effort <effort>]"""
    from coslib.adapter.request import read_request
    from coslib.service import open as opening

    args, options = split_options(args)
    repo, path, title = _exactly(3, args)
    folder = _repo_folder(repo)
    opening.ask(_tools(), folder, repo, read_request(path), title, options, _say)


def status(args):
    """status <design|build|pr|waiting|author|reply|merge|done> "<note>\""""
    from coslib.domain.session import PHASES
    from coslib.prompts import DONE_NOTE
    from coslib.service import report

    phase, note = _exactly(2, args)
    if phase not in PHASES:
        raise UsageError
    kind = report.status(_tools(), phase, note)
    if kind is None:
        _say("cos did not open this pane, nothing recorded")
    elif kind == "ask" and phase == "done":
        _say(DONE_NOTE)


def list_(args):
    """list [--json]"""
    from coslib.service.board import look

    if args not in ([], ["--json"]):
        raise UsageError
    rows = look(_tools())
    if args:
        import json

        _say(json.dumps(rows, ensure_ascii=False))
    else:
        for row in rows:
            _say("\t".join(_columns(row)))


COMMANDS = {"ask": ask, "status": status, "list": list_}


def main(args):
    command = COMMANDS.get(args[0]) if args else None
    try:
        if command is None:
            raise UsageError
        command(args[1:])
    except UsageError:
        known = [command] if command else COMMANDS.values()
        print("\n".join("usage: cos %s" % c.__doc__ for c in known), file=sys.stderr)
        return 2
    except CosError as error:
        print("cos: %s" % error, file=sys.stderr)
        return 1
    return 0


def _say(text):
    print(text, flush=True)


def _exactly(count, args):
    if len(args) != count:
        raise UsageError
    return args


def _columns(row):
    number = "-" if row["number"] is None else str(row["number"])
    # The title often says what the note says.
    words = list(dict.fromkeys(text for text in (row["title"], row["note"]) if text))
    return [number, row["pane"], row["state"], row["kind"], row["repo"], " · ".join(words), row["session"]]


def _tools():
    import time

    from coslib.adapter.herdr import Herdr
    from coslib.adapter.ledger import Ledger
    from coslib.adapter.rules import Rules
    from coslib.prompts import RULES
    from coslib.service.tools import Tools

    state = os.path.expanduser("~/.local/state/cos")
    caller = os.environ.get("HERDR_PANE_ID", "")
    return Tools(Herdr(), Ledger(os.path.join(state, "ledger.json")), Rules(state, RULES), time.time, caller)


def _repo_folder(repo):
    folder = os.path.join(os.environ.get("COS_REPOS_ROOT") or _repos_root(), repo)
    if not re.fullmatch(r"[A-Za-z0-9_-]+", repo) or not os.path.exists(os.path.join(folder, ".git")):
        raise CosError("%s is not a repository in %s" % (repo, os.path.dirname(folder)))
    return folder


def _repos_root():
    """The folder that holds the main checkout of this tool, also when cos runs from a worktree of it."""
    from coslib.adapter.process import run

    here = os.path.dirname(os.path.realpath(__file__))
    git_folder = run(["git", "-C", here, "rev-parse", "--path-format=absolute", "--git-common-dir"], 5).strip()
    return os.path.dirname(os.path.dirname(git_folder))
