# card: C1-2
import os
import shutil
import subprocess
import sys
from pathlib import Path

import pytest

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
MSG, PRICE, C = "this copy of the tool measures", "measure/tools/price.py check --base HEAD", {"LC_ALL": "C", "PYTHONUTF8": "0"}
USERS = ["forge/tools/%s.py %%s" % n for n in "clone_ratchet crap_ratchet lint_ratchet size_ratchet suppress_ratchet universality "
         "vulture_ratchet rule_cuts".split()] + ["forge/tools/go_checks.py %s fmt", "forge/tools/refs.py %s check"]
REFUSED = [u % "" for u in USERS] + ["forge/tools/install_smoke.py", "forge/tools/factory_build.py check", PRICE, USERS[3] % "--root=",
                                     USERS[4] % "--update --record W-1", USERS[6] % "--update --record W-1"]
# L-538LOQ, from the dispatch edges: refused from another checkout; passes: --root, own subfolder, symlink, GIT_DIR, no repo/git/Go, F1
PASS = [(u % "--root={other}", "{other}", {}) for u in USERS] + [
    (PRICE, "measure", {}), ("{out}/link/" + PRICE, "{out}/link/forge", {}), (USERS[3] % "", "forge", {"GIT_DIR": "{other}/.git"}),
    (PRICE, "{out}", {}), ("forge/tools/install_smoke.py", "forge", {"PATH": "{out}"}), ("forge/tools/install_smoke.py", "forge", {"PATH": "{own}/forge"}),
    ("forge/tools/factory_build.py check", "forge", {"PATH": "{own}/forge"}), ("{own}/" + USERS[3] % "", "{own}", {}),
    ("{own}/" + USERS[3] % "", "{own}", dict(C, PYTHONCOERCECLOCALE="0"))]


def link(at, to):
    """Skips where Windows refuses a link for want of the privilege (winerror 1314); any other failure stands."""
    try:
        at.symlink_to(to)
    except OSError as error:
        if getattr(error, "winerror", None) != 1314:
            raise
        pytest.skip(f"no link on this system: {error}")


@pytest.fixture(scope="module")
def world(tmp_path_factory):  # a space, a non-ASCII letter and a byte no UTF-8 decodes in the paths
    out = str(tmp_path_factory.mktemp("w"))
    w = dict(out=out, other=os.path.join(out, "other repo " + chr(0x442)), own=os.path.join(out, os.fsdecode(b"own\xd1\x82\xe9")))
    shutil.copytree(os.path.join(ROOT, "forge", "tools"), os.path.join(w["own"], "forge", "tools"), ignore=shutil.ignore_patterns("__pycache__"))
    for d in (w["other"], w["own"]):
        subprocess.run(["git", "init", "-q", d], check=True)
    return w


# a fixture per link: a refused link skips the rows that walk it, not the module
@pytest.fixture(scope="module")
def git_link(world):
    link(Path(world["own"], "forge", "git"), shutil.which("git"))  # a PATH with git and no Go


@pytest.fixture(scope="module")
def root_link(world):
    link(Path(world["out"], "link"), ROOT)


def run(w, row, cwd, env):
    script, *rest = [x.format(**w) for x in row.split()]
    env = dict(os.environ, **{k: v.format(**w) for k, v in env.items()})
    return subprocess.run([sys.executable, "-B", os.path.join(ROOT, script), *rest], cwd=os.path.join(ROOT, cwd.format(**w)),
                          env=env, capture_output=True, encoding="utf-8", errors="replace", timeout=120)


@pytest.mark.parametrize("row, cwd, env, refused", [(r, "{other}", {}, True) for r in REFUSED] + [
    ("forge/tools/factory_build.py " + m, "{other}", {"PATH": "{own}/forge"}, True) for m in ("host", "build")] + [p + (False,) for p in PASS])  # re-review t-10698LOQ N2: git, no Go, so a broken refusal cannot build
def test_refused_only_from_a_foreign_cwd_naming_both_roots(world, request, row, cwd, env, refused):
    if env.get("PATH") == "{own}/forge":
        request.getfixturevalue("git_link")
    if "{out}/link/" in row:
        request.getfixturevalue("root_link")
    r = run(world, row, cwd, env)
    assert (MSG in r.stdout + r.stderr) == refused and "Traceback" not in r.stderr, r.stderr
    assert not refused or r.returncode == 2 and "refused: %s %s, the cwd is in " % (MSG, ROOT) in r.stderr and chr(0x442) in r.stderr
