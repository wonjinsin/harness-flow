---
paths:
  - "skills/chief-of-staff/**"
---

# Putting a change to use

## Build again after every change

The `cos` in PATH is a link to `skills/chief-of-staff/process/bin/cos` of the main checkout. Git
ignores that file, so a merge or a pull leaves the old program in use. Once a change to
`skills/chief-of-staff/` is on `master` there, do this without being asked:

1. `make -C skills/chief-of-staff/process build` in the main checkout, not in a worktree.
2. `go version -m "$(which cos)"`: `vcs.revision` is the commit that `master` is on.
3. Say in the report that it was built, and from which commit.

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
