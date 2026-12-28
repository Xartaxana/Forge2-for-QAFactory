# card: L-705ZSB
"""What the tests of every test folder share: git's quiet setting, a link, a secret table."""
import json

import pytest

# A test's `git commit` started detached maintenance, whose lock changed .git under a copytree (L-662XHI, CI run 51744802536).
QUIET = [("maintenance.auto", "false"), ("gc.auto", "0")]
# An invented table: a general test never copies the project's own.
SECRET_TABLE = json.dumps({"schema": "secret-patterns/2", "rows": [
    {"id": "fixture-key", "kind": "token_regex", "pattern": "AKIA[A-Z]{16}", "what": "fixture key"}]})


def quiet_git(env):
    """Add QUIET to git's settings in env, once: both conftest files call it, and a worker inherits the first call."""
    count = env.get("GIT_CONFIG_COUNT") or "0"
    if not count.isdecimal():  # left as it is: git names a bogus count itself
        return
    start = int(count)
    if [(env.get("GIT_CONFIG_KEY_%d" % i), env.get("GIT_CONFIG_VALUE_%d" % i)) for i in range(start - 2, start)] == QUIET:
        return
    for i, (key, value) in enumerate(QUIET, start):
        env["GIT_CONFIG_KEY_%d" % i], env["GIT_CONFIG_VALUE_%d" % i] = key, value
    env["GIT_CONFIG_COUNT"] = str(start + 2)


def symlink_to(at, to, skip=pytest.skip, **kind):
    """True when the link is made. Only Windows' refusal for want of the privilege (winerror 1314) goes to `skip`
    (None: the caller reads False); any other failure stands. One form: six copies drifted apart from one fix."""
    try:
        at.symlink_to(to, **kind)
    except OSError as error:
        if getattr(error, "winerror", None) != 1314:
            raise
        if skip:
            skip(f"no link on this system: {error}")
        return False
    return True
