# card: L-620IQC
"""The board queue as one small file for the phone widget: python -B forge/board/digest.py [--root D] [--out FILE].

The widget downloaded forge/worklist.yaml whole and its size alert fired; it reads this digest instead.
Exit 0 written; 2 the store or the rows cannot be read or parsed: nothing is written.
"""
import argparse
import json
import sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
import journal
import worklist

PRIORITIES = ("P1", "P2", "P3")


def title_of(record, fallback):
    title = record.get("title_ru")
    return title if isinstance(title, str) and title else fallback


def card(record, order, epic_of):
    return {"id": record["id"], "title": title_of(record, record["id"]), "column": worklist.column_of(record),
            "epic": epic_of.get(record.get("feature")),
            "priority": record.get("priority") if record.get("priority") in PRIORITIES else None,
            "milestone": worklist.earliest(record, order)}


def computed(root, records, timeout=30):
    """(records with the computed state, {id: entries of cardfacts.judge}), through the one function of the page and the digest;
    the very records given, never a second read of the list. When it fails, a journal file that cannot be read included, they stay
    as stored and each live one says so: the page is never blank over a journal or git."""
    try:
        loaded = journal.load(root)
        unread = [b for b in loaded[1] if not b.n]  # n 0: a whole file, not one line
        if unread:
            raise OSError("; ".join(unread))
        data, nows, _ = worklist.read_now(root, loaded, timeout, {"records": records})
        return data["records"], nows
    except Exception as exc:  # whatever the journal or git held
        print("facts not read: %r" % exc, file=sys.stderr)
    return records, {r["id"]: [{"key": "main_unread"}] for r in records if r["state"] not in worklist.words.CLOSED}


def main_unread(nows):
    return any(e["key"] == "main_unread" for entries in nows.values() for e in entries)


def build(records, rows, source_bytes):
    """The digest of a parsed store: pure. The queue order is worklist.queue_rank's, never a second copy of it."""
    ranks = worklist.queue_rank(records, rows)
    order = worklist.milestone_order(records)
    epics = {e["id"]: e for e in rows["epics"]}
    epic_of = {f["id"]: e["id"] for e in rows["epics"] for f in e["features"]}
    open_records = [r for r in records if r["state"] not in worklist.words.CLOSED]
    milestones = {r["key"]: r for r in open_records if r["kind"] == "milestone" and isinstance(r.get("key"), str)}
    by_id = {r["id"]: r for r in records}
    cards = [card(by_id[rid], order, epic_of) for rid in sorted(ranks, key=ranks.get)]
    named = dict.fromkeys(c["epic"] for c in cards if c["epic"] is not None)
    return {"schema": "board-queue/1", "source_bytes": source_bytes,
            "owner": sum(r.get("for") == "owner" for r in open_records),
            "architect": sum(r.get("for") == "architect" for r in open_records),
            "milestones": [{"key": k, "title": title_of(milestones[k], k)} for k in order],
            "epics": {e: epics[e]["label"] or epics[e]["title"] or e for e in named},
            "cards": cards}


def digest_bytes(root):
    """The digest of the store under root; ValueError or Refuse names why there is none. source_bytes is the length of the very
    bytes parsed, so it cannot disagree with the cards."""
    try:
        raw = (Path(root) / worklist.LIST).read_bytes()
    except OSError as exc:
        raise ValueError("%s: %s" % (worklist.LIST, exc.strerror or exc))
    data, err = worklist.sealed_store(raw, worklist.LIST, False)
    if err:
        raise ValueError(err)
    records, nows = computed(str(root), data["records"])
    if main_unread(nows):
        print("main was not judged: finished work may stand here as unfinished", file=sys.stderr)
    obj = build(records, worklist.load_rows(str(root)), len(raw))
    return (json.dumps(obj, ensure_ascii=False, separators=(",", ":")) + "\n").encode("utf-8")


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__.split("\n")[0])
    parser.add_argument("--root", default=worklist.ROOT)
    parser.add_argument("--out")
    args = parser.parse_args(argv)
    try:
        out = digest_bytes(args.root)
    except (ValueError, worklist.Refuse) as exc:
        print("no digest: %s" % " ".join(str(exc).split()), file=sys.stderr)
        return 2
    if args.out:
        Path(args.out).write_bytes(out)
    else:
        sys.stdout.buffer.write(out)  # bytes: a Windows console code page cannot break them
    return 0


if __name__ == "__main__":
    sys.exit(main())
