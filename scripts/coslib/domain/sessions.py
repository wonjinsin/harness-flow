"""All sessions that cos opened, as {pane: Session} in the order they were opened."""
from coslib.domain.session import SEATS


def numbers_of(sessions, seats):
    """Open sessions are numbered by where they are, so a number names a place on the screen."""
    in_order = sorted((pane for pane in sessions if pane in seats), key=lambda pane: (seats[pane], pane))
    return {pane: i + 1 for i, pane in enumerate(in_order)}


def is_full(sessions, open_panes):
    taken = [pane for pane, session in sessions.items() if pane in open_panes and session.rules.takes_seat]
    return len(taken) >= SEATS


def rows_of(sessions, panes, seats, now):
    """What the board shows: open sessions by number, then the closed ones that can be resumed."""
    numbers = numbers_of(sessions, seats)
    is_running = [pane for pane in sorted(numbers, key=numbers.get) if panes[pane].agent]
    is_closed = [
        pane
        for pane, session in sessions.items()
        if pane not in numbers and session.session_id and session.is_recent(now)
    ]
    return [_row(pane, sessions[pane], numbers[pane], panes[pane].emoji, sessions[pane].state) for pane in is_running] + [
        _row(pane, sessions[pane], None, "", "closed") for pane in is_closed
    ]


def _row(pane, session, number, emoji, state):
    return {
        "number": number,
        "pane": pane,
        "emoji": emoji,
        "state": state,
        "since": session.since,
        "kind": session.kind,
        "repo": session.repo,
        "title": session.title,
        "note": session.note,
        "session": session.session_id,
    }
