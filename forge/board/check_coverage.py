# card: B11
"""Verify that repository planning records have a unique home on the board."""
import json
import re
from collections import Counter

from serve import FORGE, STORE, WORDS, snapshot


def verify():
    data = snapshot()
    tasks = data["tasks"]
    lookup = Counter(t["id"] for t in tasks)
    for t in tasks:
        lookup.update(r["id"] for r in t.get("refs", []))
    main = next((FORGE / "specs").glob("*light-factory-plan.md")).read_text(encoding="utf-8")
    spec_ids = [k for p in (FORGE / "specs").glob("*light-factory-spec*.md")
                for k in re.findall(r"^### ([AB]\d+|C\d+-\d+) ", p.read_text(encoding="utf-8"), re.M)]
    records = json.loads(STORE.read_bytes())["records"]
    expected = [r["id"] for r in records] + spec_ids + ["A37", "C4-9", "C4-10", "C4-11"]
    expected += re.findall(r"^\| (В\d+)\. ", main, re.M)
    phases = re.findall(r"^\| (\d+[аa]?)\. ", main.split("#### Порядок фаз")[1].split("\n\nДля фаз")[0], re.M)
    expected += ["Фаза " + n for n in phases]
    invalid = [k for k in expected if lookup[k] != 1]
    assert not invalid, f"Missing or duplicated source keys: {invalid}"
    task_ids = [t["id"] for t in tasks]
    assert len(set(task_ids)) == len(task_ids), "Duplicate task ID"
    words = json.loads(WORDS.read_bytes())["records"]
    superseded = set()
    for r in words:
        old = r.get("supersedes") or []
        superseded.update([old] if isinstance(old, str) else old)
    live = {r["id"] for r in words if r.get("open") and r["id"] not in superseded}
    linked = {k for t in tasks for k in t.get("ownerIds", [])}
    assert live <= linked, f"Unlinked decision records: {live - linked}"
    features = {f["id"] for e in data["epics"] for f in e["features"]}
    milestones = {m["id"] for m in data["milestones"]}
    assert {"phase-" + n for n in phases} <= milestones
    for t in tasks:
        assert t["feature"] in features and set(t.get("milestones", [])) <= milestones, t["id"]
        for r in [t, *t.get("refs", [])]:
            if "source" in r:
                assert (FORGE / r["source"]).is_file(), (t["id"], r["source"])
    print(f"{len(tasks)} cards, {len(records)} worklist records, {len(spec_ids)} canonical specs, "
          f"{len(phases)} phases, {len(live)} decision records with open fields")


if __name__ == "__main__":
    verify()
