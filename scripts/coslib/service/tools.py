from collections import namedtuple

# What the services work with. `now` is a function; `caller` is the pane cos runs in, or "".
Tools = namedtuple("Tools", "herdr ledger rules now caller")
