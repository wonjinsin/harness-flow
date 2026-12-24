"""Look at the panes and tell what each session is doing."""
from coslib.domain.pane import seat_of
from coslib.domain.sessions import rows_of


def look(tools):
    recorded = tools.ledger.read()
    panes = {pane.pane_id: pane for pane in tools.herdr.panes()}
    seats = _seats(tools, recorded, panes)
    now = tools.now()

    def observe(sessions):
        for pane, session in sessions.items():
            if pane in seats and panes[pane].agent:
                session.observe(panes[pane], now)
        return rows_of(sessions, panes, seats, now)

    return tools.ledger.update(observe)


def _seats(tools, recorded, panes):
    ours = [panes[pane] for pane in recorded if pane in panes]
    home = None if tools.caller in recorded else panes.get(tools.caller)
    tabs = {tab.tab_id: tab for workspace in {p.workspace_id for p in ours} for tab in tools.herdr.tabs(workspace)}
    rects = {}
    for pane in ours:
        if pane.pane_id not in rects:
            rects.update(tools.herdr.layout(pane.pane_id).rects)
    return {pane.pane_id: seat_of(pane, tabs[pane.tab_id], rects[pane.pane_id], home) for pane in ours}
