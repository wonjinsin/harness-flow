"""Open a Claude session in a pane of its own."""
from coslib.domain import pane as places
from coslib.domain.session import SEATS, Session, one_line
from coslib.domain.sessions import is_full
from coslib.errors import CosError


def ask(tools, folder, repo, request, title, options, said):
    session = Session(kind="ask", repo=repo, title=one_line(title), active=tools.now())
    pane = _open(tools, session, folder, options, said)
    _send(tools, pane, request)


def _open(tools, session, folder, options, said):
    def record(sessions):
        panes = {pane.pane_id for pane in tools.herdr.panes()}
        if session.rules.takes_seat and is_full(sessions, panes):
            raise CosError("every slot is taken (%d), close a session first" % SEATS)
        pane = _new_pane(tools, sessions)
        sessions[pane] = session
        return pane

    pane = tools.ledger.update(record)
    said(pane)
    try:
        _start(tools, pane, session, folder, options)
    except CosError as error:
        raise CosError("%s%s" % (error, _take_back(tools, pane)))
    return pane


def _new_pane(tools, sessions):
    if not tools.caller:
        raise CosError("run it in a herdr pane")
    main = "" if tools.caller in sessions else tools.caller
    workspace = tools.herdr.layout(tools.caller).workspace_id
    tabs = tools.herdr.tabs(workspace)
    first_pane = {pane.tab_id: pane.pane_id for pane in reversed(tools.herdr.panes())}
    for tab in tabs:
        if places.is_ours(tab.label) and tab.tab_id in first_pane:
            slot = places.free_slot(tools.herdr.layout(first_pane[tab.tab_id]), main)
            if slot:
                return tools.herdr.split(*slot)
    return tools.herdr.new_tab(workspace, places.new_label([tab.label for tab in tabs]))


def _start(tools, pane, session, folder, options):
    # The startup files of the shell can change the folder, so it is set once the shell is there.
    tools.herdr.cd(pane, folder)
    name = ("%s-%s" % (session.kind, pane)).lower().replace(":", "-")
    rules = ["--append-system-prompt-file", tools.rules.path(session.kind)]
    tools.herdr.start(pane, name, rules + list(options or session.rules.options))


def _take_back(tools, pane):
    try:
        tools.herdr.close(pane)
    except CosError:
        return "; still open: %s" % pane
    tools.ledger.update(lambda sessions: sessions.pop(pane, None))
    return ""


def _send(tools, pane, text):
    try:
        tools.herdr.prompt(pane, text)
    except CosError as error:
        raise CosError("%s is open, but the request was not sent: %s" % (pane, error))
