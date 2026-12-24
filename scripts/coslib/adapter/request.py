"""Read the request for a new session.

cos may run without asking the user, so it passes on only what a Claude session wrote to its scratchpad.
"""
import fcntl
import os
import stat

from coslib.errors import CosError

# The text goes through argv, which macOS caps at 1 MiB including the environment.
MAX_BYTES = 256 << 10
ROOT = "/private/tmp/claude-%d/" % os.getuid()


def read_request(path, root=ROOT):
    try:
        handle = os.open(path, os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK)
    except OSError as error:
        raise CosError("%s: %s" % (path, "is a symlink" if os.path.islink(path) else error.strerror))
    try:
        # F_GETPATH names the file that was really opened, so a symlinked folder cannot smuggle in another one.
        real = fcntl.fcntl(handle, fcntl.F_GETPATH, bytes(1024)).split(b"\0", 1)[0].decode()
        if not stat.S_ISREG(os.fstat(handle).st_mode):
            raise CosError("refused: %s is not a regular file" % real)
        if not real.startswith(root) or "/scratchpad/" not in real[len(root) - 1 :]:
            raise CosError("refused: %s is not in a scratchpad under %s" % (real, root))
        with open(handle, "rb", closefd=False) as f:
            data = f.read(MAX_BYTES + 1)
    finally:
        os.close(handle)
    if len(data) > MAX_BYTES:
        raise CosError("refused: %s has more than %d bytes" % (real, MAX_BYTES))
    try:
        text = data.decode("utf-8").rstrip("\n")
    except UnicodeDecodeError:
        raise CosError("refused: %s is not UTF-8" % real)
    if not text or "\0" in text:
        raise CosError("refused: %s is empty or contains NUL" % real)
    return text
