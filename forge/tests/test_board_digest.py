# card: L-620IQC
"""The board queue digest for the phone widget: forge/board/digest.py and .github/workflows/board-data.yml."""
import json
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "forge" / "tools"))
import worklist


def rec(rid, **kw):
    return dict({"id": rid, "kind": "task", "topic": "t", "state": "open", "text": "t " + rid, "for": "lead", "source": "session:S",
                 "created": "2026-12-09", "repeats": [], "history": []}, **kw)


def epic(eid, label, feature):
    return {"id": eid, "area": "forge", "label": label, "title": "T " + eid, "goal": "g", "features": [{"id": feature, "title": "f"}]}


ROWS = {"kinds": [{"id": "task", "label": "t", "color": "c"}, {"id": "milestone", "label": "m", "color": "c", "queue": False}],
        "topics": [{"id": "t", "label": "t"}], "sources": [{"id": "session", "check": "path"}],
        "epics": [epic("E1", "Первый", "F1"), epic("E2", "", "F2"), epic("E3", "unused", "F3")]}


def digest(root, *args):
    return subprocess.run([sys.executable, "-B", str(ROOT / "forge/board/digest.py"), "--root", str(root), *args],
                          capture_output=True, timeout=30)


def test_digest_of_a_sealed_store(tmp_path):
    """expected from: spec 20261223-board-queue-digest item 1 (field rules and their fallbacks, command line) and item 4."""
    ms = dict(kind="milestone")
    records = [
        rec("L-1M", key="b", number=2048, title_ru="Веха Б", **ms),
        rec("L-2M", key="a", number=1024, **dict(ms, **{"for": "owner"})),
        rec("L-3M", key="z", number=512, state="done", **ms),
        rec("L-4A", number=1024, milestones=["z"], feature="nowhere", **{"for": "owner"}),
        rec("L-5A", number=2048, milestones=["b"], feature="F2", priority="P9", **{"for": "architect"}),
        rec("L-6A", number=3072, milestones=["b", "a"], feature="F1", priority="P1", stage="specified", title_ru='Три "кавычки"\nи строка'),
        rec("L-7A", feature="F3", state="done", **{"for": "owner"}),
        rec("L-8A", state="dropped", **{"for": "architect"})]
    forge = tmp_path / "forge"
    forge.mkdir()
    (forge / "worklist.yaml").write_bytes(worklist.render(records, []).encode("utf-8"))
    (forge / "worklist-rows.yaml").write_text(json.dumps(ROWS, ensure_ascii=False), encoding="utf-8")
    first, second = digest(tmp_path), digest(tmp_path, "--out", str(tmp_path / "q.json"))
    assert (first.returncode, second.returncode, second.stdout) == (0, 0, b""), first.stderr + second.stderr
    out = first.stdout
    assert (tmp_path / "q.json").read_bytes() == out
    assert out.count(b"\n") == 1 and out.endswith(b"\n") and b"\\u" not in out and "кавычки".encode("utf-8") in out
    got = json.loads(out.decode("utf-8"))
    ranks = worklist.queue_rank(records, ROWS)
    assert [c["id"] for c in got["cards"]] == sorted(ranks, key=ranks.get) == ["L-6A", "L-5A", "L-4A"]  # not the store's order
    keys = ("id", "title", "column", "epic", "priority", "milestone")
    assert got.pop("cards") == [dict(zip(keys, row)) for row in (
        ("L-6A", 'Три "кавычки"\nи строка', "specified", "E1", "P1", "a"),
        ("L-5A", "L-5A", "idea", "E2", None, "b"),
        ("L-4A", "L-4A", "idea", None, None, None))]
    assert got == {"schema": "board-queue/1", "source_bytes": (forge / "worklist.yaml").stat().st_size, "owner": 2, "architect": 1,
                   "milestones": [{"key": "a", "title": "a"}, {"key": "b", "title": "Веха Б"}],
                   "epics": {"E1": "Первый", "E2": "T E2"}}


def test_no_store_writes_nothing(tmp_path):
    """expected from: the same spec, item 1 (exit 2: one stderr line, no byte on stdout, no --out file) and item 4 story 2."""
    run = digest(tmp_path, "--out", str(tmp_path / "q.json"))
    assert (run.returncode, run.stdout, run.stderr.count(b"\n"), (tmp_path / "q.json").exists()) == (2, b"", 1, False)
    assert b"worklist.yaml" in run.stderr


def test_workflow_publishes_from_main_only():
    """expected from: the same spec, item 2 (data joint: the workflow read as text)."""
    text = (ROOT / ".github/workflows/board-data.yml").read_text(encoding="utf-8")
    assert "pull_request" not in text
    assert re.findall(r"branches.*", text) == ["branches: [main]"]
    assert re.findall(r"(?m)^ *permissions:.*(?:\n  .+)*", text) == ["permissions:\n  contents: write"]
    assert "\n    if: github.ref == 'refs/heads/main'\n" in text
    assert "queue.json" in text and ":refs/heads/board-data" in text
    assert re.search(r"actions/checkout@v4\n +with:\n +ref: main\n", text)  # review F1: the newest main, not the event's commit
    assert re.search(r"(?m)^concurrency:\n  group: .*github\.ref", text)  # review F1: another ref never cancels main
