# card: L-643HJZ
"""log.showSignature=true must not move what a tool reads through git log. expected from: the dispatch's edge E2 (with the
setting and a signed commit in the range, the result equals the setting off). git's own verifier prints only `No signature` for a
hand-written commit, which no reader counts, so a stub verifier prints lines of the kind each reader does count."""
import json
import os
import shutil
import sys
from types import SimpleNamespace

import pytest

from test_landing import g, signed_commit, write_text

FORGE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path[:0] = [os.path.join(FORGE, "tools"), os.path.join(os.path.dirname(FORGE), "measure", "tools")]
import calibration
import ci
import ratchets
import rule_cuts
from test_hooks import pp

PRINTED = 'retire-job: j -- sig\nratchet-raise: f.json k -- W-1\nrule-cut: "zzz qqq xxx" -- W-1\n500\t0\tforge/tools/x.py\n'
ROW = {"id": "j", "command": "true", "card": "C", "state": "built"}


@pytest.fixture(scope="module")
def repo(tmp_path_factory):
    d = str(tmp_path_factory.mktemp("s"))
    g(d, "init", "-q", "-b", "main")
    os.mkdir(os.path.join(d, "forge"))
    write_text(d, "forge/ci-jobs.json", json.dumps([ROW]))
    shutil.copy(os.path.join(FORGE, "rule-cuts.json"), os.path.join(d, "forge"))
    g(d, "add", "-A")
    g(d, "commit", "-qm", "base")
    base = g(d, "rev-parse", "HEAD")
    g(d, "reset", "-q", "--soft", signed_commit(d, g(d, "rev-parse", "HEAD^{tree}"), base))
    g(d, "commit", "-q", "--allow-empty", "-m", "newer")  # numstat: the printed lines fall in the chunk before the signed one
    g(d, "update-ref", "refs/remotes/origin/main", "HEAD")
    write_text(d, ".git/verifier", "#!/bin/sh\n[ \"$2\" = find-principals ] || cat > /dev/null\nprintf '%%s' '%s'\nexit 1\n" % PRINTED)
    os.chmod(os.path.join(d, ".git", "verifier"), 0o755)
    g(d, "config", "gpg.ssh.program", os.path.join(d, ".git", "verifier"))
    g(d, "config", "gpg.ssh.allowedSignersFile", os.path.join(d, ".git", "verifier"))
    return d, base


def raises(d, base):
    said = []
    return ratchets.judge_raises(d, base, "f.json", {"k": ("k", ("word",))}, said.append), said


READERS = {
    "ci": lambda d, base: ci.check([], base, "HEAD"),  # no row now: `j` is dropped and only a retire line passes it
    "ratchets": raises,
    "rule_cuts": lambda d, base: rule_cuts.main(["--root", d, "--base", base]),
    "calibration": lambda d, base: calibration.git_part(SimpleNamespace(root=d, since="2000-01-01")),
    "pre-push": lambda d, base: pp.message(d, "HEAD~1"),  # the signed commit
}


@pytest.mark.parametrize("reader", READERS)
def test_show_signature_moves_no_reading(repo, reader, monkeypatch, capsys):
    d, base = repo
    monkeypatch.setattr(ci, "ROOT", d)
    seen = []
    for value in ("false", "true"):
        g(d, "config", "log.showSignature", value)
        seen.append((READERS[reader](d, base), capsys.readouterr().out))
    assert PRINTED in g(d, "log", "--format=%B")  # control: with the setting on git does print the verifier's lines
    assert seen[0] == seen[1]
