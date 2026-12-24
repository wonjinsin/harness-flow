"""Run another program, always from a list of arguments and never for longer than a limit."""
import os
import subprocess

from coslib.errors import CosError


def run(args, seconds, cwd=None):
    result = run_raw(args, seconds, cwd)
    if result.returncode:
        raise CosError(why_of(args, result))
    return result.stdout


def run_raw(args, seconds, cwd=None):
    name = os.path.basename(args[0])
    try:
        return subprocess.run(
            args, cwd=cwd, timeout=seconds, stdin=subprocess.DEVNULL, capture_output=True, encoding="utf-8", errors="replace"
        )
    except FileNotFoundError:
        raise CosError("%s is not installed" % name)
    except subprocess.TimeoutExpired:
        raise CosError("%s gave no answer in %g seconds" % (name, seconds))


def why_of(args, result):
    first = next((" ".join(line.split()) for line in result.stderr.splitlines() if line.strip()), "")
    return "%s: %s" % (os.path.basename(args[0]), first or "exit %d" % result.returncode)
