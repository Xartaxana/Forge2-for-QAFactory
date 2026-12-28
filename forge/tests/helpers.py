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


# The invented code rows: the folders of the forge as every project holds them, beside an invented product.
FORGE = ["dead-code", "refs", "rule-code", "mutate-python"]
CODE = [
    {"path": "bakery", "uses": ["ratchet", "mutate-go"]},
    {"path": "forge/tools", "uses": ["ratchet", *FORGE, "mechanism", "go", "product-lines", "forge-lines"]},
    {"path": "forge/hooks", "uses": ["ratchet", *FORGE, "mechanism", "product-lines", "forge-lines"]},
    {"path": "forge/board", "uses": ["ratchet", *FORGE, "product-lines", "forge-lines"]},
    {"path": "scales/tools", "uses": ["ratchet", *FORGE, "mechanism", "product-lines", "forge-lines"]},
    {"path": "forge/tests", "uses": ["tests", "test-lines"]}, {"path": "scales/tests", "uses": ["tests", "test-lines"]},
    {"path": "bakery/tools", "uses": ["mechanism", "go", "product-lines"]}, {"path": "bakery/cmd", "uses": ["go"]},
    {"path": "bakery/data", "uses": ["mechanism"]}, {"path": "forge", "uses": ["suppress"]},
    {"path": "bakery", "uses": ["suppress", "suppress-go"]}]


def data_file(**changes):
    """The invented project data file with these keys changed, as {path: text}."""
    from test_project import GOOD  # here: conftest.py loads this module before pytest rewrites the test files
    counted = [{"path": "bakery/data/gate-rules.yaml", "prefix": "gate"}, {"path": "bakery/data/dashboard.yaml", "prefix": "view"}]
    return {"forge/project/project.json": json.dumps({**GOOD, "code": CODE, "counted_rows": counted, **changes})}
