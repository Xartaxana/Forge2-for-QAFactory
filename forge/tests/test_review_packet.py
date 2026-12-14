# card: B18 (optional critic packet, not the acceptance witness)
"""CLI stories. expected from: the adaptive workflow report's critic packet and the B18 supplement's dispatch edges."""
import json
import os

import pytest

from test_hooks import run as command
from test_token_tools import put, run

TOOL = "review_packet.py"
TOKEN = "ghp_" + "X" * 36


@pytest.fixture(scope="module")
def history(tmp_path_factory):
    root = tmp_path_factory.mktemp("packet")

    def git(*args, data=b""):
        code, out = command(["git", "-c", "user.name=t", "-c", "user.email=t@t", "-c", "commit.gpgsign=false", *args], root, data)
        assert code == 0, out
        return out.strip()

    def commit(names, blob):
        # Feed bytes into a real Git tree: no OS filename rules or terminal quoting in this fixture.
        tree = git("mktree", "-z", data=b"".join(b"100644 blob " + blob.encode() + b"\t" + n + b"\0" for n in names))
        return git("commit-tree", tree, "-m", "private-message")

    git("init", "--template=", "-q")
    one = git("hash-object", "-w", "--stdin", data=b"before")
    two = git("hash-object", "-w", "--stdin", data=b"private-content")
    base = commit([b"old", b"same"], one)
    names = [b"new\n\t\x1b% \xff", b"same", TOKEN.encode(), b"p" * 240, b"q" * 241] + [str(i).encode() for i in range(34)]
    head = commit(names, two)  # 39 added or modified, one removed
    wide = commit(names + [("z%0100d" % i).encode() for i in range(1000)], two)
    git("update-ref", "HEAD", base)
    git("tag", "-a", "label", head, "-m", "private-tag")
    tag = git("rev-parse", "label")
    git("replace", head, base)
    put(root, "dirty", b"uncommitted")
    put(root, "lint", b"#!/bin/sh\necho ran > RAN\n")
    (root / "lint").chmod(0o755)
    git("config", "diff.external", "./lint")
    git("config", "core.fsmonitor", "./lint")
    return root, base, head, wide, tag


def test_packet(history):
    """expected from: B18 supplement, only exact reviewed SHA; no check, content, replace ref or dirty file may intrude."""
    root, base, head, _, _ = history
    before = {f: f.read_bytes() for f in root.rglob("*") if f.is_file()}
    meta = {"cards": ["B18"], "acceptance_refs": ["AC-1"], "unresolved": ["F-2"],
            "verification": [{"name": "lint", "sha": head, "result": "pass"},
                             {"name": "unit", "sha": base, "result": "pass"}, {"name": "smoke", "result": "pass"}]}
    code, out = run(TOOL, ["--base", base, "--head", head, "--metadata-stdin"], root, json.dumps(meta).encode(),
                    env={"GIT_DIR": "absent", "GIT_EXTERNAL_DIFF": "./lint", "PATH": str(root) + os.pathsep + os.environ["PATH"]})
    assert code == 0 and not any(s in out for s in ("dirty", "private-", TOKEN, "\x1b")), out
    assert {f: f.read_bytes() for f in root.rglob("*") if f.is_file()} == before
    obj = json.loads(out)
    assert (obj["base"], obj["head"]) == (base, head) and obj["advisory"]
    checks = obj["reported"].pop("verification")
    assert obj["reported"] == {k: v for k, v in meta.items() if k != "verification"}
    assert checks == [dict(meta["verification"][0], binding="reported"),
                      {"name": "unit", "sha": base, "result": "unknown", "binding": "stale"},
                      {"name": "smoke", "sha": "unknown", "result": "unknown", "binding": "unknown"}]
    changes = obj["changes"]
    assert changes["total"] == len(changes["entries"]) == changes["path_limit"] == 40 and changes["omitted"] == 0
    paths = {e["path"]: e["status"] for e in changes["entries"]}
    assert paths["new%0A%09%1B%25%20%FF"] == paths["p" * 240] == "A" and paths["old"] == "D" and paths["same"] == "M"
    assert sorted(e["withheld"] for e in changes["entries"] if e["path"] is None) == ["length", "token"]


def test_unreported_and_bounded(history):
    """expected from: B18 supplement, absent flag ignores stdin; omitted entries counted even across read blocks."""
    root, base, _, wide, _ = history
    code, out = run(TOOL, ["--base", base, "--head", wide], root, b"invalid")
    assert code == 0, out
    obj = json.loads(out)
    assert obj["reported"] == dict.fromkeys(["cards", "acceptance_refs", "unresolved", "verification"], "unknown")
    changes = obj["changes"]
    assert changes["total"] == 1040 and changes["omitted"] == 1000 and len(changes["entries"]) == 40
    data = json.dumps({"unresolved": [str(i) for i in range(15)] + ["A" * 64]}).encode().ljust(8192)
    code, out = run(TOOL, ["--base", base, "--head", base, "--metadata-stdin"], root, data)
    assert code == 0 and len(json.loads(out)["reported"]["unresolved"]) == 16 and json.loads(out)["changes"]["total"] == 0


# expected from: B18 supplement. Reject tag objects, short refs, options, missing objects and malformed or free-form metadata.
@pytest.mark.parametrize("bad", [
    b"", b"\xff", b"[" * 1500, b'{"cards":["\\ud800"]}', b'{"cards":[],"cards":[]}', b'{"cards":["B1","B1"]}',
    b'{"unresolved":{}}', b'{"run":"private-command"}', b'{"verification":[{"name":"echo private-command"}]}',
    b'{"verification":[{"name":"unit","sha":"HEAD"}]}', b'{"verification":[{"name":"lint","result":"green"}]}',
    b'{"verification":[{"name":"lint"},{"name":"lint"}]}', json.dumps({"cards": [TOKEN]}).encode(),
    json.dumps({"acceptance_refs": ["A" * 65]}).encode(), json.dumps({"cards": ["C1-%d" % i for i in range(17)]}).encode(),
    b"{}".ljust(8193), "tag", "HEAD", "0" * 40, "--help",
])
def test_no_packet(history, bad):
    root, base, head, _, tag = history
    flags, stdin = (["--head", head, "--metadata-stdin"], bad) if isinstance(bad, bytes) else (["--head=" + (tag if bad == "tag" else bad)], b"")
    code, out = run(TOOL, ["--base", base, *flags], root, stdin)
    assert code == 2 and "review_packet:" in out and not any(x in out for x in ("Traceback", "private-", TOKEN, '"changes"')), out


def test_no_fallback(history):
    """expected from: B18 supplement, no implicit parent repo, overridden SHA or arbitrary command."""
    root, base, head, _, _ = history
    child = root / "child"
    (child / ".git").mkdir(parents=True)
    for location, extra in [(child, []), (root, ["--head", base]), (root, ["--run", "private-command"])]:
        code, out = run(TOOL, ["--base", base, "--head", head, *extra], location)
        assert code == 2 and "review_packet:" in out and "private-" not in out, out
