---
paths:
  - "skills/chief-of-staff/**"
---

# Putting a change to use

## After the build

`AGENTS.md` says when to build again, and with what. A build in a worktree changes nothing for the
user: the `cos` in PATH links to the main checkout. Check it with `go version -m "$(which cos)"`,
where `vcs.revision` is the commit that `master` is on, and name that commit in the report.

| Changed | In use |
|---|---|
| `process/` | from the next `cos` call after the build |
| `process/**/text/main.md`, `SKILL.md` | from the next `cos main` |
| `mod/` | at once: an open main session loads the changed files by itself |

## Trying the mod by hand

Never load the mod under its own name next to the user's main session, neither from a worktree nor
from a copy. What it stores belongs to the plugin name `cos`, so the newest one takes over: the
board of the user's session stops, and nobody asks GitHub any more.

- Copy `mod/` and give the copy another name in `plugin.json`, in every `atom` and in `PluginState`.
- Put a stand-in at `../process/bin/cos` beside the copy, so that it never reaches the real record.
- Keys can only be tried this way: the test kit cannot raise `ui.key`.
