# card: B11
"""Verify that repository planning records have a unique home in the one work store (N4: no second reader, no serve import)."""
import re
import sys
from collections import Counter
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / "tools"))
import worklist  # noqa: E402 -- the one store reader (read_store, load_rows, is_queued); siblings axis 1
import words  # noqa: E402


def open_is_live(text):
    """An `open` text that is exactly none or starts with `none:` (strip, any case) is closed by the convention of W-475JGZ..W-478JGZ."""
    t = text.strip().lower() if isinstance(text, str) else text
    return bool(t) and not (t == "none" or (isinstance(t, str) and t.startswith("none:")))


def verify(root=None):
    root = Path(root) if root else HERE.parent.parent
    forge = root / "forge"
    rows = worklist.load_rows(str(root))
    data, err = worklist.read_store(str(root))
    assert data and not err, err or "no work list"
    records = data["records"]
    ids = [r["id"] for r in records]
    assert len(set(ids)) == len(ids), "Duplicate record ID"
    queue = [r for r in records if worklist.is_queued(r, rows)]
    keys = Counter(r["key"] for r in records if "key" in r)
    held = Counter(ids) + keys  # record ids and keys: the only places a duplicate can be
    mentioned = {x["id"] for r in queue for x in r.get("refs", [])}  # a ref mention is coverage, never a duplicate (F4)
    main = next((forge / "archive").glob("*light-factory-plan.md")).read_text(encoding="utf-8")
    spec_ids = [k for p in (forge / "specs").glob("*light-factory-spec*.md")
                for k in re.findall(r"^### ([AB]\d+|C\d+-\d+) ", p.read_text(encoding="utf-8"), re.M)]
    expected = spec_ids + re.findall(r"^\| (В\d+)\. ", main, re.M)
    phases = re.findall(r"^\| (\d+[аa]?)\. ", main.split("#### Порядок фаз")[1].split("\n\nДля фаз")[0], re.M)
    expected += ["Фаза " + n for n in phases]
    invalid = [k for k in expected if held[k] > 1 or (held[k] == 0 and k not in mentioned)]
    assert not invalid, f"Missing or duplicated source keys: {invalid}"
    twice = sorted(k for k, n in keys.items() if n > 1)
    assert not twice, f"Keys duplicated in the store: {twice}"
    wordbook, werr = words.read_registry(str(root))  # the one registry reader (siblings axis 1), names file:line on a bad line
    assert wordbook is not None and not werr, werr
    superseded = set()
    for r in wordbook:
        old = r.get("supersedes") or []
        superseded.update([old] if isinstance(old, str) else old)
    live = {r["id"] for r in wordbook if open_is_live(r.get("open")) and r["id"] not in superseded}
    linked = {k for r in queue for k in r.get("owner_ids", [])}
    assert live <= linked, f"Unlinked decision records: {live - linked}"
    features = {f["id"] for e in rows["epics"] for f in e["features"]}
    milestones = {r["key"] for r in records if r["kind"] == "milestone" and "key" in r}
    assert {"phase-" + n for n in phases} <= milestones, "Missing phase milestones"
    for r in records:
        assert "feature" not in r or r["feature"] in features, (r["id"], r["feature"])
        assert set(r.get("milestones", [])) <= milestones, r["id"]
        for src in [r.get("doc")] + [x.get("source") for x in r.get("refs", [])]:
            assert src is None or (forge / src).is_file(), (r["id"], src)
    # C4: with one store "every record has a card" is a tautology; the open records with no feature stand in its place.
    bare = [r for r in queue if r["state"] not in words.CLOSED and "feature" not in r]
    line = (f"{len(queue)} queue records, {len(spec_ids)} canonical specs, {len(phases)} phases, "
            f"{len(live)} decision records with open fields, {len(bare)} open records without feature")
    print(line)
    return line


if __name__ == "__main__":
    verify()
