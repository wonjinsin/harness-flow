#!/usr/bin/python3 -IS
"""A herdr that keeps its panes in a JSON file, for tests that run the real cos."""
import json
import os
import sys

PATH = os.environ["FAKE_HERDR"]
AREA = {"x": 0, "y": 0, "width": 200, "height": 60}


def fail(code):
    print(json.dumps({"error": {"code": code, "message": code.replace("_", " ")}}), file=sys.stderr)
    sys.exit(1)


def tab_of(pane):
    for tab in state["tabs"]:
        if pane in tab["panes"]:
            return tab
    fail("pane_not_found")


def new_pane():
    state["next"] += 1
    return "w1:p%d" % state["next"]


def value(name):
    return args[args.index(name) + 1]


with open(PATH) as f:
    state = json.load(f)
args = sys.argv[1:]
action = " ".join(args[:2])
state["calls"].append(args)
result = {}
if action in state["refuses"]:
    fail(state["refuses"][action])
if action == "pane list":
    result["panes"] = [
        dict({"pane_id": pane, "tab_id": tab["tab_id"], "workspace_id": "w1", "agent_status": "unknown"}, **facts)
        for tab in state["tabs"]
        for pane, facts in tab["panes"].items()
        for facts in [facts["agent"]]
    ]
elif action == "tab list":
    result["tabs"] = [
        {"tab_id": tab["tab_id"], "label": tab["label"], "number": i + 1} for i, tab in enumerate(state["tabs"])
    ]
elif action == "pane layout":
    panes = [{"pane_id": pane, "rect": facts["rect"]} for pane, facts in tab_of(value("--pane"))["panes"].items()]
    result["layout"] = {"workspace_id": "w1", "area": AREA, "panes": panes}
elif action == "tab create":
    pane = new_pane()
    tab_id = "w1:t%d" % (len(state["tabs"]) + 1)
    state["tabs"].append({"tab_id": tab_id, "label": value("--label"), "panes": {pane: {"rect": AREA, "agent": {}}}})
    result["root_pane"] = {"pane_id": pane}
elif action == "pane split":
    tab, pane = tab_of(args[2]), new_pane()
    old = tab["panes"][args[2]]["rect"]
    side, start = ("width", "x") if value("--direction") == "right" else ("height", "y")
    half = dict(old, **{side: old[side] // 2})
    tab["panes"][args[2]]["rect"] = half
    tab["panes"][pane] = {"rect": dict(half, **{start: old[start] + half[side]}), "agent": {}}
    result["pane"] = {"pane_id": pane}
elif action == "pane close":
    del tab_of(args[2])["panes"][args[2]]
elif action == "agent start":
    pane = value("--pane")
    if state["busy"]:
        state["busy"] -= 1
        with open(PATH, "w") as f:
            json.dump(state, f)
        fail("agent_pane_busy")
    options = args[args.index("--") + 1 :]
    session = value("--resume") if "--resume" in options else "id-" + pane
    tab_of(pane)["panes"][pane]["agent"] = {
        "agent": "claude",
        "agent_status": "idle",
        "agent_session": {"value": session},
        "tokens": {"session_label": "🚀 " + pane},
    }
with open(PATH, "w") as f:
    json.dump(state, f)
print(json.dumps({"result": result}))
