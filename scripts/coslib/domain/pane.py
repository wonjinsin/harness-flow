"""Where the panes of herdr are and where the next session goes."""
from collections import namedtuple

Pane = namedtuple("Pane", "pane_id tab_id workspace_id agent status session_id emoji")
Tab = namedtuple("Tab", "tab_id label number")
Rect = namedtuple("Rect", "x y width height")
Layout = namedtuple("Layout", "workspace_id area rects")

PANES_PER_TAB = 4
LABEL = "cos "


def is_ours(label):
    return label.startswith(LABEL)


def new_label(labels):
    number = 2
    while LABEL + str(number) in labels:
        number += 1
    return LABEL + str(number)


def free_slot(layout, main):
    """The pane to split and the direction that leads to a two by two tab, or None."""
    if main in layout.rects or len(layout.rects) >= PANES_PER_TAB:
        return None
    for pane, rect in sorted(layout.rects.items(), key=lambda item: (item[1].y, item[1].x)):
        if rect.width == layout.area.width:
            return pane, "right"
        if rect.height == layout.area.height:
            return pane, "down"
    return None


def seat_of(pane, tab, rect, home):
    """Sorts panes the way the user reads them, from the tab of the main session (home) on."""
    is_away = home is not None and pane.workspace_id != home.workspace_id
    is_other_tab = home is not None and pane.tab_id != home.tab_id
    return is_away, is_other_tab, tab.number, rect.y, rect.x


def emoji_of(label):
    first = (label or "").split(" ")[0]
    return "" if any(c.isalnum() for c in first) else first
